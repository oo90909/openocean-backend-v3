package distribution

import (
	"math/big"

	"backend.v3/abis"
	"backend.v3/constants"
	"github.com/holiman/uint256"
	"golang.org/x/exp/slices"
)

var (
	GasFactor = constants.BigPows[18]
	MinValue  = new(big.Int).Neg(new(big.Int).Exp(big.NewInt(10), big.NewInt(72), nil)) // -10^72
)

func Interpolation(value *big.Int, partition uint8) []*big.Int {
	v := uint256.MustFromBig(value)
	r := new(abis.Uint256)
	numerator := new(abis.Uint256)
	denominator := uint256.NewInt(uint64(partition))
	results := make([]*big.Int, partition)
	for i := range int(partition) {
		results[i] = r.Mul(v, numerator.AddUint64(numerator, 1)).Div(r, denominator).ToBig()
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

type simpleDistribution[B any] struct {
	outs       []ComputationOutputs[B]
	gasFactors []*big.Int
	partition  uint8

	output       *big.Int
	outputs      []*big.Int
	estimatedGas *big.Int
	distribution []uint8
}

func NewSimpleDistribution[B any](outputs []ComputationOutputs[B], partition uint8) Distribution {
	return &simpleDistribution[B]{outs: outputs, gasFactors: make([]*big.Int, len(outputs)), partition: partition}
}

func (d *simpleDistribution[B]) Output() *big.Int {
	return d.output
}

func (d *simpleDistribution[B]) Outputs() []*big.Int {
	return d.outputs
}

func (d *simpleDistribution[B]) EstimatedGas() *big.Int {
	return d.estimatedGas
}

func (d *simpleDistribution[B]) Distribution() []uint8 {
	return d.distribution
}

func (d *simpleDistribution[B]) Compute(priceToNative *big.Int, gasPrice *big.Int) Distribution {
	if priceToNative == nil {
		priceToNative = constants.BigZero
	}
	if gasPrice == nil {
		gasPrice = constants.BigZero
	}

	particpants := make([]*participant, len(d.outs))
	for i := range d.outs {
		particpants[i] = d.participant(i, d.partition, priceToNative, gasPrice)
	}
	slices.SortStableFunc(particpants, func(a, b *participant) int {
		first := a.outputExcludeGas
		second := b.outputExcludeGas
		if first.Sign() < 0 && second.Sign() < 0 {
			first = a.output
			second = b.output
		}
		// descending order
		return second.Cmp(first)
	})

	// start chanlleging
	candidates := make([]*participant, len(particpants))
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

func (d *simpleDistribution[B]) gasFactor(index int, gas, priceToNative, gasPrice *big.Int) (gasFactor *big.Int) {
	if gasFactor = d.gasFactors[index]; gasFactor == nil {
		gasFactor = new(big.Int).Mul(gas, priceToNative)
		gasFactor = gasFactor.Mul(gasFactor, gasPrice).Div(gasFactor, GasFactor)
		d.gasFactors[index] = gasFactor
	}
	return
}

type participant struct {
	index            int
	output           *big.Int
	gas              *big.Int
	outputExcludeGas *big.Int
	parts            uint8
	exclusive        bool
}

func (d *simpleDistribution[B]) participant(index int, parts uint8, priceToNative *big.Int, gasPrice *big.Int) *participant {
	out := d.outs[index]
	output, gas, err := out.Output(parts - 1)
	if err != nil {
		output, gas = constants.BigZero, constants.BigZero
	}
	outputExcludeGas := new(big.Int)
	if output.Sign() <= 0 {
		outputExcludeGas = outputExcludeGas.Set(MinValue)
	} else {
		outputExcludeGas = outputExcludeGas.Sub(output, d.gasFactor(index, gas, priceToNative, gasPrice))
	}
	return &participant{
		index:            index,
		output:           output,
		gas:              gas,
		outputExcludeGas: outputExcludeGas,
		parts:            parts,
		exclusive:        out.Exclusive(),
	}
}

func (d *simpleDistribution[B]) nextChallenger(particpants []*participant, index int) (*participant, int) {
	for i := index + 1; i < len(particpants); i++ {
		particpant := particpants[i]
		if !particpant.exclusive {
			return particpant, i
		}
	}
	return nil, -1
}
