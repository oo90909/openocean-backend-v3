package bancor

import (
	"encoding/json"
	"fmt"
	"math/big"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"backend.v3/abis"
	"backend.v3/abis/generated/bancor"
	"backend.v3/config"
	"backend.v3/constants"
	"backend.v3/distribution"
	"backend.v3/pkg/cache"
	"backend.v3/pkg/multicall"
	"backend.v3/pkg/rdb"
	"backend.v3/pkg/set"
	"backend.v3/protocol"
	"backend.v3/protocol/name"
	"backend.v3/state"
	"backend.v3/token"
	"backend.v3/trade"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

type BancorCarbonProtocolFactory struct {
	protocol.BaseStatefulProtocolFactory[protocol.NilState]

	pairs                 set.Set[string]
	protocols             *cache.LoadableSimpleCache[string, []protocol.Protocol]
	protocolsByStrategyId sync.Map
}

func NewBancorCarbonProtocolFactory(ctx protocol.Context, name name.ProtocolName, controller common.Address) protocol.Factory {
	f := &BancorCarbonProtocolFactory{
		pairs:     set.NewSyncMapSet[string](),
		protocols: cache.NewLoadableSimpleCache[string, []protocol.Protocol](nil), // provided asynchronously
	}
	f.EnsureStatefulLogSubscriber(ctx, []common.Address{controller}, f.processLog)
	f.EnsureBaseFactory(ctx, controller, name)
	f.Abi = abis.Get(bancor.BancorCarbonControllerABI)
	f.AfterInvalidate = func(valid *atomic.Bool) {
		f.protocolsByStrategyId.Range(func(_, value any) bool {
			p := value.(*bancorCarbonProtocol)
			p.Invalidate()
			return true
		})
		valid.Store(true)
	}
	return f
}

func (f *BancorCarbonProtocolFactory) AfterRegistered(reg protocol.FactoryRegistry) {
	f.BaseStatefulProtocolFactory.AfterRegistered(reg)
	go f.registerPairs()
}

func (f *BancorCarbonProtocolFactory) registerPairs() (err error) {
	defer func() {
		if r := recover(); r != nil || err != nil {
			// TODO logging error
			go func() {
				time.Sleep(30 * time.Second) // TODO retry after 30 seconds
				f.registerPairs()
			}()
		}
	}()

	c, err := bancor.NewBancorCarbonControllerCaller(f.Address, f.Context().RpcClient())
	if err != nil {
		return
	}
	ctx, cancel := config.RpcContext()
	defer cancel()
	ps, err := c.Pairs(&bind.CallOpts{Context: ctx})
	if err != nil {
		return
	}
	pairs := make([]string, len(ps))
	for i, p := range ps {
		pairs[i] = fmt.Sprintf("%s%s%s", p[0], constants.PairSep, p[1])
		f.pairs.Add(pairs[i])
	}
	value, _ := json.Marshal(pairs)
	_, err = rdb.AddToHash("bancor:carbon", "pairs", value)
	return
}

func (f *BancorCarbonProtocolFactory) GetProtocols(from, to token.Token) []protocol.Protocol {
	if from.Equals(to) {
		return nil
	}
	token0, token1 := from, to
	if to.SortsBefore(from) {
		token0, token1 = token1, token0
	}
	pair := fmt.Sprintf("%s%s%s", token0.Address(), constants.PairSep, token1.Address())
	if !f.pairs.Has(pair) || !f.protocols.Has(pair) {
		return nil
	}
	ps, err := f.protocols.Get(pair)
	if err != nil {
		// TODO logging error
		return nil
	}
	return ps
}

func (f *BancorCarbonProtocolFactory) GetProtocolCalls(from token.Token, to token.Token) []*multicall.ContractCall {
	if from.Equals(to) {
		return nil
	}
	token0, token1 := from, to
	if to.SortsBefore(from) {
		token0, token1 = token1, token0
	}
	pair := fmt.Sprintf("%s%s%s", token0.Address(), constants.PairSep, token1.Address())
	if !f.pairs.Has(pair) || f.protocols.Has(pair) {
		return nil
	}
	c := multicall.NewContract(f.Address, f.Abi)
	return []*multicall.ContractCall{c.Call("strategiesByPairCount", token0.Address(), token1.Address())}
}

func (f *BancorCarbonProtocolFactory) AfterCalled(from token.Token, to token.Token, calls []*multicall.ContractCall, results []any) []protocol.Protocol {
	if len(results) == 1 && results[0] != nil {
		token0, token1 := from, to
		if to.SortsBefore(from) {
			token0, token1 = token1, token0
		}
		count, ok := results[0].(*big.Int)
		// if not convertible, it means the rpc error occurred so try update the state next round
		if ok {
			ps, _ := f.registerProtocols(token0, token1, count)
			return ps
		}
	}
	return nil
}

func (f *BancorCarbonProtocolFactory) registerProtocols(token0, token1 token.Token, count *big.Int) ([]protocol.Protocol, error) {
	c, err := bancor.NewBancorCarbonControllerCaller(f.Address, f.Context().RpcClient())
	if err != nil {
		return nil, err
	}
	ctx, cancel := config.RpcContext()
	defer cancel()
	strategies, err := c.StrategiesByPair(&bind.CallOpts{Context: ctx}, token0.Address(), token1.Address(), constants.BigZero, count)
	if err != nil {
		return nil, err
	}

	pair := fmt.Sprintf("%s%s%s", token0.Address(), constants.PairSep, token1.Address())
	ids := make([]*big.Int, len(strategies))
	ps := make([]protocol.Protocol, len(strategies))
	for i := range strategies {
		ids[i] = strategies[i].Id
		ps[i] = f.createProtocol(strategies[i].Id, token0, token1)
	}
	value, _ := json.Marshal(ids)
	rdb.AddToHash("bancor:carbon", pair, value)
	return f.protocols.GetOrLoad(pair, func(_ string) ([]protocol.Protocol, error) { return ps, nil })
}

func (f *BancorCarbonProtocolFactory) createProtocol(strategyId *big.Int, token0, token1 token.Token) *bancorCarbonProtocol {
	p := &bancorCarbonProtocol{
		strategyId: strategyId,
		token0:     token0,
		token1:     token1,
	}
	p.EnsureStatefulLogSubscriber(f.Context(), []common.Address{f.Address}, p.processLog)
	p.EnsureBaseProtocolWithId(f, f.Address, bancorCarbonId(strategyId))
	p.Abi = f.Abi
	p.SkipSubscribe = true // logs will be handled in factory
	v, _ := f.protocolsByStrategyId.LoadOrStore(strategyId.String(), p)
	return v.(*bancorCarbonProtocol)
}

func (f *BancorCarbonProtocolFactory) processLog(s *protocol.NilState, log *types.Log, header *types.Header) (*protocol.NilState, error) {
	if log.Topics[0] == f.Abi.Events["PairCreated"].ID {
		event := new(bancor.BancorCarbonControllerPairCreated)
		if err := state.Unpack(event, "PairCreated", f.Abi, log); err != nil {
			return nil, err
		}
		pair := fmt.Sprintf("%s%s%s", event.Token0, constants.PairSep, event.Token1)
		f.pairs.Add(pair)
		return nil, nil
	}

	if log.Topics[0] == f.Abi.Events["StrategyCreated"].ID {
		event := new(bancor.BancorCarbonControllerStrategyCreated)
		if err := state.Unpack(event, "StrategyCreated", f.Abi, log); err != nil {
			return nil, err
		}
		t0, t1 := event.Token0, event.Token1
		if t0.Cmp(t1) > 0 {
			t0, t1 = t1, t0
		}
		pair := fmt.Sprintf("%s%s%s", t0, constants.PairSep, t1)
		go f.protocols.Reload(pair, func(key string, current []protocol.Protocol) ([]protocol.Protocol, error) {
			tl := token.TokenLocatorOfChain(f.ChainId())
			token0, err := tl.Locate(t0)
			if err != nil {
				return nil, err
			}
			token1, err := tl.Locate(t1)
			if err != nil {
				return nil, err
			}
			if len(current) == 0 {
				current = make([]protocol.Protocol, 0, 1)
			}
			id := bancorCarbonId(event.Id)
			// unnecessary check?
			i := slices.IndexFunc(current, func(e protocol.Protocol) bool { return e.Id() == id })
			if i < 0 {
				p := f.createProtocol(event.Id, token0, token1)
				current = append(current, p)
				// update cache strategyIds in redis
				ids := make([]*big.Int, len(current))
				for i, p := range current {
					ids[i] = p.(*bancorCarbonProtocol).strategyId
				}
				value, _ := json.Marshal(ids)
				go rdb.AddToHash("bancor:carbon", pair, value)
			}
			return current, nil
		})
		return nil, nil
	}

	if log.Topics[0] == f.Abi.Events["StrategyUpdated"].ID {
		strategyId := log.Topics[1].Big().String()
		if v, ok := f.protocolsByStrategyId.Load(strategyId); ok {
			p := v.(*bancorCarbonProtocol)
			dispatchLog(p, log, header)
		}
		return nil, nil
	}

	if log.Topics[0] == f.Abi.Events["StrategyDeleted"].ID {
		event := new(bancor.BancorCarbonControllerStrategyDeleted)
		if err := state.Unpack(event, "StrategyDeleted", f.Abi, log); err != nil {
			return nil, err
		}
		strategyId := event.Id.String()
		// delete from maps holding all strategies
		if v, loaded := f.protocolsByStrategyId.LoadAndDelete(strategyId); loaded {
			p := v.(*bancorCarbonProtocol)
			pair := fmt.Sprintf("%s%s%s", p.token0.Address(), constants.PairSep, p.token1.Address())
			// delete from protocols cache
			protocols, _ := f.protocols.Reload(pair, func(key string, current []protocol.Protocol) ([]protocol.Protocol, error) {
				if len(current) == 0 || (len(current) == 1 && current[0].Id() == p.Id()) {
					return []protocol.Protocol{}, nil // eliminate redundant loading process
				}
				reload := make([]protocol.Protocol, 0, len(current)-1)
				for _, c := range current {
					if c.Id() != p.Id() {
						reload = append(reload, c)
					}
				}
				return reload, nil
			})
			// dispatch the log for protocol to update state delete flag
			dispatchLog(p, log, header)
			// update cache strategyIds in redis
			ids := make([]*big.Int, len(protocols))
			for i, p := range protocols {
				ids[i] = p.(*bancorCarbonProtocol).strategyId
			}
			value, _ := json.Marshal(ids)
			go rdb.AddToHash("bancor:carbon", pair, value)
			// delete protocol in registry
			f.Context().DeleteProtocol(p.Id())
		}
		return nil, nil
	}

	if log.Topics[0] == f.Abi.Events["PairTradingFeePPMUpdated"].ID {
		pair := fmt.Sprintf("%s%s%s", common.BytesToAddress(log.Topics[1][:]), constants.PairSep, common.BytesToAddress(log.Topics[2][:]))
		if f.protocols.Has(pair) {
			ps, _ := f.protocols.Get(pair)
			for _, p := range ps {
				dispatchLog(p.(*bancorCarbonProtocol), log, header)
			}
		}
		return nil, nil
	}

	if log.Topics[0] == f.Abi.Events["TradingFeePPMUpdated"].ID {
		f.protocolsByStrategyId.Range(func(key, value any) bool {
			p := value.(*bancorCarbonProtocol)
			p.Invalidate()
			return true
		})
		return nil, nil
	}

	return nil, nil
}

func dispatchLog(p *bancorCarbonProtocol, log *types.Log, header *types.Header) {
	if err := p.Update([]*types.Log{log}, map[uint64]*types.Header{log.BlockNumber: header}); err != nil {
		p.Invalidate()
	}
}

type bancorCarbonProtocol struct {
	protocol.BaseStatefulProtocol[bancorCarbonState]

	strategyId *big.Int
	token0     token.Token
	token1     token.Token
}

func (p *bancorCarbonProtocol) NormalizeState(raw any, blockNumber uint64) any {
	rawSlice := raw.([]any)
	strategy := new(bancor.Strategy)
	state := &bancorCarbonState{
		Strategy: fromBancorStrategy(abi.ConvertType(rawSlice[0], strategy).(*bancor.Strategy)),
		Fee:      new(big.Int).SetUint64(uint64(rawSlice[1].(uint32))),
	}
	return state
}

func (p *bancorCarbonProtocol) Calls() []*multicall.ContractCall {
	mc := multicall.NewContract(p.Address(), p.Abi)
	calls := []*multicall.ContractCall{
		mc.Call("strategy", p.strategyId),
		mc.Call("pairTradingFeePPM", p.token0.Address(), p.token1.Address()),
	}
	return calls
}

func (p *bancorCarbonProtocol) Supports(t token.Token) bool {
	return p.token0.Equals(t) || p.token1.Equals(t)
}

func (p *bancorCarbonProtocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	state := p.State(blockNumber)
	if state == nil || state.Deleted {
		return nil
	}
	gas := big.NewInt(140_000) // TODO
	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		return state.compute(from, to, input), gas, nil
	}
}

