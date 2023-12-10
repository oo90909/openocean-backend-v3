package kyber

import (
	"fmt"
	"math/big"
	"strings"

	"backend.v3/abis"
	"backend.v3/abis/generated/kyber"
	"backend.v3/constants"
	"backend.v3/distribution"
	"backend.v3/pkg/cache"
	"backend.v3/pkg/multicall"
	"backend.v3/pkg/set"
	"backend.v3/pkg/slices"
	"backend.v3/pkg/storage"
	"backend.v3/protocol"
	"backend.v3/protocol/name"
	"backend.v3/token"
	"backend.v3/trade"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
)

type kyberSwapState struct {
	Reserve0  *big.Int `json:"rsv0"`
	Reserve1  *big.Int `json:"rsv1"`
	VReserve0 *big.Int `json:"vrsv0"`
	VReserve1 *big.Int `json:"vrsv1"`
	Fee       *big.Int `json:"fee"`
}

type KyberSwapProtocolFactory struct {
	protocol.BaseStatefulProtocolFactory[protocol.NilState]

	nils      set.Set[string]
	protocols *cache.LoadableSimpleCache[string, []protocol.Protocol]
}

func NewUniswapV2LikeProtocolFactory(ctx protocol.Context, name name.ProtocolName, factory common.Address) protocol.Factory {
	f := &KyberSwapProtocolFactory{
		nils: set.NewSyncMapSet[string](),
	}
	f.EnsureStatefulLogSubscriber(ctx, []common.Address{factory}, f.processLog)
	f.EnsureBaseFactory(ctx, factory, name)
	f.Abi = abis.Get(kyber.KyberSwapFactoryABI)
	f.protocols = cache.NewLoadableSimpleCache[string, []protocol.Protocol](f.getProtocol)
	return f
}

func (f *KyberSwapProtocolFactory) GetProtocols(from token.Token, to token.Token) []protocol.Protocol {
	if from.Native() || to.Native() || from.Equals(to) {
		return nil
	}
	token0, token1 := from, to
	if to.SortsBefore(from) {
		token0, token1 = token1, token0
	}
	pair := fmt.Sprintf("%s%s%s", token0.Address(), constants.PairSep, token1.Address())
	if f.nils.Has(pair) {
		return nil
	}
	ps, err := f.protocols.Get(pair)
	if err != nil {
		// TODO logging error
		return nil
	}
	return ps
}

func (f *KyberSwapProtocolFactory) getProtocol(pair string) ([]protocol.Protocol, error) {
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
		return nil, cache.ErrCanNotLoadValue
	}

	addresses := make([]common.Address, 0, len(stored))
	for _, s := range stored {
		address := common.HexToAddress(s.Id)
		if address != constants.ZeroAddress {
			addresses = append(addresses, address)
		}
	}
	return f.createProtocols(addresses, token0, token1, false), nil
}

func (f *KyberSwapProtocolFactory) identifier(token0 token.Token, token1 token.Token) string {
	return crypto.Keccak256Hash(token0.Address().Bytes(), token1.Address().Bytes()).Hex()
}

func (f *KyberSwapProtocolFactory) createProtocols(addresses []common.Address, token0 token.Token, token1 token.Token, persist bool) []protocol.Protocol {
	protocols := make([]protocol.Protocol, 0, len(addresses))
	ids := make([]string, 0, len(addresses))
	for _, address := range addresses {
		p := &kyberSwapProtocol{token0: token0, token1: token1}
		p.EnsureStatefulLogSubscriber(f.Context(), []common.Address{address}, p.processLog)
		p.EnsureBaseProtocol(f, address)
		p.Flgs.Sendable = true
		p.Flgs.Recievable = true
		p.Abi = abis.Get(kyber.KyberSwapPoolABI)
		protocols = append(protocols, p)
		ids = append(ids, address.Hex())
	}

	if persist {
		go func() {
			s := storage.ServiceStorageOfChain(f.ChainId())
			s.PersistProtocols(f.ProtocolName(), f.identifier(token0, token1), &storage.LoadedProtocols{Ids: ids}) // TODO logging error
		}()
	}

	return protocols
}

func (f *KyberSwapProtocolFactory) processLog(state *protocol.NilState, log *types.Log, header *types.Header) (*protocol.NilState, error) {
	return nil, nil
}

func (f *KyberSwapProtocolFactory) GetProtocolCalls(from token.Token, to token.Token) []*multicall.ContractCall {
	if from.Native() || to.Native() || from.Equals(to) {
		return nil
	}
	token0, token1 := from, to
	if to.SortsBefore(from) {
		token0, token1 = token1, token0
	}
	pair := fmt.Sprintf("%s%s%s", token0.Address(), constants.PairSep, token1.Address())
	if f.nils.Has(pair) {
		return nil
	}

	c := multicall.NewContract(f.Address, f.Abi)
	if f.protocols.Has(pair) {
		return []*multicall.ContractCall{c.Call("getPoolsLength", from.Address(), to.Address())} // check the stored id length
	}
	return []*multicall.ContractCall{c.Call("getPools", from.Address(), to.Address())}
}

