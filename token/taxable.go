package token

import (
	"math/big"

	"backend.v3/constants/chain"
	"github.com/ethereum/go-ethereum/common"
)

type TaxableToken interface {
	Token

	Input(input *big.Int) *big.Int

	Output(output *big.Int) *big.Int
}

type simpleTaxableToken struct {
	token

	inputFunc  func(input *big.Int) *big.Int
	outputFunc func(output *big.Int) *big.Int
}

func (t *simpleTaxableToken) Input(input *big.Int) *big.Int {
	return t.inputFunc(input)
}

func (t *simpleTaxableToken) Output(output *big.Int) *big.Int {
	return t.outputFunc(output)
}

var _ = NewCachedTokenFunc(chain.Linea, common.HexToAddress("0x5ba62cbdab03ac70652293e5f5f8afc919cffd78"), func() Token {
	// burnFee := constants.BigZero
	fundFee := big.NewInt(500)
	denomintor := big.NewInt(10000)
	return &simpleTaxableToken{
		token: token{
			chainId:  chain.Linea,
			address:  common.HexToAddress("0x5ba62cbdab03ac70652293e5f5f8afc919cffd78"),
			decimals: 18,
			symbol:   "FLY",
			name:     "FlyWheel",
		},
		inputFunc: func(input *big.Int) *big.Int {
			r := new(big.Int).Mul(input, fundFee)
			return r.Div(r, denomintor).Sub(input, r)
		},
		outputFunc: func(output *big.Int) *big.Int {
			r := new(big.Int).Mul(output, fundFee)
			return r.Div(r, denomintor).Sub(output, r)
		},
	}
})