func (p *bancorCarbonProtocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {

}

func (p *bancorCarbonProtocol) processLog(s *bancorCarbonState, log *types.Log, header *types.Header) (*bancorCarbonState, error) {
	if s == nil {
		return nil, nil
	}

	if log.Topics[0] == p.Abi.Events["StrategyUpdated"].ID {
		event := new(bancor.BancorCarbonControllerStrategyUpdated)
		if err := state.Unpack(event, "StrategyUpdated", p.Abi, log); err != nil {
			return nil, err
		}
		st := s.Strategy
		return &bancorCarbonState{
			Strategy: &strategy{
				Id:       st.Id,
				Inverted: st.Inverted,
				Orders: [2]*order{
					{Y: event.Order0.Y, Z: event.Order0.Z, A: event.Order0.A, B: event.Order0.B},
					{Y: event.Order1.Y, Z: event.Order1.Z, A: event.Order1.A, B: event.Order1.B},
				},
			},
			Fee: s.Fee,
		}, nil
	}

	if log.Topics[0] == p.Abi.Events["StrategyDeleted"].ID {
		return &bancorCarbonState{
			Strategy: s.Strategy,
			Fee:      s.Fee,
			Deleted:  true,
		}, nil
	}

	if log.Topics[0] == p.Abi.Events["PairTradingFeePPMUpdated"].ID {
		event := new(bancor.BancorCarbonControllerPairTradingFeePPMUpdated)
		if err := state.Unpack(event, "PairTradingFeePPMUpdated", p.Abi, log); err != nil {
			return nil, err
		}
		return &bancorCarbonState{
			Strategy: s.Strategy,
			Fee:      big.NewInt(int64(event.NewFeePPM)),
		}, nil
	}

	return nil, nil
}
