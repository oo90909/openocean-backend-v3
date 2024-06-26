package trade

import (
	"math/big"
)

var (
	CallDistributionAll    = CallDistribution{}
	CallDistributionSingle = CallDistribution{1, 1}
)

type CallDistribution struct {
	Numerator   uint64
	Denominator uint64
}

func (cd CallDistribution) Encode() *big.Int {
	if cd.Single() {
		r := big.NewInt(1)
		return r.Lsh(r, 128).Add(r, big.NewInt(1))
	}
	r := new(big.Int).SetUint64(cd.Numerator)
	return r.Lsh(r, 128).Add(r, new(big.Int).SetUint64(cd.Denominator))
}

func (cd CallDistribution) All() bool {
	return cd.Numerator == 0 && cd.Denominator == 0
}

func (cd CallDistribution) Single() bool {
	return cd.Numerator == cd.Denominator
}

func (cd CallDistribution) Amount(amount *big.Int) *big.Int {
	result := new(big.Int).Set(amount)
	if cd.Single() {
		return result
	}
	return result.Mul(result, new(big.Int).SetUint64(cd.Numerator)).Div(result, new(big.Int).SetUint64(cd.Denominator))
}

func (cd CallDistribution) mul(other CallDistribution) CallDistribution {
	numerator := cd.Numerator * other.Numerator
	denominator := cd.Denominator * other.Denominator
	d := gcd(denominator, numerator)
	return CallDistribution{Numerator: numerator / d, Denominator: denominator / d}
}

func (cd CallDistribution) sub(other CallDistribution) CallDistribution {
	numerator := cd.Numerator*other.Denominator - other.Numerator*cd.Denominator
	denominator := cd.Denominator * (other.Denominator - other.Numerator)
	d := gcd(denominator, numerator)
	return CallDistribution{Numerator: numerator / d, Denominator: denominator / d}
}

func gcd(x, y uint64) uint64 {
	if y == 0 {
		return x
	}
	return gcd(y, x%y)
}

type DistributedValue[V any] struct {
	Index int
	Part  uint8
	Value V
}

type Distributed[V any] []DistributedValue[V]

func (d Distributed[V]) Distribution() []uint8 {
	result := make([]uint8, len(d))
	for i := range d {
		result[i] = d[i].Part
	}
	return result
}

func (d Distributed[V]) Values() []V {
	values := make([]V, len(d))
	for i := range d {
		values[i] = d[i].Value
	}
	return values
}

func (d Distributed[V]) Range(cb func(index int, part uint8, value V, cd CallDistribution)) {
	for i := range d {
		cd := CallDistributionAll
		if len(d) > 1 {
			cd = d.callDistribution(i)
		}
		cb(d[i].Index, d[i].Part, d[i].Value, cd)
	}
}

func (d Distributed[V]) callDistribution(index int) CallDistribution {
	numerator := d[index].Part
	var denominator uint8
	for i := index; i < len(d); i++ {
		denominator += d[i].Part
	}
	return CallDistribution{Numerator: uint64(numerator), Denominator: uint64(denominator)}
}
