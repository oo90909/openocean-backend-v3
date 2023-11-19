package curve

import "math/big"

func (s *curveV1State) calcTokenAmount(amounts []*big.Int, deposit bool) *big.Int {
	amp := s.A
	d0 := s.getBalancesD(s.Balances, amp)
	balances := make([]*big.Int, len(amounts))
	for i, b := range amounts {
		if !deposit {
			b = b.Neg(b)
		}
		balances[i] = new(big.Int).Add(s.Balances[i], b)
	}
	d1 := s.getBalancesD(balances, amp)
	diff := d1.Sub(d1, d0)
	return diff.Abs(diff).Mul(diff, s.TotalSupply).Div(diff, d0)
}
