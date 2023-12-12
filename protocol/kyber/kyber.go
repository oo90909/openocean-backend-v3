package kyber

import (
	"fmt"
	"math/big"
	goslices "slices"
	"strings"
	"sync"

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
	"backend.v3/state"
	"backend.v3/token"
	"backend.v3/trade"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
)

const bps uint32 = 10000

type kyberSwapState struct {
	Reserve0  *big.Int `json:"rsv0"`
	Reserve1  *big.Int `json:"rsv1"`
	VReserve0 *big.Int `json:"vrsv0"`
	VReserve1 *big.Int `json:"vrsv1"`
	Fee       *big.Int `json:"fee"`
	AmpBps    uint32   `json:"amp"`
}

type KyberSwapProtocolFactory struct {
	protocol.BaseStatefulProtocolFactory[protocol.NilState]

	nils           set.Set[string]
	countInStorage sync.Map
	protocols      *cache.LoadableSimpleCache[string, []protocol.Protocol]
}

func NewKyberSwapProtocolFactory(ctx protocol.Context, name name.ProtocolName, factory common.Address) protocol.Factory {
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
	} else if count, ok := f.countInStorage.Load(pair); ok && count.(int) == 0 {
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
		f.countInStorage.Store(pair, 0)
		return nil, cache.ErrCanNotLoadValue
	}

	addresses := make([]common.Address, 0, len(stored))
	for _, s := range stored {
		address := common.HexToAddress(s.Id)
		if address != constants.ZeroAddress {
			addresses = append(addresses, address)
		}
	}
	f.countInStorage.Store(pair, len(addresses))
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

func (f *KyberSwapProtocolFactory) processLog(s *protocol.NilState, log *types.Log, header *types.Header) (*protocol.NilState, error) {
	if log.Topics[0] == f.Abi.Events["PoolCreated"].ID {
		event := new(kyber.KyberSwapFactoryPoolCreated)
		if err := state.Unpack(event, "PairCreated", f.Abi, log); err != nil {
			return nil, err
		}
		pair := fmt.Sprintf("%s%s%s", event.Token0, constants.PairSep, event.Token1)
		f.protocols.Reload(pair, func(_ string, current []protocol.Protocol) ([]protocol.Protocol, error) {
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

			if current == nil {
				current = make([]protocol.Protocol, 0, 1)
			}
			ps := f.createProtocols([]common.Address{event.Pool}, token0, token1, true)
			return append(current, ps...), nil
		})
	}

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
				defer f.countInStorage.Delete(pair)
				if len(addresses) == 0 {
					f.nils.Add(pair)
					return nil
				} else {
					value, ok := f.countInStorage.Load(pair)
					if !ok || value.(int) == 0 {
						ps, _ := f.protocols.GetOrLoad(pair, func(_ string) ([]protocol.Protocol, error) {
							return f.createProtocols(addresses, token0, token1, true), nil
						})
						return ps
					} else {
						count := value.(int)
						ps, _ := f.protocols.Get(pair)
						if count > len(ps) {
							ps, _ = f.protocols.Reload(pair, func(key string, current []protocol.Protocol) ([]protocol.Protocol, error) {
								missed := make([]common.Address, 0, count-len(ps))
								for _, address := range addresses {
									if goslices.IndexFunc(current, func(p protocol.Protocol) bool { return p.(*kyberSwapProtocol).Address == address }) < 0 {
										missed = append(missed, address)
									}
								}
								return append(current, f.createProtocols(missed, token0, token1, true)...), nil
							})
						}
						return ps
					}
				}
			}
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
		AmpBps:    rawArray[1].(uint32),
	}
	return state
}

func (p *kyberSwapProtocol) Calls() []*multicall.ContractCall {
	mc := multicall.NewContract(p.Address, p.Abi)
	calls := []*multicall.ContractCall{mc.Call("getTradeInfo"), mc.Call("ampBps")}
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
	if state.Reserve0.Cmp(constants.BigZero) <= 0 || state.Reserve1.Cmp(constants.BigZero) <= 0 {
		return nil
	}

	inVReserve, outVReserve, outReserve := state.VReserve0, state.VReserve1, state.Reserve0
	if from.Equals(p.token1) {
		inVReserve, outVReserve, outReserve = outVReserve, inVReserve, state.Reserve1
	}
	fn := state.Fee
	fd := constants.BigPows[18]
	gas := big.NewInt(140_000) // TODO

	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		inAmountWithFee := new(big.Int).Mul(input, new(big.Int).Sub(fd, fn))
		inAmountWithFee = inAmountWithFee.Div(inAmountWithFee, fd)
		numerator := new(big.Int).Mul(inAmountWithFee, outVReserve)
		denominator := new(big.Int).Add(inAmountWithFee, inVReserve)
		output := new(big.Int)
		if denominator.Cmp(output) > 0 {
			output = output.Div(numerator, denominator)
		}
		if output.Cmp(outReserve) > 0 {
			output = constants.BigZero
		}
		return output, gas, nil
	}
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
	if log.Topics[0] == p.Abi.Events["Sync"].ID {
		sync := new(kyber.KyberSwapPoolSync)
		if err := state.Unpack(sync, "Sync", p.Abi, log); err != nil {
			return nil, err
		}
		result := &kyberSwapState{
			Reserve0: sync.Reserve0,
			Reserve1: sync.Reserve1,
			Fee:      s.Fee,
		}
		if s.AmpBps != bps {
			result.VReserve0, result.VReserve1 = sync.VReserve0, sync.VReserve1
		} else {
			result.VReserve0, result.VReserve1 = sync.Reserve0, sync.Reserve1
		}
		return result, nil
	}

	if log.Topics[0] == p.Abi.Events["Swap"].ID {
		swap := new(kyber.KyberSwapPoolSwap)
		if err := state.Unpack(swap, "Swap", p.Abi, log); err != nil {
			return nil, err
		}
		return &kyberSwapState{
			Reserve0:  s.Reserve0,
			Reserve1:  s.Reserve1,
			VReserve0: s.VReserve0,
			VReserve1: s.VReserve1,
			Fee:       swap.FeeInPrecision,
		}, nil
	}

	return nil, nil
}
