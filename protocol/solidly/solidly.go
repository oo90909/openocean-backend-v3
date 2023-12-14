package solidly

import (
	"bytes"
	"math/big"
	"strings"

	"backend.v3/abis"
	"backend.v3/abis/generated/solidly"
	"backend.v3/abis/generated/uniswap"
	"backend.v3/constants"
	"backend.v3/distribution"
	"backend.v3/pkg/cache"
	"backend.v3/pkg/multicall"
	"backend.v3/pkg/set"
	"backend.v3/pkg/slices"
	"backend.v3/pkg/storage"
	"backend.v3/protocol"
	"backend.v3/protocol/name"
	"backend.v3/state"
	"backend.v3/token"
	"backend.v3/trade"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
)

var (
	SolidlyFactoryAbi = abis.Get(solidly.SolidlyFactoryABI)
	FeeFactoryAbi     = abis.Get(solidly.FeeFactoryABI)
	FeePoolAbi        = abis.Get(solidly.FeePoolABI)

	DefaultFeeNumerator   = constants.BigOne
	DefaultFeeDenominator = big.NewInt(10000)
)

type Fee struct {
	FeeCalls   func(pool common.Address, stable bool) []*multicall.ContractCall
	Normalizer func(result []any, stable bool) ([]*big.Int, *big.Int)
}

type Config struct {
	PoolAbi        *abi.ABI
	SimpleReserves bool
}

type SolidlyLikeProtocolFactory struct {
	protocol.BaseStatefulProtocolFactory[protocol.NilState]

	fee           *Fee
	nils          set.Set[string]
	nilsInStorage set.Set[string]
	protocols     *cache.LoadableSimpleCache[string, protocol.Protocol]
	config        Config
}

func NewSolidlyLikeProtocolFactory(ctx protocol.Context, name name.ProtocolName, factory common.Address, fee *Fee, abi *abi.ABI) protocol.Factory {
	f := &SolidlyLikeProtocolFactory{
		fee:           fee,
		nils:          set.NewSyncMapSet[string](),
		nilsInStorage: set.NewSyncMapSet[string](),
	}
	f.EnsureStatefulLogSubscriber(ctx, []common.Address{factory}, f.processLog)
	f.EnsureBaseFactory(ctx, factory, name)
	f.Abi = abi
	f.protocols = cache.NewLoadableSimpleCache[string, protocol.Protocol](f.getProtocol)
	return f
}

func (f *SolidlyLikeProtocolFactory) GetProtocols(from token.Token, to token.Token) []protocol.Protocol {
	if from.Native() || to.Native() || from.Equals(to) {
		return nil
	}
	token0, token1 := from, to
	if to.SortsBefore(from) {
		token0, token1 = token1, token0
	}

	ps := make([]protocol.Protocol, 0, 2)
	for _, stable := range []string{"0", "1"} {
		pair := strings.Join([]string{token0.Address().Hex(), token1.Address().Hex(), stable}, constants.PairSep)
		if f.nils.Has(pair) || f.nilsInStorage.Has(pair) {
			continue
		}
		if p, err := f.protocols.Get(pair); err == nil {
			ps = append(ps, p)
		}
		// TODO logging error
	}

	return ps
}

func (f *SolidlyLikeProtocolFactory) getProtocol(pair string) (protocol.Protocol, error) {
	parts := strings.Split(pair, constants.PairSep)
	tl := token.TokenLocatorOfChain(f.ChainId())
	token0, _ := tl.Locate(common.HexToAddress(parts[0]))
	token1, _ := tl.Locate(common.HexToAddress(parts[1]))
	if token0 == nil || token1 == nil {
		return nil, cache.ErrCanNotLoadValue
	}
	stable := parts[2] == "1"

	s := storage.ServiceStorageOfChain(f.ChainId())
	stored, err := s.FetchProtocols(f.ProtocolName(), f.identifier(token0, token1, stable))
	if err != nil {
		return nil, err
	} else if len(stored) == 0 || slices.Every(stored, func(_ int, e *storage.StoredProtocol) bool {
		return e.Id == constants.ZeroAddress.Hex()
	}) {
		f.nilsInStorage.Add(pair)
		return nil, cache.ErrCanNotLoadValue
	}

	return f.createProtocol(common.HexToAddress(stored[0].Id), token0, token1, stable, false), nil
}

func (f *SolidlyLikeProtocolFactory) identifier(token0 token.Token, token1 token.Token, stable bool) string {
	stableByte := byte(0)
	if stable {
		stableByte = byte(1)
	}
	data := bytes.Join([][]byte{token0.Address().Bytes(), token1.Address().Bytes(), {stableByte}}, nil)
	return crypto.Keccak256Hash(data).Hex()
}

