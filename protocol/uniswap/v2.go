package uniswap

import (
	"bytes"
	"fmt"
	"math/big"
	"strings"

	"backend.v3/abis"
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
	UniswapV2FactoryAbi = abis.Get(uniswap.UniswapV2FactoryABI)
	UniswapV2PoolAbi    = abis.Get(uniswap.UniswapV2PoolABI)
	FeeFactoryAbi       = abis.Get(uniswap.FeeFactoryABI)
	FeePoolAbi          = abis.Get(uniswap.FeePoolABI)
)

type uniswapV2State struct {
	Reserve0 *big.Int `json:"rsv0"`
	Reserve1 *big.Int `json:"rsv1"`
	Fee      *big.Int `json:"fee,omitempty"`
}

type Fee struct {
	Numerator     uint64
	Denominator   uint64
	NumeratorCall func(pool common.Address) *multicall.ContractCall
	Normalizer    func(fee any) *big.Int
}

type UniswapV2LikeProtocolFactory struct {
	protocol.BaseStatefulProtocolFactory[protocol.NilState]

	fee           *Fee
	nils          set.Set[string]
	nilsInStorage set.Set[string]
	protocols     *cache.LoadableSimpleCache[string, protocol.Protocol]
}

func NewUniswapV2LikeProtocolFactory(ctx protocol.Context, name name.ProtocolName, factory common.Address, fee *Fee, abi *abi.ABI) protocol.Factory {
	f := &UniswapV2LikeProtocolFactory{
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

func (f *UniswapV2LikeProtocolFactory) GetProtocols(from token.Token, to token.Token) []protocol.Protocol {
	if from.Native() || to.Native() || from.Equals(to) {
		return nil
	}
	token0, token1 := from, to
	if to.SortsBefore(from) {
		token0, token1 = token1, token0
	}
	pair := fmt.Sprintf("%s%s%s", token0.Address(), constants.PairSep, token1.Address())
	if f.nils.Has(pair) || f.nilsInStorage.Has(pair) {
		return nil
	}
	p, err := f.protocols.Get(pair)
	if err != nil {
		// TODO logging error
		return nil
	}
	return []protocol.Protocol{p}
}

func (f *UniswapV2LikeProtocolFactory) getProtocol(pair string) (protocol.Protocol, error) {
	tokens := strings.Split(pair, constants.PairSep)
	tl := token.TokenLocatorOfChain(f.ChainId())
	token0, _ := tl.Locate(common.HexToAddress(tokens[0]))
	token1, _ := tl.Locate(common.HexToAddress(tokens[1]))
	if token0 == nil || token1 == nil {
		return nil, cache.ErrCanNotLoadValue
	}

	s := storage.ServiceStorageOfChain(f.ChainId())
	stored, err := s.FetchProtocols(f.ProtocolName(), f.identifier(token0, token1))
	if err != nil {
		return nil, err
	} else if len(stored) == 0 || slices.Every(stored, func(_ int, e *storage.StoredProtocol) bool {
		return e.Id == constants.ZeroAddress.Hex()
	}) {
		f.nilsInStorage.Add(pair)
		return nil, cache.ErrCanNotLoadValue
	}

	return f.createProtocol(common.HexToAddress(stored[0].Id), token0, token1, false), nil
}

func (f *UniswapV2LikeProtocolFactory) identifier(token0 token.Token, token1 token.Token) string {
	data := bytes.Join([][]byte{token0.Address().Bytes(), token1.Address().Bytes()}, nil)
	return crypto.Keccak256Hash(data).Hex()
}

func (f *UniswapV2LikeProtocolFactory) createProtocol(address common.Address, token0 token.Token, token1 token.Token, persist bool) *uniswapV2LikeProtocol {
	p := &uniswapV2LikeProtocol{
		token0: token0,
		token1: token1,
		fee:    f.fee,
	}
	p.EnsureStatefulLogSubscriber(f.Context(), []common.Address{address}, p.processLog)
	p.EnsureBaseProtocol(f, address)
	p.Flgs.Sendable = true
	p.Flgs.Recievable = true
	p.Abi = abis.Get(uniswap.UniswapV2PoolABI)

	if persist {
		go func() {
			s := storage.ServiceStorageOfChain(f.ChainId())
			s.PersistProtocols(f.ProtocolName(), f.identifier(token0, token1), &storage.LoadedProtocols{Ids: []string{p.Id()}}) // TODO logging error
		}()
	}

	return p
}

func (f *UniswapV2LikeProtocolFactory) processLog(s *protocol.NilState, log *types.Log, header *types.Header) (*protocol.NilState, error) {
	if log.Topics[0] == f.Abi.Events["PairCreated"].ID {
		event := new(uniswap.UniswapV2FactoryPairCreated)
		if err := state.Unpack(event, "PairCreated", f.Abi, log); err != nil {
			return nil, err
		}
		pair := fmt.Sprintf("%s%s%s", event.Token0, constants.PairSep, event.Token1)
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
			p := f.createProtocol(event.Pair, token0, token1, true)
			return p, nil
		})
	}

	return nil, nil
}

func (f *UniswapV2LikeProtocolFactory) GetProtocolCalls(from token.Token, to token.Token) []*multicall.ContractCall {
	if from.Native() || to.Native() || from.Equals(to) {
		return nil
	}
	token0, token1 := from, to
	if to.SortsBefore(from) {
		token0, token1 = token1, token0
	}
	pair := fmt.Sprintf("%s%s%s", token0.Address(), constants.PairSep, token1.Address())
	if f.protocols.Has(pair) || f.nils.Has(pair) {
		return nil
	}
	c := multicall.NewContract(f.Address, f.Abi)
	return []*multicall.ContractCall{c.Call("getPair", from.Address(), to.Address())}
}

