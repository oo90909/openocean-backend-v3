package balancer

import (
	"math/big"
	"testing"

	"backend.v3/constants"
)

func TestV3StableState(t *testing.T) {
	var s v3StableState

	s.Balances = []*big.Int{big.NewInt(132659), big.NewInt(742080)}
	s.Amp = big.NewInt(2000000)
	s.SwapFee = big.NewInt(100000000000000)
	s.Rates = make([]*big.Int, 2)
	s.Rates[0], _ = new(big.Int).SetString("1199823542364897770", 0)
	s.Rates[1], _ = new(big.Int).SetString("1133806913881490575", 0)

	s.ScalingFactors = []*big.Int{constants.BigOne, constants.BigOne}

	t.Log(s.compute(0, 1, big.NewInt(1050000)))
}
