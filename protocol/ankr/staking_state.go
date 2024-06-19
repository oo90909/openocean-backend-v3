package ankr

import (
	"math/big"

	"backend.v3/constants"
	"github.com/ethereum/go-ethereum/common/math"
)

type ankrStakingState struct {
	Ratio             *big.Int `json:"rt"`
	MinStake          *big.Int `json:"minSt"`
	MinUnstack        *big.Int `json:"minUnst"`
	FlashUnstakeFee   *big.Int `json:"fUnstFee"`
	FlashPoolCapacity *big.Int `json:"cap"`
}

func (s *ankrStakingState) stake(amount *big.Int) *big.Int {
	output := multiplyAndDivideFloor(amount, s.Ratio, constants.BigPows[18])
	if output.Cmp(s.MinStake) < 0 {
		output.SetUint64(0)
	}
	return output
}

func (s *ankrStakingState) unstake(shares *big.Int) (output *big.Int) {
	defer func() {
		if r := recover(); r != nil {
			output = constants.BigZero
		}
	}()

	output = multiplyAndDivideCeil(shares, constants.BigPows[18], s.Ratio)
	if output.Cmp(s.MinUnstack) < 0 {
		return output.SetUint64(0)
	}
	fee := new(big.Int).Mul(output, s.FlashUnstakeFee)
	output = output.Sub(output, fee.Div(fee, big.NewInt(10000)))
	if output.Cmp(s.FlashPoolCapacity) > 0 {
		output.SetUint64(0)
	}
	return
}

func multiplyAndDivideFloor(a, b, c *big.Int) *big.Int {
	y := new(big.Int).Mod(a, c)
	return saturatingAdd(
		saturatingMultiply(new(big.Int).Div(a, c), b),
		y.Mul(y, b).Div(y, c),
	)
}

func multiplyAndDivideCeil(a, b, c *big.Int) *big.Int {
	y := new(big.Int).Mod(a, c)
	return saturatingAdd(
		saturatingMultiply(new(big.Int).Div(a, c), b),
		y.Mul(y, b).Add(y, new(big.Int).Sub(c, constants.BigOne)).Div(y, c),
	)
}

func saturatingMultiply(x, y *big.Int) *big.Int {
	r := new(big.Int)
	if x.Cmp(constants.BigZero) == 0 {
		return r
	}
	r = r.Mul(x, y)
	if r.Cmp(math.MaxBig256) > 0 {
		r.Set(math.MaxBig256)
	}
	return r
}

func saturatingAdd(x, y *big.Int) *big.Int {
	r := new(big.Int).Add(x, y)
	if r.Cmp(math.MaxBig256) > 0 {
		r.Set(math.MaxBig256)
	}
	return r
}
