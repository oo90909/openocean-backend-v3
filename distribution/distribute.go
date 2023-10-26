package distribution

import (
	"math/big"

	"backend.v3/constants"
)

var (
	GasFactor = constants.BigPows[18]
	MinValue  = new(big.Int).Neg(new(big.Int).Exp(big.NewInt(10), big.NewInt(72), nil))
)

func Interpolation(value *big.Int, partition uint8) []*big.Int {
	results := make([]*big.Int, partition)
	for i := 0; i < int(partition); i++ {
		r := new(big.Int).Mul(value, big.NewInt(int64(i+1)))
		r = r.Div(r, big.NewInt(int64(partition)))
		results[i] = r
	}
	return results
}

type Distribution interface {
	Output() *big.Int

	Outputs() []*big.Int

	EstimateGas() *big.Int

	Distribution() []uint8

	Compute() Distribution
}

type computationOutputsDistribution[B any] struct {
	outs      []ComputationOutputs[B]
	partition uint8

	output       *big.Int
	outputs      []*big.Int
	estimateGas  *big.Int
	distribution []uint8
}

func NewComputationOutputsDistribution[B any](outputs []ComputationOutputs[B], partition uint8) Distribution {
	return &computationOutputsDistribution[B]{outs: outputs, partition: partition}
}

func (d *computationOutputsDistribution[B]) Output() *big.Int {
	return d.output
}

func (d *computationOutputsDistribution[B]) Outputs() []*big.Int {
	return d.outputs
}

func (d *computationOutputsDistribution[B]) EstimateGas() *big.Int {
	return d.estimateGas
}

func (d *computationOutputsDistribution[B]) Distribution() []uint8 {
	return d.distribution
}

func (d *computationOutputsDistribution[B]) Compute() Distribution {
	return d // TODO
}
