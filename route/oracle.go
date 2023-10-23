package route

import (
	"math/big"

	"backend.v3/token"
)

type Oracle interface {
	PricesToNative(...token.Token) []*big.Int

	PricesToUsd(...token.Token) []float64
}
