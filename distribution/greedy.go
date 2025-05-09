package distribution

import (
	"cmp"
	"container/list"
	"math/big"
	"slices"

	"backend.v3/constants"
)

type greedyDistribution[B any] struct {
	simpleDistribution[B]
}

func NewGreedyDistribution[B any](outputs []ComputationOutputs[B], partition uint8) Distribution {
	return &greedyDistribution[B]{
		simpleDistribution: simpleDistribution[B]{
			outs:      outputs,
			partition: partition,
		},
	}
}

func (d *greedyDistribution[B]) Compute(priceToNative *big.Int, gasPrice *big.Int) Distribution {
	if priceToNative == nil {
		priceToNative = constants.BigZero
	}
	if gasPrice == nil {
		gasPrice = constants.BigZero
	}

	floorParts := d.partition
	exclusives := make([]*greedyParticipant, 0)
	participants := make([]*greedyParticipant, 0, len(d.outs))
	for i, out := range d.outs {
		if p := d.participant(i, priceToNative, gasPrice); p != nil {
			if out.Exclusive() {
				exclusives = append(exclusives, p)
			} else {
				floorParts = min(floorParts, p.floorParts)
				participants = append(participants, p)
			}
		}
	}

	candidates := make(map[int]*greedyParticipant)
	if len(participants) > 0 {
		steps := list.New()
		for steps.Len() < int(d.partition) {
			slices.SortStableFunc(participants, func(a, b *greedyParticipant) int {
				if a.deltaParts() == b.deltaParts() {
					first := a.deltaExcludeGas
					second := b.deltaExcludeGas
					if first.Cmp(constants.BigZero) <= 0 || second.Cmp(constants.BigZero) <= 0 {
						first = a.delta
						second = b.delta
					}
					return second.Cmp(first)
				}
				return cmp.Compare(b.parts, a.parts)
			})

			var leader *greedyParticipant
			for _, p := range participants {
				if p.deltaParts() <= floorParts {
					leader = p
				} else if ok := d.challenge(p, steps, candidates); ok {
					leader = p
				}
				if leader != nil {
					break
				}
			}
			candidates[leader.index] = d.proceed(leader.asNext(), steps, priceToNative, gasPrice)
		}
	}

	d.output = new(big.Int)
	d.outputs = make([]*big.Int, len(d.outs))
	d.estimatedGas = new(big.Int)
	d.distribution = make([]uint8, len(d.outs))
	for _, c := range candidates {
		d.output = d.output.Add(d.output, c.output)
		d.outputs[c.index] = c.output
		d.estimatedGas = d.estimatedGas.Add(d.estimatedGas, c.gas)
		d.distribution[c.index] = c.parts
	}

	if len(exclusives) > 0 {
		slices.SortStableFunc(exclusives, func(a, b *greedyParticipant) int {
			first := a.outputExcludeGas
			second := b.outputExcludeGas
			if first.Cmp(constants.BigZero) < 0 && second.Cmp(constants.BigZero) < 0 {
				first = a.output
				second = b.output
			}
			return second.Cmp(first)
		})
		if ex := exclusives[0]; ex.output.Cmp(d.output) > 0 {
			d.output = ex.output
			clear(d.outputs)
			d.outputs[ex.index] = ex.output
			d.estimatedGas = ex.gas
			clear(d.distribution)
			d.distribution[ex.index] = ex.parts
		}
	}

	return d
}

type greedyParticipant struct {
	participant

	floorParts      uint8
	delta           *big.Int
	deltaExcludeGas *big.Int
	next            struct {
		output           *big.Int
		gas              *big.Int
		outputExcludeGas *big.Int
		parts            uint8
	}
}

type deltaStep struct {
	index           int
	parts           uint8
	delta           *big.Int
	deltaExcludeGas *big.Int
}

var blankStep = deltaStep{index: -1}

func (p *greedyParticipant) deltaParts() uint8 {
	if max(p.parts, p.next.parts) == p.floorParts {
		return p.floorParts
	}
	return 1
}

func (p *greedyParticipant) deltaStep() deltaStep {
	if p.delta.Cmp(constants.BigZero) == 0 && p.deltaExcludeGas.Cmp(constants.BigZero) == 0 {
		return blankStep
	}
	return deltaStep{
		index:           p.index,
		parts:           p.parts,
		delta:           p.delta,
		deltaExcludeGas: p.deltaExcludeGas,
	}
}

func (p *greedyParticipant) asNext() *greedyParticipant {
	if p.next.parts > 0 && p.next.output.Cmp(p.output) > 0 {
		p.output = p.next.output
		p.gas = p.next.gas
		p.outputExcludeGas = p.next.outputExcludeGas
		p.parts = p.next.parts
	}
	return p
}

