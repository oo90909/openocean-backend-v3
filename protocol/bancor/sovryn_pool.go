package bancor

import (
	"math/big"

	"backend.v3/abis/generated/openocean"
	"backend.v3/constants"
	"backend.v3/distribution"
	"backend.v3/pkg/multicall"
	"backend.v3/protocol"
	"backend.v3/token"
	"backend.v3/trade"
	"github.com/ethereum/go-ethereum/common"
)

type sovrynProtocol struct {
	protocol.BaseStatefulProtocol[bancorV2State]

	token0        token.Token
	token1        token.Token
	version       uint16
	converterType uint16
}

func (p *sovrynProtocol) NormalizeState(raw any, blockNumber uint64) any {
	raws := raw.([]any)
	connector0 := raws[0].([]any)
	connector1 := raws[1].([]any)
	s := &bancorV2State{
		Connector0: bancorV2Connector{
			Balance:     connector0[0].(*big.Int),
			Weight:      new(big.Int).SetUint64(uint64(connector0[1].(uint32))),
			SaleEnabled: connector0[2].(bool),
		},
		Connector1: bancorV2Connector{
			Balance:     connector1[0].(*big.Int),
			Weight:      new(big.Int).SetUint64(uint64(connector1[1].(uint32))),
			SaleEnabled: connector1[2].(bool),
		},
		Fee: new(big.Int).SetUint64(uint64(raws[2].(uint32))),
	}
	if p.converterType == 2 {
		s = p.normalize(s, raws[3:])
	}
	return s
}

func (p *sovrynProtocol) normalize(s *bancorV2State, raws []any) *bancorV2State {
	s.Connector0.StakedBalance = raws[0].(*big.Int)
	s.Connector1.StakedBalance = raws[1].(*big.Int)
	weights := raws[2].([]any)
	if w := weights[0].(*big.Int); w.Cmp(constants.BigZero) > 0 {
		s.Connector0.Weight = w
	}
	if w := weights[1].(*big.Int); w.Cmp(constants.BigZero) > 0 {
		s.Connector1.Weight = w
	}

	primary, secondary := &s.Connector0, &s.Connector1
	t := p.token1
	if t.Native() {
		t = t.Wrapped()
	}
	if t.Address() == raws[3].(common.Address) {
		primary, secondary = secondary, primary
	}
	rate := raws[4].([]any)
	s.DynamicFee = calculateFeeToEquilibrium(
		primary.StakedBalance,
		secondary.StakedBalance,
		primary.Weight,
		secondary.Weight,
		rate[0].(*big.Int),
		rate[1].(*big.Int),
		raws[5].(*big.Int),
	)

	return s
}

func (p *sovrynProtocol) Calls() []*multicall.ContractCall {
	state := multicall.NewContract(p.Factory().(*BancorV2ProtocolFactory).state, &stateAbi)
	token0 := p.token0.Address()
	if p.token0.Native() {
		token0 = p.token0.Wrapped().Address()
	}
	token1 := p.token1.Address()
	if p.token1.Native() {
		token1 = p.token1.Wrapped().Address()
	}
	calls := []*multicall.ContractCall{
		state.Call("bancorV2ConverterConnector", p.Address(), token0),
		state.Call("bancorV2ConverterConnector", p.Address(), token1),
		state.Call("bancorV2ConverterFee", p.Address()),
	}
	if p.converterType == 2 {
		mc := multicall.NewContract(p.Address(), p.Abi)
		calls = append(calls,
			mc.Call("reserveStakedBalance", token0),
			mc.Call("reserveStakedBalance", token1),
			mc.Call("effectiveReserveWeights"),
			mc.Call("primaryReserveToken"),
			mc.Call("effectiveTokensRate"),
			mc.Call("dynamicFeeFactor"),
		)
	}
	return calls
}

func (p *sovrynProtocol) Supports(t token.Token) bool {
	return p.token0.Equals(t) || p.token1.Equals(t)
}

func (p *sovrynProtocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	state := p.State(blockNumber)
	if state == nil {
		return nil
	}
	gas := big.NewInt(220_000)
	zeroForOne := p.token0.Equals(from)

	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		return state.compute(zeroForOne, p.version, input), gas, nil
	}
}

func (p *sovrynProtocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	receiver := p.Receiver(b, args)
	amount := constants.BigOne
	if b.FirstInRoute {
		amount = b.EffectiveInput()
	}

	data, _ := networkAbi.Pack(
		"convertByPath",
		[]common.Address{sovrynToken(from), common.HexToAddress(p.Id()), sovrynToken(to)},
		amount,
		constants.BigOne,
		receiver,
		constants.ZeroAddress,
		constants.BigZero,
	)
	bias := big.NewInt(4 + 32)
	network := p.Factory().(*BancorV2ProtocolFactory).network

	if from.Native() {
		call := b.BuildCallWithTargetAndValue(data, network, amount)
		if b.FirstInRoute {
			b.Append(call)
		} else {
			b.SingleDistributionCall(from, call, bias)
		}
	} else {
		call := b.BuildCallWithTarget(data, network)
		approve, approveBias := b.SafeApproveCall(from, network, amount)
		if b.FirstInRoute {
			b.Append(approve, call)
		} else {
			b.MultiDistributionCall(from, []openocean.IOpenOceanCallerCallDescription{approve, call}, []*big.Int{approveBias, bias})
		}
	}
}

func sovrynToken(t token.Token) common.Address {
	if t.Native() {
		return t.Wrapped().Address()
	}
	return t.Address()
}
