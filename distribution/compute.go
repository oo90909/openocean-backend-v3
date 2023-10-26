package distribution

import (
	"math/big"

	"backend.v3/constants"
)

type ComputationOutputs[B any] interface {
	Backend() B

	Partition() uint8

	Exclusive() bool

	Output(uint8) (*big.Int, *big.Int, error)
}

type Compute func(i uint8, input *big.Int) (*big.Int, *big.Int, error)

type output struct {
	output *big.Int
	gas    *big.Int
	err    error
}

type LazyComputationOutputs[B any] struct {
	backend   B
	inputs    []*big.Int
	partition uint8
	exclusive bool
	compute   Compute
	outputs   []*output
}

func NewLazyComputationOutputs[B any](backend B, input *big.Int, partition uint8, exclusive bool, compute Compute) ComputationOutputs[B] {
	return &LazyComputationOutputs[B]{
		backend:   backend,
		inputs:    Interpolation(input, partition),
		partition: partition,
		exclusive: exclusive,
		compute:   compute,
		outputs:   make([]*output, partition),
	}
}

func (o *LazyComputationOutputs[B]) Backend() B {
	return o.backend
}

func (o *LazyComputationOutputs[B]) Partition() uint8 {
	return o.partition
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
		value, gas, err := o.compute(i, o.inputs[i])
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

func (o *emptyComputationOutputs[B]) Partition() uint8 {
	return 0
}

func (o *emptyComputationOutputs[B]) Exclusive() bool {
	return false
}

func (o *emptyComputationOutputs[B]) Output(uint8) (*big.Int, *big.Int, error) {
	return constants.BigZero, constants.BigZero, nil
}
