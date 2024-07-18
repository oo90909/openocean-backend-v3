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

type bancorV2Protocol struct {
	protocol.BaseStatefulProtocol[bancorV2State]

	token0  token.Token
	token1  token.Token
	version uint16
}

func (p *bancorV2Protocol) NormalizeState(raw any, blockNumber uint64) any {
	raws := raw.([]any)
	connector0 := raws[0].([]any)
	connector1 := raws[1].([]any)
	return &bancorV2State{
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
}

func (p *bancorV2Protocol) Calls() []*multicall.ContractCall {
	state := multicall.NewContract(p.Factory().(*BancorV2ProtocolFactory).state, &stateAbi)
	return []*multicall.ContractCall{
		state.Call("bancorV2ConverterConnector", p.Address(), p.token0.Address()),
		state.Call("bancorV2ConverterConnector", p.Address(), p.token1.Address()),
		state.Call("bancorV2ConverterFee", p.Address()),
	}
}

func (p *bancorV2Protocol) Supports(t token.Token) bool {
	return p.token0.Equals(t) || p.token1.Equals(t)
}

func (p *bancorV2Protocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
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

func (p *bancorV2Protocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	receiver := p.Receiver(b, args)
	amount := constants.BigOne
	if b.FirstInRoute {
		amount = b.EffectiveInput()
	}

	data, _ := networkAbi.Pack(
		"convertByPath",
		[]common.Address{from.Address(), common.HexToAddress(p.Id()), to.Address()},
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

type bancorV2DelegateProtocol struct {
	protocol.BaseProtocol

	p0 protocol.Protocol
	p1 protocol.Protocol
}

func (p *bancorV2DelegateProtocol) Delegates() []protocol.Protocol {
	return []protocol.Protocol{p.p0, p.p1}
}

func (p *bancorV2DelegateProtocol) Supports(t token.Token) bool {
	return p.p0.Supports(t) || p.p1.Supports(t)
}

func (p *bancorV2DelegateProtocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	p0, p1 := p.p0, p.p1
	if to.SortsBefore(from) {
		p0, p1 = p1, p0
	}
	pivot := p.Factory().(*BancorV2ProtocolFactory).pivot
	compute0 := p0.Compute(from, pivot, blockNumber, args)
	compute1 := p1.Compute(pivot, to, blockNumber, args)
	if compute0 == nil || compute1 == nil {
		return nil
	}

	return func(i uint8, input *big.Int) (*big.Int, *big.Int, error) {
		output, _, err := compute0(i, input)
		if err != nil {
			return constants.BigZero, constants.BigZero, err
		}
		return compute1(i, output)
	}
}

func (p *bancorV2DelegateProtocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	receiver := p.Receiver(b, args)
	amount := constants.BigOne
	if b.FirstInRoute {
		amount = b.EffectiveInput()
	}

	pivot := p.Factory().(*BancorV2ProtocolFactory).pivot
	if pivot.Native() {
		pivot = pivot.Wrapped()
	}
	p0, p1 := p.p0, p.p1
	if to.SortsBefore(from) {
		p0, p1 = p1, p0
	}

	data, _ := networkAbi.Pack(
		"convertByPath",
		[]common.Address{from.Address(), common.HexToAddress(p0.Id()), pivot.Address(), common.HexToAddress(p1.Id()), to.Address()},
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