func (f *SolidlyLikeProtocolFactory) createProtocol(address common.Address, token0 token.Token, token1 token.Token, stable, persist bool) *solidlyLikeProtocol {
	p := &solidlyLikeProtocol{
		token0: token0,
		token1: token1,
		fee:    f.fee,
		stable: stable,
	}
	p.EnsureStatefulLogSubscriber(f.Context(), []common.Address{address}, p.processLog)
	p.EnsureBaseProtocol(f, address)
	p.Flgs.Sendable = true
	p.Flgs.Recievable = true
	if f.config.PoolAbi != nil {
		p.Abi = f.config.PoolAbi
	} else {
		p.Abi = abis.Get(uniswap.UniswapV2PoolABI) // most solidly variants have same abi of uniswapV2
	}

	if persist {
		go func() {
			s := storage.ServiceStorageOfChain(f.ChainId())
			s.PersistProtocols(f.ProtocolName(), f.identifier(token0, token1, stable), &storage.LoadedProtocols{Ids: []string{p.Id()}}) // TODO logging error
		}()
	}

	return p
}

func (f *SolidlyLikeProtocolFactory) processLog(s *protocol.NilState, log *types.Log, header *types.Header) (*protocol.NilState, error) {
	if log.Topics[0] == SolidlyFactoryAbi.Events["PairCreated"].ID {
		event := new(solidly.SolidlyFactoryPairCreated)
		if err := state.Unpack(event, "PairCreated", SolidlyFactoryAbi, log); err != nil {
			return nil, err
		}
		stable := "0"
		if event.Stable {
			stable = "1"
		}
		pair := strings.Join([]string{event.Token0.Hex(), event.Token1.Hex(), stable}, constants.PairSep)
		go f.protocols.GetOrLoad(pair, func(_ string) (protocol.Protocol, error) {
			defer f.nils.Remove(pair)

			tl := token.TokenLocatorOfChain(f.ChainId())
			token0, err := tl.Locate(event.Token0)
			if err != nil {
				return nil, err
			}
			token1, err := tl.Locate(event.Token1)
			if err != nil {
				return nil, err
			}
			p := f.createProtocol(event.Pair, token0, token1, event.Stable, true)
			return p, nil
		})
	}

	// TODO handle camolot PairCreated

	return nil, nil
}

func (f *SolidlyLikeProtocolFactory) GetProtocolCalls(from token.Token, to token.Token) []*multicall.ContractCall {
	if from.Native() || to.Native() || from.Equals(to) {
		return nil
	}
	token0, token1 := from, to
	if to.SortsBefore(from) {
		token0, token1 = token1, token0
	}

	calls := make([]*multicall.ContractCall, 0, 2)
	c := multicall.NewContract(f.Address, f.Abi)
	for _, stable := range []string{"0", "1"} {
		pair := strings.Join([]string{token0.Address().Hex(), token1.Address().Hex(), stable}, constants.PairSep)
		if !f.protocols.Has(pair) && !f.nils.Has(pair) {
			calls = append(calls, c.Call("getPair", from.Address(), to.Address(), stable == "1"))
		}
	}
	return calls
}

func (f *SolidlyLikeProtocolFactory) AfterCalled(from token.Token, to token.Token, calls []*multicall.ContractCall, results []any) []protocol.Protocol {
	if len(results) == len(calls) {
		token0, token1 := from, to
		if to.SortsBefore(from) {
			token0, token1 = token1, token0
		}

		ps := make([]protocol.Protocol, 0, len(calls))
		for i, call := range calls {
			stable := "0"
			if len(call.Args()) > 2 && call.Args()[2].(bool) {
				stable = "1"
			}
			pair := strings.Join([]string{token0.Address().Hex(), token1.Address().Hex(), stable}, constants.PairSep)
			address, ok := results[i].(common.Address)
			// if not convertible, it means the rpc error occurred so try update the state next round
			if ok {
				if address == constants.ZeroAddress {
					f.nils.Add(pair)
				} else {
					p, _ := f.protocols.GetOrLoad(pair, func(_ string) (protocol.Protocol, error) {
						return f.createProtocol(address, token0, token1, stable == "1", true), nil
					})
					ps = append(ps, p)
				}
				f.nilsInStorage.Remove(pair)
			}
		}
		return ps
	}
	return nil
}

type solidlyState struct {
	Reserve0       *big.Int   `json:"rsv0"`
	Reserve1       *big.Int   `json:"rsv1"`
	FeeNumerators  []*big.Int `json:"feeN,omitempty"`
	FeeDenominator *big.Int   `json:"feeD,omitempty"`
	Stable         bool       `json:"stable"` // some pool has dynamic stable flag, e.g. Camelot
}

