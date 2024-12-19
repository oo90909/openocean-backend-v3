package psm

import (
	"math/big"

	"backend.v3/abis/generated/openocean"
	"backend.v3/constants"
	"backend.v3/distribution"
	"backend.v3/protocol"
	"backend.v3/token"
	"backend.v3/trade"
)

type daiUsdsConverterProtocol struct {
	protocol.BaseStatefulProtocol[protocol.NilState]

	dai  token.Token
	usds token.Token
}

func (p *daiUsdsConverterProtocol) Supports(t token.Token) bool {
	return p.dai.Equals(t) || p.usds.Equals(t)
}

func (p *daiUsdsConverterProtocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	gas := big.NewInt(145_000)

	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		return new(big.Int).Set(input), gas, nil
	}
}

func (p *daiUsdsConverterProtocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	amount := constants.BigOne
	if b.FirstInRoute {
		amount = b.EffectiveInput()
	}
	receiver := p.Receiver(b, args)

	var method string
	if from.Equals(p.dai) {
		method = "daiToUsds"
	} else {
		method = "usdsToDai"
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
