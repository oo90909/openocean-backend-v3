package gsm

import (
	"math/big"

	"backend.v3/abis"
	"backend.v3/abis/generated/gsm"
	"backend.v3/abis/generated/openocean"
	"backend.v3/constants"
	"backend.v3/distribution"
	"backend.v3/pkg/slices"
	"backend.v3/protocol"
	"backend.v3/protocol/uniswap/math"
	"backend.v3/token"
	"backend.v3/trade"
)

var (
	priceRatio = constants.BigPows[18]
	maxFee     = constants.BigPows[4]
	buyFee     = big.NewInt(20)
)

type gsmProtocol struct {
	protocol.BaseProtocol

	gho   token.Token
	asset token.Token
}

func (p *gsmProtocol) Supports(t token.Token) bool {
	return p.gho.Equals(t) || p.asset.Equals(t)
}

func (p *gsmProtocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	// TODO handle dynamic buy through caller contract
	if from.Equals(p.gho) {
		if slices.Some(args.Prev, func(_ int, e protocol.Protocol) bool {
			return !e.Flags().Slipless
		}) {
			return nil
		}
	}
	var gas *big.Int
	if from.Equals(p.gho) {
		gas = big.NewInt(130_000)
	} else {
		gas = big.NewInt(100_000)
	}

	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		var output *big.Int
		if from.Equals(p.gho) {
			output = p.buy(input)
		} else {
			output = p.sell(input)
		}
		return output, gas, nil
	}
}

func (p *gsmProtocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	amount := constants.BigOne
	if b.FirstInRoute {
		amount = b.EffectiveInput()
	}
	receiver := p.Receiver(b, args)

	abi := abis.Get(gsm.GsmABI)
	var data []byte
	if from.Equals(p.gho) {
		data, _ = abi.Pack("buyAsset", args.Output, receiver)
	} else {
		data, _ = abi.Pack("sellAsset", amount, receiver)
	}
	call := b.BuildCallWithTarget(data, p.Address())
	bias := big.NewInt(4)
	approve, approveBias := b.SafeApproveCall(from, p.Address(), amount)

	if b.FirstInRoute {
		b.Append(approve, call)
	} else {
		b.MultiDistributionCall(from, []openocean.IOpenOceanCallerCallDescription{approve, call}, []*big.Int{approveBias, bias})
	}
}

func (p *gsmProtocol) buy(amount *big.Int) *big.Int {
	amount = math.MulDivRoundingDown(amount, maxFee, new(big.Int).Add(maxFee, buyFee))
	return math.MulDivRoundingDown(amount, constants.BigPows[p.asset.Decimals()], priceRatio)
}

func (p *gsmProtocol) sell(amount *big.Int) *big.Int {
	return math.MulDivRoundingDown(amount, priceRatio, constants.BigPows[p.asset.Decimals()])
}
