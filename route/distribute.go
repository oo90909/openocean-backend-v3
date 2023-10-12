package route

import "math/big"

type ComputationOutputs[B any] interface {
	Backend() B

	PairHash() string

	Hash() string

	Next(uint8) (*big.Int, *big.Int, bool)

	Partition() uint8
}

func Interpolation(value *big.Int, partition uint8) []*big.Int {
	results := make([]*big.Int, partition)
	for i := 0; i < int(partition); i++ {
		r := big.NewInt(0).Set(value)
		r = r.Mul(r, big.NewInt(int64(i+1)))
		r = r.Div(r, big.NewInt(int64(partition)))
		results[i] = r
	}
	return results
}
