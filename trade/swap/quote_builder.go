package swap

import (
	"math/big"
	"math/rand"

	"backend.v3/constants"
	"backend.v3/protocol"
	"backend.v3/trade"
	"backend.v3/trade/gasstation"
)

type QuoteBuilder struct {
	Request trade.QuoteRequest

	pf    *pathFinder
	po    map[string]*big.Int
	built bool
}

func (b *QuoteBuilder) Build(ctx protocol.Context) *QuoteBuilder {
	if b.built {
		return b
	}

	amount, _, _ := b.Request.AmountAndFees()
	if b.pf == nil {
		b.pf = newPathFinder(
			ctx,
			b.Request.In,
			b.Request.Out,
			b.Request.Connectors,
			b.Request.DeepLevel,
			b.Request.GasPrice,
			b.Request.Disabled,
			protocolPredicate(&b.Request),
		)
	}
	b.pf = b.pf.ensure()
	b.pf = b.pf.compute(amount, ctx.LatestBlockNumber())

	if b.po == nil {
		b.po = make(map[string]*big.Int)
	}
	pos := b.pf.protocolOutputs()
	for _, po := range pos {
		name := po.Backend().Name()
		output, _, err := po.Output(po.Partition() - 1)
		if err != nil {
			output = constants.BigZero
		}
		if max, ok := b.po[name]; !ok || max.Cmp(output) < 0 {
			b.po[name] = output
		}
	}

	b.built = true
	return b
}

func (b *QuoteBuilder) Output() *big.Int {
	output := b.pf.output()
	if output == nil {
		output = constants.BigZero
	}
	return output
}

func (b *QuoteBuilder) EstimatedGas() *big.Int {
	gas := b.pf.estimatedGas()
	if gas == nil {
		gas = constants.BigZero
	}
	if base, ok := gasstation.Base(b.Request.ChainId); ok {
		gas = base.Add(base, gas)
	}
	return randomizeGas(gas)
}

func randomizeGas(gas *big.Int) *big.Int {
	return new(big.Int).Add(gas, big.NewInt(rand.Int63n(2000)+9000)) // gas + rand[9000, 11000)
}

func (b *QuoteBuilder) ProtocolOutputs() map[string]*big.Int {
	return b.po
}

func (b *QuoteBuilder) Path() trade.Path {
	return b.pf.description()
}
