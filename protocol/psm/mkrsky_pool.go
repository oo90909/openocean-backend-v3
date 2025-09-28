package psm

import (
	"math/big"

	"backend.v3/abis"
	"backend.v3/abis/generated/openocean"
	"backend.v3/constants"
	"backend.v3/distribution"
	"backend.v3/pkg/multicall"
	"backend.v3/protocol"
	"backend.v3/token"
	"backend.v3/trade"
)

type mkrSkyState struct {
	Rate       *big.Int `json:"r"`
	Fee        *big.Int `json:"fee"`
	TotalAsset *big.Int `json:"ta"`
}

type mkrSkyConverterProtocol struct {
	protocol.BaseStatefulProtocol[mkrSkyState]

	mkr token.Token
	sky token.Token
}

func (p *mkrSkyConverterProtocol) NormalizeState(raw any, blockNumber uint64) any {
	raws := raw.([]any)
	return &mkrSkyState{
		Rate:       raws[0].(*big.Int),
		Fee:        raws[1].(*big.Int),
		TotalAsset: raws[2].(*big.Int),
	}
}

func (p *mkrSkyConverterProtocol) Calls() []*multicall.ContractCall {
	mc := multicall.NewContract(p.Address(), p.Abi)
	return []*multicall.ContractCall{
		mc.Call("rate"),
		mc.Call("fee"),
		multicall.NewContract(p.sky.Address(), abis.Erc20Abi).Call("balanceOf", p.Address()),
	}
}

func (p *mkrSkyConverterProtocol) Supports(t token.Token) bool {
	return p.mkr.Equals(t) || p.sky.Equals(t)
}

func (p *mkrSkyConverterProtocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	state := p.State(blockNumber)
	if state == nil {
		return nil
	}
	gas := big.NewInt(90_000)

	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		var output *big.Int
		if from.Equals(p.mkr) {
			output = new(big.Int).Mul(input, state.Rate)
			if state.Fee != nil && state.Fee.Sign() > 0 {
				skyFee := new(big.Int).Div(new(big.Int).Mul(output, state.Fee), constants.BigPows[18])
				output = output.Sub(output, skyFee)
			}
			if state.TotalAsset != nil && output.Cmp(state.TotalAsset) > 0 {
				output = constants.BigZero
			}
		}
		return output, gas, nil
	}
}

func (p *mkrSkyConverterProtocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	amount := constants.BigOne
	if b.FirstInRoute {
		amount = b.EffectiveInput()
	}
	receiver := p.Receiver(b, args)

	var method string
	if from.Equals(p.mkr) {
		method = "mkrToSky"
	} else {
		method = "skyToMkr"
	}
	data, _ := p.Abi.Pack(method, receiver, amount)
	call := b.BuildCallWithTarget(data, p.Address())

	bias := big.NewInt(4 + 32)
	approve, approveBias := b.SafeApproveCall(from, p.Address(), amount)

	if b.FirstInRoute {
		b.Append(approve, call)
	} else {
		b.MultiDistributionCall(from, []openocean.IOpenOceanCallerCallDescription{approve, call}, []*big.Int{approveBias, bias})
	}
}
