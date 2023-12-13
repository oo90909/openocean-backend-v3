package bancor

import (
	"encoding/json"
	"fmt"
	"math/big"
	"sync"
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
	p.EnsureStatefulLogSubscriber(f.Context(), []common.Address{f.Address}, nil)
	p.EnsureBaseProtocolWithId(f, f.Address, bancorCarbonId(strategyId))
	p.Abi = f.Abi
	p.SkipSubscribe = true
	return p
}

func (f *BancorCarbonProtocolFactory) processLog(s *protocol.NilState, log *types.Log, header *types.Header) (*protocol.NilState, error) {
	return nil, nil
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
	mc := multicall.NewContract(p.Address, p.Abi)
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
	if state == nil {
		return nil
	}
	gas := big.NewInt(140_000) // TODO
	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		return state.compute(from, to, input), gas, nil
	}
}

func (p *bancorCarbonProtocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {

}