func (d *greedyDistribution[B]) proceed(p *greedyParticipant, steps *list.List, priceToNative *big.Int, gasPrice *big.Int) *greedyParticipant {
	parts := p.deltaParts()
	for i := range parts {
		if i == parts-1 {
			steps.PushBack(p.deltaStep())
		} else {
			steps.PushBack(blankStep)
		}
	}

	if steps.Len() < int(d.partition) {
		out := d.outs[p.index]
		output, gas, err := out.Output(p.parts)
		if err != nil {
			output, gas = constants.BigZero, constants.BigZero
		}
		gasFactor := new(big.Int).Mul(gas, priceToNative)
		gasFactor = gasFactor.Mul(gasFactor, gasPrice).Div(gasFactor, GasFactor)
		outputExcludeGas := new(big.Int).Sub(output, gasFactor)

		if output.Cmp(p.output) > 0 {
			p.delta = new(big.Int).Sub(output, p.output)
			p.deltaExcludeGas = new(big.Int).Sub(outputExcludeGas, p.outputExcludeGas)
			p.next.output = output
			p.next.gas = gas
			p.next.outputExcludeGas = outputExcludeGas
			p.next.parts = p.parts + 1
		} else { // usually means output drop down to zero
			p.delta = constants.BigZero
			p.deltaExcludeGas = constants.BigZero
		}
	}
	return p
}

func (d *greedyDistribution[B]) rollback(p *greedyParticipant, step deltaStep) *greedyParticipant {
	if step.parts == p.floorParts {
		// reset to initial state
		p.output = step.delta
		p.outputExcludeGas = step.deltaExcludeGas
		p.parts = step.parts

		p.next.output = nil
		p.next.gas = nil
		p.next.outputExcludeGas = nil
		p.next.parts = 0
	} else {
		// rollback one step
		p.next.output = p.output
		p.next.gas = p.gas
		p.next.outputExcludeGas = p.outputExcludeGas
		p.next.parts = p.parts

		p.output = new(big.Int).Sub(p.output, step.delta)
		p.outputExcludeGas = new(big.Int).Sub(p.outputExcludeGas, step.deltaExcludeGas)
		p.parts--
	}
	p.delta = step.delta
	p.deltaExcludeGas = step.deltaExcludeGas
	return p
}

func (d *greedyDistribution[B]) challenge(p *greedyParticipant, steps *list.List, candidates map[int]*greedyParticipant) bool {
	var challenged bool
	if parts := p.deltaParts(); steps.Len() >= int(parts) {
		delta := new(big.Int)
		deltaExcludeGas := new(big.Int)
		elements := make([]*list.Element, 0)
		for el := steps.Back(); el != nil; el = el.Prev() {
			elements = append(elements, el)
			if step := el.Value.(deltaStep); step != blankStep {
				delta = delta.Add(delta, step.delta)
				deltaExcludeGas = deltaExcludeGas.Add(deltaExcludeGas, step.deltaExcludeGas)
			}

			if parts--; parts == 0 {
				if el = el.Prev(); el != nil && el.Value.(deltaStep) == blankStep {
					return false
				}
				break
			}
		}

		if p.deltaExcludeGas.Cmp(constants.BigZero) <= 0 || deltaExcludeGas.Cmp(constants.BigZero) <= 0 {
			challenged = p.delta.Cmp(delta) > 0
		} else {
			challenged = p.deltaExcludeGas.Cmp(deltaExcludeGas) > 0
		}
		if challenged {
			for _, el := range elements {
				if step := steps.Remove(el).(deltaStep); step != blankStep {
					c := candidates[step.index]
					c = d.rollback(candidates[step.index], step)
					if c.next.parts == 0 && c.parts == c.floorParts {
						delete(candidates, step.index)
					}
				}
			}
		}
	}
	return challenged
}

func (d *greedyDistribution[B]) participant(index int, priceToNative *big.Int, gasPrice *big.Int) *greedyParticipant {
	out := d.outs[index]

	var output, gas *big.Int
	var parts uint8
	if out.Exclusive() {
		output, gas, parts = ceilOutput(out, d.partition)
	} else {
		output, gas, parts = floorOutput(out, 1, d.partition)
	}
	if parts == 0 {
		return nil
	}
	gasFactor := new(big.Int).Mul(gas, priceToNative)
	gasFactor = gasFactor.Mul(gasFactor, gasPrice).Div(gasFactor, GasFactor)
	outputExcludeGas := new(big.Int).Sub(output, gasFactor)

	p := &greedyParticipant{
		participant: participant{
			index:            index,
			output:           output,
			gas:              gas,
			outputExcludeGas: outputExcludeGas,
			parts:            parts,
			exclusive:        out.Exclusive(),
		},
		floorParts:      parts,
		delta:           output,
		deltaExcludeGas: outputExcludeGas,
	}
	return p
}

func ceilOutput[B any](out ComputationOutputs[B], highParts uint8) (*big.Int, *big.Int, uint8) {
	for parts := highParts; parts > 0; parts-- {
		output, gas, err := out.Output(parts - 1)
		if err == nil && output.Cmp(constants.BigZero) > 0 {
			return output, gas, parts
		}
	}
	return constants.BigZero, constants.BigZero, 0
}

func floorOutput[B any](out ComputationOutputs[B], lowParts, highParts uint8) (*big.Int, *big.Int, uint8) {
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
	output, _, err = out.Output(pivot - 1)
	if err == nil && output.Cmp(constants.BigZero) > 0 {
		return floorOutput(out, lowParts, pivot)
	}
	return floorOutput(out, pivot, highParts)
}