func (s *solidlyState) encodedFee(zeroForOne bool) *big.Int {
	fn := s.FeeNumerators[0]
	if len(s.FeeNumerators) > 1 && !zeroForOne {
		fn = s.FeeNumerators[1]
	}
	fee := new(big.Int).Set(s.FeeDenominator)
	return fee.Lsh(fee, 12).Add(fee, fn)
}

type solidlyLikeProtocol struct {
	protocol.BaseStatefulProtocol[solidlyState]

	token0 token.Token
	token1 token.Token
	fee    *Fee
	stable bool
}

func (p *solidlyLikeProtocol) NormalizeState(raw any, blockNumber uint64) any {
	rawArray := raw.([]any)
	reserves := rawArray[0].([]any)
	state := &solidlyState{Reserve0: reserves[0].(*big.Int), Reserve1: reserves[1].(*big.Int)}
	state.Stable = p.stable // TODO handle Camelot

	if len(rawArray) > 1 {
		state.FeeNumerators, state.FeeDenominator = p.fee.Normalizer(rawArray[1:], p.stable)
	} else {
		// default fee 1/10000
		state.FeeNumerators = []*big.Int{DefaultFeeNumerator}
		state.FeeDenominator = DefaultFeeDenominator
	}
	return state
}

func (p *solidlyLikeProtocol) Calls() []*multicall.ContractCall {
	mc := multicall.NewContract(p.Address(), p.Abi)
	calls := []*multicall.ContractCall{mc.Call("getReserves")}
	if p.fee.FeeCalls != nil {
		calls = append(calls, p.fee.FeeCalls(p.Address(), p.stable)...)
	}
	return calls
}

func (p *solidlyLikeProtocol) Supports(t token.Token) bool {
	return p.token0.Equals(t) || p.token1.Equals(t)
}

func (p *solidlyLikeProtocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	state := p.State(blockNumber)
	if state == nil {
		return nil
	}
	if state.Reserve0.Cmp(constants.BigZero) <= 0 || state.Reserve1.Cmp(constants.BigZero) <= 0 {
		return nil
	}
	gas := big.NewInt(140_000) // TODO

	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		return state.compute(from, to, input), gas, nil
	}
}

func (p *solidlyLikeProtocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	singleRoute, directRoute := b.SingleAndDirectRoute()
	if directRoute {
		b.SrcReceiver = p.Address()
	}

	receiver := b.Request.Caller
	sendable := args.EverySiblings(func(p protocol.Protocol) bool { return p.Flags().Sendable }) // all protocols in the current part is sendable
	if singleRoute && sendable && args.Next == nil {
		receiver = b.Receiver()
		if b.Distribution().Single() {
			// last protocol in the current phase
			b.Settled()
		}
	} else if sendable && args.SingleNextReceivable() {
		receiver = args.Next[0].Address()
	}
	state := p.StaleState()
	simpleReserves := p.Factory().(*SolidlyLikeProtocolFactory).config.SimpleReserves
	call := b.SolidlyCall(p.Address(), from, to, receiver, state.encodedFee(from.SortsBefore(to)), simpleReserves)

	if directRoute || (len(args.Siblings) == 0 && args.PrevSendable()) {
		// already transferred into this pool
		b.Append(call)
	} else {
		transfer, bias := b.SafeTransferCall(from, p.Address(), constants.BigOne)
		b.SingleDistributionCall(from, transfer, bias).Append(call)
	}
}

func (p *solidlyLikeProtocol) Identifier() string {
	return p.Factory().(*SolidlyLikeProtocolFactory).identifier(p.token0, p.token1, p.stable)
}

func (p *solidlyLikeProtocol) processLog(s *solidlyState, log *types.Log, header *types.Header) (*solidlyState, error) {
	if log.Topics[0] == p.Abi.Events["Sync"].ID {
		sync := new(uniswap.UniswapV2PoolSync)
		if err := state.Unpack(sync, "Sync", p.Abi, log); err != nil {
			return nil, err
		}
		result := &solidlyState{Reserve0: sync.Reserve0, Reserve1: sync.Reserve1}
		if s != nil {
			result.FeeNumerators, result.FeeDenominator, result.Stable = s.FeeNumerators, s.FeeDenominator, s.Stable
		}
		return result, nil
	}

	if log.Topics[0] == FeePoolAbi.Events["SetFee"].ID {
		event := new(solidly.FeePoolSetFee)
		if err := state.Unpack(event, "SetFee", FeePoolAbi, log); err != nil {
			return nil, err
		}
		c := &solidlyState{
			Reserve0:       s.Reserve0,
			Reserve1:       s.Reserve1,
			FeeNumerators:  []*big.Int{event.NewFee},
			FeeDenominator: s.FeeDenominator,
			Stable:         s.Stable,
		}
		return c, nil
	}
	return nil, nil
}
