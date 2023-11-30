package distribution

import (
	"math/big"

	"backend.v3/constants"
	"golang.org/x/exp/slices"
)

var (
	GasFactor = constants.BigPows[18]
	MinValue  = new(big.Int).Neg(new(big.Int).Exp(big.NewInt(10), big.NewInt(72), nil)) // -10^72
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

	EstimatedGas() *big.Int

	Distribution() []uint8

	Compute(priceToNative *big.Int, gasPrice *big.Int) Distribution
}

type computationOutputsDistribution[B any] struct {
	outs      []ComputationOutputs[B]
	partition uint8

	output       *big.Int
	outputs      []*big.Int
	estimatedGas *big.Int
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

func (d *computationOutputsDistribution[B]) EstimatedGas() *big.Int {
	return d.estimatedGas
}

func (d *computationOutputsDistribution[B]) Distribution() []uint8 {
	return d.distribution
}

func (d *computationOutputsDistribution[B]) Compute(priceToNative *big.Int, gasPrice *big.Int) Distribution {
	if priceToNative == nil {
		priceToNative = constants.BigZero
	}
	if gasPrice == nil {
		gasPrice = constants.BigZero
	}

	particpants := make([]*particpant, len(d.outs))
	for i := range d.outs {
		particpants[i] = d.participant(i, d.partition, priceToNative, gasPrice)
	}
	slices.SortStableFunc(particpants, func(a, b *particpant) int {
		first := a.outputExcludeGas
		second := b.outputExcludeGas
		if first.Cmp(constants.BigZero) < 0 && second.Cmp(constants.BigZero) < 0 {
			first = a.output
			second = b.output
		}
		// descending order
		return second.Cmp(first)
	})

	// start chanlleging
	candidates := make([]*particpant, len(particpants))
	candidates[0] = particpants[0]
	if !candidates[0].exclusive {
		for i := 0; i < len(particpants)-1; i++ {
			candidate := candidates[i]
			challenged := false

			challenger, j := d.nextChallenger(particpants, i)
			if j == -1 {
				break
			}

			candidateOutput, remained := candidate.outputExcludeGas, candidate.parts
			for parts := uint8(1); parts < remained; parts++ {
				candidate = d.participant(candidate.index, remained-parts, priceToNative, gasPrice)
				challenger = d.participant(challenger.index, parts, priceToNative, gasPrice)
				challengerOutput := new(big.Int).Add(candidate.outputExcludeGas, challenger.outputExcludeGas)
				if challengerOutput.Cmp(candidateOutput) > 0 {
					candidateOutput = challengerOutput
					candidates[i] = candidate
					candidates[j] = challenger
					challenged = true
				} else if challenged {
					break
				}
			}

			i = j - 1
			if !challenged {
				break
			}
		}
	}

	d.output = new(big.Int)
	d.outputs = make([]*big.Int, len(particpants))
	d.estimatedGas = new(big.Int)
	d.distribution = make([]uint8, len(particpants))
	for i, c := range candidates {
		if c == nil {
			d.outputs[i] = constants.BigZero
		} else {
			d.output = d.output.Add(d.output, c.output)
			d.outputs[i] = c.output
			d.estimatedGas = d.estimatedGas.Add(d.estimatedGas, c.gas)
			d.distribution[i] = c.parts
		}
	}
	return d
}

type particpant struct {
	index            int
	output           *big.Int
	gas              *big.Int
	outputExcludeGas *big.Int
	parts            uint8
	exclusive        bool
}

func (d *computationOutputsDistribution[B]) participant(index int, parts uint8, priceToNative *big.Int, gasPrice *big.Int) *particpant {
	out := d.outs[index]
	output, gas, err := out.Output(parts - 1)
	if err != nil {
		// TODO loggin error
		output, gas = constants.BigZero, constants.BigZero
	}
	gasFactor := new(big.Int).Mul(gas, priceToNative)
	gasFactor = gasFactor.Mul(gasFactor, gasPrice)
	gasFactor = gasFactor.Div(gasFactor, GasFactor)
	outputExcludeGas := new(big.Int)
	if output.Cmp(constants.BigZero) == 0 {
		outputExcludeGas = outputExcludeGas.Set(MinValue)
	} else {
		outputExcludeGas = outputExcludeGas.Sub(output, gasFactor)
	}
	return &particpant{
		index:            index,
		output:           output,
		gas:              gas,
		outputExcludeGas: outputExcludeGas,
		parts:            parts,
		exclusive:        out.Exclusive(),
	}
}

func (d *computationOutputsDistribution[B]) nextChallenger(particpants []*particpant, index int) (*particpant, int) {
	for i := index + 1; i < len(particpants); i++ {
		particpant := particpants[i]
		if !particpant.exclusive {
			return particpant, i
		}
	}
	return nil, -1
}
