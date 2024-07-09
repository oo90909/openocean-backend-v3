package lido

//lidoStaking
import (
	"math/big"

	"backend.v3/constants"
	"github.com/ethereum/go-ethereum/common/math"
)

type stakingState struct {
	Ratio *big.Int `json:"rt"`
}

func (s *stakingState) compute(input *big.Int, native bool, stEth bool) *big.Int {
	if native {
		if stEth {
			return new(big.Int).Sub(input, constants.BigOne)
		}
		return multiplyAndDivideFloor(input, s.Ratio, constants.BigPows[18])
	}
	if stEth {
		return multiplyAndDivideFloor(input, new(big.Int).Div(new(big.Int).Mul(constants.BigPows[18], constants.BigPows[18]), s.Ratio), constants.BigPows[18])
	}
	return multiplyAndDivideFloor(input, s.Ratio, constants.BigPows[18])
}

func multiplyAndDivideFloor(a *big.Int, b *big.Int, c *big.Int) *big.Int {

	return bigIntMin(new(big.Int).Add(bigIntMin(new(big.Int).Mul(new(big.Int).Div(a, c), b)),
		new(big.Int).Div(new(big.Int).Mul(new(big.Int).Mod(a, c), b), c)))
}

func bigIntMin(x *big.Int) *big.Int {
	if x.Cmp(math.MaxBig256) > 0 {
		return math.MaxBig256
	}
	return x
}
