package bancor

import (
	"math/big"

	"backend.v3/abis/generated/bancor"
	"backend.v3/abis/generated/openocean"
	"backend.v3/constants"
	"backend.v3/distribution"
	"backend.v3/pkg/multicall"
	"backend.v3/protocol"
	"backend.v3/state"
	"backend.v3/token"
	"backend.v3/trade"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/core/types"
)

type bancorCarbonProtocol struct {
	protocol.BaseStatefulProtocol[bancorCarbonState]

	strategyId *big.Int
	token0     token.Token
	token1     token.Token
}

func (p *bancorCarbonProtocol) NormalizeState(raw any, blockNumber uint64) any {
	if raw == nil {
		return &bancorCarbonState{Deleted: true}
	}
	raws := raw.([]any)
	strategy := new(bancor.Strategy)
	state := &bancorCarbonState{
		Strategy: fromBancorStrategy(abi.ConvertType(raws[0], strategy).(*bancor.Strategy)),
		Fee:      new(big.Int).SetUint64(uint64(raws[1].(uint32))),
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

// implements state.NillableStateful
func (p *bancorCarbonProtocol) NillableOnError(err error) bool {
	return true
}

func (p *bancorCarbonProtocol) Supports(t token.Token) bool {
	return p.token0.Equals(t) || p.token1.Equals(t)
}

func (p *bancorCarbonProtocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	state := p.State(blockNumber)
	if state == nil || state.Deleted {
		return nil
	}
	gas := big.NewInt(100_000)

	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		return state.compute(from, to, input), gas, nil
	}
}

func (p *bancorCarbonProtocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	amount := constants.BigOne
	if b.FirstInRoute {
		amount = b.EffectiveInput()
	}

	data, _ := p.Abi.Pack(
		"tradeBySourceAmount",
		from.Address(),
		to.Address(),
		[]bancor.TradeAction{{StrategyId: p.strategyId, Amount: amount}},
		constants.Deadline,
		constants.BigOne,
	)
	value := constants.BigZero
	if from.Native() {
		value = amount
	}
	target := p.Factory().(*BancorCarbonProtocolFactory).Address
	call := b.BuildCallWithTargetAndValue(data, target, value)
	bias := big.NewInt(4 + 32*7)

	if from.Native() {
		if b.FirstInRoute {
			b.Append(call)
		} else {
			b.SingleDistributionCall(from, call, bias)
		}
	} else {
		approve, approveBias := b.SafeApproveCall(from, target, amount)
		if b.FirstInRoute {
			b.Append(approve, call)
		} else {
			b.MultiDistributionCall(from, []openocean.IOpenOceanCallerCallDescription{approve, call}, []*big.Int{approveBias, bias})
		}
	}
}

func (p *bancorCarbonProtocol) processLog(s *bancorCarbonState, log *types.Log, header *types.Header) (*bancorCarbonState, error) {
	if s == nil {
		return nil, nil
	}

	switch log.Topics[0] {
	case p.Abi.Events["StrategyUpdated"].ID:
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
	case p.Abi.Events["StrategyDeleted"].ID:
		return &bancorCarbonState{
			Strategy: s.Strategy,
			Fee:      s.Fee,
			Deleted:  true,
		}, nil
	case p.Abi.Events["PairTradingFeePPMUpdated"].ID:
		event := new(bancor.BancorCarbonControllerPairTradingFeePPMUpdated)
		if err := state.Unpack(event, "PairTradingFeePPMUpdated", p.Abi, log); err != nil {
			return nil, err
		}
		return &bancorCarbonState{
			Strategy: s.Strategy,
			Fee:      big.NewInt(int64(event.NewFeePPM)),
		}, nil
	default:
		return nil, nil
	}

}
