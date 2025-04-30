package distribution

import (
	"math/big"
	"slices"

	"backend.v3/constants"
)

type greedyDistribution[B any] struct {
	computationOutputsDistribution[B]
}

func (d *greedyDistribution[B]) Compute(priceToNative *big.Int, gasPrice *big.Int) Distribution {
	if priceToNative == nil {
		priceToNative = constants.BigZero
	}
	if gasPrice == nil {
		gasPrice = constants.BigZero
	}

	particpants := make([]*greedyParticpant, 0, len(d.outs))
	for i := range d.outs {
		if p := d.participant(i, priceToNative, gasPrice); p != nil {
			particpants = append(particpants, p)
		}
	}
	slices.SortStableFunc(particpants, func(a, b *greedyParticpant) int { return b.cmp(a) })

	// start chanlleging
	candidates := make([]*greedyParticpant, 0, len(particpants))
	candidates = append(candidates, particpants[0])
	parts := candidates[0].parts
	for parts <= d.partition {

	}

	d.output = new(big.Int)
	d.outputs = make([]*big.Int, len(particpants))
	d.estimatedGas = new(big.Int)
	d.distribution = make([]uint8, len(particpants))
	for _, c := range candidates {
		if c != nil {
			d.output = d.output.Add(d.output, c.output)
			d.outputs[c.index] = c.output
			d.estimatedGas = d.estimatedGas.Add(d.estimatedGas, c.gas)
			d.distribution[c.index] = c.parts
		}
	}
	return d
}

type greedyParticpant struct {
	particpant

	delta *big.Int
}

func (p *greedyParticpant) cmp(other *greedyParticpant) int {
	if p == other {
		return 0
	}
	if p.parts == other.parts {
		first := p.outputExcludeGas
		second := other.outputExcludeGas
		if first.Cmp(constants.BigZero) < 0 && second.Cmp(constants.BigZero) < 0 {
			first = p.output
			second = other.output
		}
		return first.Cmp(second)
	}
	return p.delta.Cmp(other.delta)
}

func (d *greedyDistribution[B]) participant(index int, priceToNative *big.Int, gasPrice *big.Int) *greedyParticpant {
	out := d.outs[index]

	output, gas, parts := d.floorOutput(out, 1, d.partition)
	if parts == 0 {
		return nil
	}
	gasFactor := new(big.Int).Mul(gas, priceToNative)
	gasFactor = gasFactor.Mul(gasFactor, gasPrice).Div(gasFactor, GasFactor)
	outputExcludeGas := new(big.Int).Sub(output, gasFactor)

	p := &greedyParticpant{
		particpant: particpant{
			index:            index,
			output:           output,
			gas:              gas,
			outputExcludeGas: outputExcludeGas,
			parts:            parts,
			exclusive:        out.Exclusive(),
		},
		delta: new(big.Int),
	}
	if parts == 1 {
		p.delta.Set(output)
	}
	return p
}

func (d *greedyDistribution[B]) floorOutput(out ComputationOutputs[B], lowParts, highParts uint8) (*big.Int, *big.Int, uint8) {
	output, gas, err := out.Output(lowParts - 1)
	if err == nil && output.Cmp(constants.BigZero) > 0 {
		return output, gas, lowParts
	}
	if highParts-lowParts == 1 {
		output, gas, err = out.Output(highParts - 1)
		if err == nil && output.Cmp(constants.BigZero) > 0 {
			return output, gas, highParts
		}
		return constants.BigZero, constants.BigZero, 0
	}

	pivot := (lowParts + highParts) / 2
	output, gas, err = out.Output(pivot - 1)
	if err == nil && output.Cmp(constants.BigZero) > 0 {
		return d.floorOutput(out, lowParts, pivot)
	}
	return d.floorOutput(out, pivot, highParts)
}

func (d *greedyDistribution[B]) delta(p *greedyParticpant, priceToNative *big.Int, gasPrice *big.Int) *greedyParticpant {
	return p
}
