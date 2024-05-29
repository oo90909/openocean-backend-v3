package abdk

import (
	"math/big"
)

var (
	zero = big.NewInt(0)
	one  = big.NewInt(1)
)

func Sqrt(x *big.Int) *big.Int {
	if x.Cmp(zero) == 0 {
		return new(big.Int)
	}

	// Set the initial guess to the least power of two that is greater than or equal to sqrt(x).
	guess := new(big.Int).Set(x)
	result := big.NewInt(1)
	aux := new(big.Int)
	for _, power := range []int64{64, 32, 16, 8, 4, 2, 1} {
		if power == 1 {
			if guess.Cmp(aux.SetInt64(8)) >= 0 {
				result.Lsh(result, 1)
			}
		} else {
			if guess.Cmp(aux.Lsh(one, uint(power*2))) >= 0 {
				guess.Rsh(guess, uint(power*2))
				result.Lsh(result, uint(power))
			}
		}
	}

	roundDown := new(big.Int)
	for i := 0; i < 7; i++ { // Seven iterations should be enough
		roundDown.Div(x, result)
		result.Add(result, roundDown).Rsh(result, 1)
	}
	if result.Cmp(roundDown.Div(x, result)) >= 0 {
		return roundDown
	}
	return result
}
