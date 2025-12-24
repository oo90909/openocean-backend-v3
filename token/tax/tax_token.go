package tax

import (
	"math/big"

	"backend.v3/constants/chain"
	"backend.v3/protocol"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/common"
)

type TaxTokenArgs struct {
	Prev             []protocol.Protocol
	PrevOutputs      []*big.Int
	PrevDistribution []uint8
	Current          protocol.Protocol
	Next             []protocol.Protocol
}

type TaxToken interface {
	token.Token

	Input(input *big.Int, args TaxTokenArgs) *big.Int

	Output(output *big.Int, args TaxTokenArgs) *big.Int
}

type simpleTaxToken struct {
	token.Token

	inputFunc  func(input *big.Int, args TaxTokenArgs) *big.Int
	outputFunc func(output *big.Int, args TaxTokenArgs) *big.Int
}

func (t *simpleTaxToken) Input(input *big.Int, args TaxTokenArgs) *big.Int {
	return t.inputFunc(input, args)
}

func (t *simpleTaxToken) Output(output *big.Int, args TaxTokenArgs) *big.Int {
	return t.outputFunc(output, args)
}

var _ = token.NewCachedTokenFunc(chain.Linea, common.HexToAddress("0x5ba62cbdab03ac70652293e5f5f8afc919cffd78"), func() token.Token {
	// burnFee := constants.BigZero
	fundFee := big.NewInt(500)
	denomintor := big.NewInt(10000)
	return &simpleTaxToken{
		Token: token.NewToken(
			chain.Linea,
			common.HexToAddress("0x5ba62cbdab03ac70652293e5f5f8afc919cffd78"),
			18,
			"FLY",
			"FlyWheel",
		),
		inputFunc: func(input *big.Int, args TaxTokenArgs) *big.Int {
			r := new(big.Int).Mul(input, fundFee)
			return r.Div(r, denomintor).Sub(input, r)
		},
		outputFunc: func(output *big.Int, args TaxTokenArgs) *big.Int {
			r := new(big.Int).Mul(output, fundFee)
			return r.Div(r, denomintor).Sub(output, r)
		},
	}
})

var _ = token.NewCachedTokenFunc(chain.Base, common.HexToAddress("0x1a85b97f8b0e1cee4d5500e093f5970a2aeb3fb8"), func() token.Token {
	fundFee := big.NewInt(1000)
	denomintor := big.NewInt(10000)
	return &simpleTaxToken{
		Token: token.NewToken(
			chain.Base,
			common.HexToAddress("0x1a85b97f8b0e1cee4d5500e093f5970a2aeb3fb8"),
			18,
			"AEROSTRAT",
			"Aerostrategy",
		),
		inputFunc: func(input *big.Int, args TaxTokenArgs) *big.Int {
			r := new(big.Int).Mul(input, fundFee)
			return r.Div(r, denomintor).Sub(input, r)
		},
		outputFunc: func(output *big.Int, args TaxTokenArgs) *big.Int {
			r := new(big.Int).Mul(output, fundFee)
			return r.Div(r, denomintor).Sub(output, r)
		},
	}
})

func init() {
	token.RegisterHook(chain.Base, virtualAgentTokenHook)
}