func (f *KyberSwapProtocolFactory) AfterCalled(from token.Token, to token.Token, calls []*multicall.ContractCall, results []any) []protocol.Protocol {
	if len(results) == 1 && results[0] != nil {
		token0, token1 := from, to
		if to.SortsBefore(from) {
			token0, token1 = token1, token0
		}
		pair := fmt.Sprintf("%s%s%s", token0.Address(), constants.PairSep, token1.Address())

		call := calls[0]
		if call.Method().Name == "getPools" {
			addresses, ok := results[0].([]common.Address)
			// if not convertible, it means the rpc error occurred so try update the state next round
			if ok {
				if len(addresses) == 0 {
					f.nils.Add(pair)
					return nil
				} else {
					ps, _ := f.protocols.GetOrLoad(pair, func(_ string) ([]protocol.Protocol, error) {
						return f.createProtocols(addresses, token0, token1, true), nil
					})
					return ps
				}
			}
		}
		if call.Method().Name == "getPoolsLength" {
			// TODO maybe update the cached protocols
		}
	}
	return nil
}

type kyberSwapProtocol struct {
	protocol.BaseStatefulProtocol[kyberSwapState]

	token0 token.Token
	token1 token.Token
}

/// implements state.MulticallStateAware

func (p *kyberSwapProtocol) NormalizeState(raw any, blockNumber uint64) any {
	rawArray := raw.([]any)
	reserves := rawArray[0].([]any)
	state := &kyberSwapState{
		Reserve0:  reserves[0].(*big.Int),
		Reserve1:  reserves[1].(*big.Int),
		VReserve0: reserves[2].(*big.Int),
		VReserve1: reserves[3].(*big.Int),
		Fee:       reserves[4].(*big.Int),
	}
	return state
}

func (p *kyberSwapProtocol) Calls() []*multicall.ContractCall {
	mc := multicall.NewContract(p.Address, p.Abi)
	calls := []*multicall.ContractCall{mc.Call("getTradeInfo")}
	return calls
}

func (p *kyberSwapProtocol) Supports(t token.Token) bool {
	return p.token0.Equals(t) || p.token1.Equals(t)
}

func (p *kyberSwapProtocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	state := p.State(blockNumber)
	if state == nil {
		return nil
	}

	// inReserve, outReserve := state.Reserve0, state.Reserve1
	// if from.Equals(p.token1) {
	// 	inReserve, outReserve = outReserve, inReserve
	// }
	// fn := state.Fee
	// if fn == nil {
	// 	fn = new(big.Int).SetUint64(p.fee.Numerator)
	// }
	// fd := new(big.Int).SetUint64(p.fee.Denominator)
	// gas := big.NewInt(140_000) // TODO

	// return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
	// 	inAmountWithFee := new(big.Int).Mul(input, new(big.Int).Sub(fd, fn))              // input * (fd - fn)
	// 	numerator := new(big.Int).Mul(inAmountWithFee, outReserve)                        // inAmountWithFee * out
	// 	denominator := new(big.Int).Add(inAmountWithFee, new(big.Int).Mul(inReserve, fd)) // inAmountWithFee + in * fd
	// 	output := new(big.Int)
	// 	if denominator.Cmp(output) > 0 {
	// 		output = output.Div(numerator, denominator)
	// 	}
	// 	return output, gas, nil
	// }
	return nil
}

func (p *kyberSwapProtocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	singleRoute, directRoute := b.SingleAndDirectRoute()
	if directRoute {
		b.SrcReceiver = p.Address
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
		receiver = args.Next[0].AddressId()
	}

	call := b.KyberSwapCall(p.Address, from, to, receiver)
	if directRoute || (len(args.Siblings) == 0 && args.PrevSendable()) {
		// already transferred into this pool
		b.Append(call)
	} else {
		transfer, bias := b.SafeTransferCall(from, p.Address, constants.BigOne)
		b.SingleDistributionCall(from, transfer, bias).Append(call)
	}
}

func (p *kyberSwapProtocol) Identifier() string {
	return p.Factory().(*KyberSwapProtocolFactory).identifier(p.token0, p.token1)
}

func (p *kyberSwapProtocol) processLog(s *kyberSwapState, log *types.Log, header *types.Header) (*kyberSwapState, error) {
	// if log.Topics[0] == p.Abi.Events["Sync"].ID {
	// 	sync := new(uniswap.UniswapV2PoolSync)
	// 	if err := state.Unpack(sync, "Sync", p.Abi, log); err != nil {
	// 		return nil, err
	// 	}
	// 	result := &kyberSwapState{Reserve0: sync.Reserve0, Reserve1: sync.Reserve1}
	// 	if s != nil {
	// 		result.Fee = s.Fee
	// 	}
	// 	return result, nil
	// }
	return nil, nil
}
