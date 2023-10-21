package route

import (
	"math/big"

	"backend.v3/constants"
)

type ComputationOutputs[B any] interface {
	Backend() B

	Exclusive() bool

	Output(uint8) (*big.Int, *big.Int, error)
}

type output struct {
	output *big.Int
	gas    *big.Int
	err    error
}

type LazyComputationOutputs[B any] struct {
	backend   B
	inputs    []*big.Int
	compute   func(input *big.Int) (*big.Int, *big.Int, error)
	exclusive bool
	outputs   []*output
}

func NewLazyComputationOutputs[B any](backend B, inputs []*big.Int, compute func(input *big.Int) (*big.Int, *big.Int, error), exclusive bool) ComputationOutputs[B] {
	return &LazyComputationOutputs[B]{
		backend:   backend,
		inputs:    inputs,
		compute:   compute,
		exclusive: exclusive,
		outputs:   make([]*output, 0, len(inputs)),
	}
}

func (o *LazyComputationOutputs[B]) Backend() B {
	return o.backend
}

func (o *LazyComputationOutputs[B]) Exclusive() bool {
	return o.exclusive
}

func (o *LazyComputationOutputs[B]) Output(i uint8) (*big.Int, *big.Int, error) {
	if o.compute != nil {
		out := o.outputs[i]
		if out != nil {
			return out.output, out.gas, out.err
		}
		value, gas, err := o.compute(o.inputs[i])
		o.outputs[i] = &output{output: value, gas: gas, err: err}
		return value, gas, err
	}
	return constants.BigZero, constants.BigZero, nil
}

type emptyComputationOutputs[B any] struct {
	backend B
}

func NewEmptyComputationOutputs[B any](backend B) ComputationOutputs[B] {
	return &emptyComputationOutputs[B]{backend: backend}
}

func (o *emptyComputationOutputs[B]) Backend() B {
	return o.backend
}

func (o *emptyComputationOutputs[B]) Exclusive() bool {
	return false
}

func (o *emptyComputationOutputs[B]) Output(uint8) (*big.Int, *big.Int, error) {
	return constants.BigZero, constants.BigZero, nil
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
