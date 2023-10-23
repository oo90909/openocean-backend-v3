package route

import (
	"math/big"

	"backend.v3/distribution"
	"backend.v3/token"
)

type Route struct {
	from           token.Token
	to             token.Token
	partition      uint8
	pricesToNative map[string]*big.Int
	gasPrice       *big.Int

	subRoutes []*SubRoute
	out       distribution.ComputationOutputs[any]
	h         string
}

func (r *Route) hash() string {
	return ""
}