func (f *UniswapV2LikeProtocolFactory) AfterCalled(from token.Token, to token.Token, calls []*multicall.ContractCall, results []any) []protocol.Protocol {
	if len(results) == 1 && results[0] != nil {
		token0, token1 := from, to
		if to.SortsBefore(from) {
			token0, token1 = token1, token0
		}
		pair := fmt.Sprintf("%s%s%s", token0.Address(), constants.PairSep, token1.Address())
		address, ok := results[0].(common.Address)
		// if not convertible, it means the rpc error occurred so try update the state next round
		if ok {
			defer f.nilsInStorage.Remove(pair)
			if address == constants.ZeroAddress {
				f.nils.Add(pair)
				return nil
			} else {
				p, _ := f.protocols.GetOrLoad(pair, func(_ string) (protocol.Protocol, error) {
					return f.createProtocol(address, token0, token1, true), nil
				})
				return []protocol.Protocol{p}
			}
		}
	}
	return nil
}

type uniswapV2LikeProtocol struct {
	protocol.BaseStatefulProtocol[uniswapV2State]

	token0 token.Token
	token1 token.Token
	fee    *Fee
}

/// implements state.MulticallStateAware

func (p *uniswapV2LikeProtocol) NormalizeState(raw any, blockNumber uint64) any {
	rawArray := raw.([]any)
	reserves := rawArray[0].([]any)
	state := &uniswapV2State{Reserve0: reserves[0].(*big.Int), Reserve1: reserves[1].(*big.Int)}
	if len(rawArray) > 1 {
		fee := rawArray[1]
		if p.fee.Normalizer != nil {
			state.Fee = p.fee.Normalizer(fee)
		} else {
			state.Fee = fee.(*big.Int)
		}
	}
	return state
}

func (p *uniswapV2LikeProtocol) Calls() []*multicall.ContractCall {
	mc := multicall.NewContract(p.Address(), p.Abi)
	calls := []*multicall.ContractCall{mc.Call("getReserves")}
	if p.fee.NumeratorCall != nil {
		calls = append(calls, p.fee.NumeratorCall(p.Address()))
	}
	return calls
}

func (p *uniswapV2LikeProtocol) Supports(t token.Token) bool {
	return p.token0.Equals(t) || p.token1.Equals(t)
}

func (p *uniswapV2LikeProtocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	state := p.State(blockNumber)
	if state == nil {
		return nil
	}
	if state.Reserve0.Cmp(constants.BigZero) <= 0 || state.Reserve1.Cmp(constants.BigZero) <= 0 {
		return nil
	}

	inReserve, outReserve := state.Reserve0, state.Reserve1
	if from.Equals(p.token1) {
		inReserve, outReserve = outReserve, inReserve
	}
	fn := state.Fee
	if fn == nil {
		fn = new(big.Int).SetUint64(p.fee.Numerator)
	}
	fd := new(big.Int).SetUint64(p.fee.Denominator)
	gas := big.NewInt(140_000) // TODO

	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		inAmountWithFee := new(big.Int).Mul(input, new(big.Int).Sub(fd, fn))              // input * (fd - fn)
		numerator := new(big.Int).Mul(inAmountWithFee, outReserve)                        // inAmountWithFee * out
		denominator := new(big.Int).Add(inAmountWithFee, new(big.Int).Mul(inReserve, fd)) // inAmountWithFee + in * fd
		output := new(big.Int)
		if denominator.Cmp(output) > 0 {
			output = output.Div(numerator, denominator)
		}
		return output, gas, nil
	}
}

func (p *uniswapV2LikeProtocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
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

	state := p.StaleState() // should never be nil if the BuildCalls() is called
	fn := state.Fee
	if fn == nil {
		fn = new(big.Int).SetUint64(p.fee.Numerator)
	}
	fd := new(big.Int).SetUint64(p.fee.Denominator)
	call := b.UniswapV2Call(p.Address(), from, to, trade.UniswapV2Fee{Numerator: fn, Denominator: fd}, receiver, trade.UniswapV2CallOption{}) // TODO handle options

	if directRoute || (len(args.Siblings) == 0 && args.PrevSendable()) {
		// already transferred into this pool
		b.Append(call)
	} else {
		transfer, bias := b.SafeTransferCall(from, p.Address(), constants.BigOne)
		b.SingleDistributionCall(from, transfer, bias).Append(call)
	}
}

func (p *uniswapV2LikeProtocol) Identifier() string {
	return p.Factory().(*UniswapV2LikeProtocolFactory).identifier(p.token0, p.token1)
}

func (p *uniswapV2LikeProtocol) processLog(s *uniswapV2State, log *types.Log, header *types.Header) (*uniswapV2State, error) {
	if log.Topics[0] == p.Abi.Events["Sync"].ID {
		sync := new(uniswap.UniswapV2PoolSync)
		if err := state.Unpack(sync, "Sync", p.Abi, log); err != nil {
			return nil, err
		}
		result := &uniswapV2State{Reserve0: sync.Reserve0, Reserve1: sync.Reserve1}
		if s != nil {
			result.Fee = s.Fee
		}
		return result, nil
	}
	return nil, nil
}
