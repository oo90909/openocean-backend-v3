package bancor

import (
	"math/big"

	"backend.v3/constants"
	"github.com/ethereum/go-ethereum/common/math"
)

func calculateTradeTargetAmount(x, y, z, a, b *big.Int) (*big.Int, error) {
	if a.Cmp(constants.BigZero) == 0 {
		if b.Cmp(constants.BigZero) == 0 {
			return nil, errDisabled
		}
		return mulDivF(x, u256(new(big.Int).Mul(b, b)), new(big.Int).Mul(one, one))
	}

	t1 := u256(new(big.Int).Mul(z, one))
	t2 := u256(new(big.Int).Add(
		u256(new(big.Int).Mul(y, a)),
		u256(new(big.Int).Mul(z, b)),
	))
	t3 := u256(new(big.Int).Mul(t2, x))

	f1 := minFactor(t1, t1)
	f2 := minFactor(t3, a)
	f := math.BigMax(f1, f2)

	t4, err := mulDivC(t1, t1, f)
	if err != nil {
		return nil, err
	}
	t5, err := mulDivC(t3, a, f)
	if err != nil {
		return nil, err
	}
	return mulDivF(t2, t3.Div(t3, f), t4.Add(t4, t5))
}

func mulDivF(x, y, z *big.Int) (*big.Int, error) {
	hi, lo := mul512(x, y)
	if hi.Cmp(constants.BigZero) == 0 {
		return new(big.Int).Div(lo, z), nil
	}
	if hi.Cmp(z) >= 0 {
		return nil, errOverflow
	}

	m := mulMod(x, y, z)
	hi, lo = sub512(hi, lo, m)
	if hi.Cmp(constants.BigZero) == 0 {
		return new(big.Int).Div(lo, z), nil
	}

	p := u256(new(big.Int).Sub(constants.BigZero, z))
	p = p.And(p, z)
	q := div512(hi, lo, p)
	r := inv256(new(big.Int).Div(z, p))
	return u256(q.Mul(q, r)), nil
}

func mulDivC(x, y, z *big.Int) (*big.Int, error) {
	w, err := mulDivF(x, y, z)
	if err != nil {
		return nil, err
	}
	if mulMod(x, y, z).Cmp(constants.BigZero) > 0 {
		if w.Cmp(math.MaxBig256) >= 0 {
			return nil, errOverflow
		}
		return u256(w.Add(w, constants.BigOne)), nil
	}
	return w, nil
}

func mul512(x, y *big.Int) (p, q *big.Int) {
	p = mulMod(x, y, math.MaxBig256)
	q = u256(new(big.Int).Mul(x, y))
	if p.Cmp(q) >= 0 {
		return p.Sub(p, q), q
	}
	p = u256(p.Sub(p, q))
	return p.Sub(p, constants.BigOne), q
}

func sub512(hi, lo, y *big.Int) (*big.Int, *big.Int) {
	if lo.Cmp(y) >= 0 {
		return hi, new(big.Int).Sub(lo, y)
	}
	return new(big.Int).Sub(hi, constants.BigOne), u256(new(big.Int).Sub(lo, y))
}

func div512(hi, lo, pow *big.Int) *big.Int {
	r := u256(new(big.Int).Sub(constants.BigZero, pow))
	r = u256(r.Div(r, pow).Add(r, constants.BigOne))
	r = u256(r.Mul(hi, r)).Or(r, new(big.Int).Div(lo, pow))
	return r
}

func inv256(d *big.Int) *big.Int {
	x := big.NewInt(1)
	for i := 0; i < 8; i++ {
		x = u256(x.Mul(x, u256(new(big.Int).Sub(big.NewInt(2), u256(new(big.Int).Mul(x, d))))))
	}
	return x
}

func mulMod(x, y, z *big.Int) *big.Int {
	r := new(big.Int).Set(x)
	return u256(r.Mul(r, y).Mod(r, z))
}

func minFactor(x, y *big.Int) *big.Int {
	hi, lo := mul512(x, y)
	if hi.Cmp(u256(lo.Not(lo))) > 0 {
		return hi.Add(hi, big.NewInt(2))
	}
	return hi.Add(hi, constants.BigOne)
}

func u256(v *big.Int) *big.Int {
	if v.Cmp(constants.BigZero) < 0 || v.Cmp(math.MaxBig256) > 0 {
		// if overflow
		return math.U256(v)
	}
	return v
}
