package swap

import (
	"math/big"

	"backend.v3/constants"
	"backend.v3/protocol"
	"backend.v3/protocol/name"
	"backend.v3/route"
	"backend.v3/trade"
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
		builders := []*route.Builder{route.NewBuilder(b.Request.Disabled, protocolPredicate(b.Request.Flags))}
		if b.Request.Flags.IsSet(trade.EnableGmxV2) {
			builders = append(builders, route.NewBuilderWith(nil, func(p protocol.Protocol) bool {
				return b.Request.GmxProtocols.Has(name.ProtocolName(p.Name()))
			}, route.SimpleSubRoutePartition, true))
		}
		b.pf = newPathFinder(
			ctx,
			b.Request.In,
			b.Request.Out,
			b.Request.Connectors,
			b.Request.DeepLevel,
			b.Request.GasPrice,
			builders...,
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
		if err != nil || output.Cmp(constants.BigZero) == 0 {
			continue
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
	return estimatedGas(b.pf)
}

func (b *QuoteBuilder) ProtocolOutputs() map[string]*big.Int {
	return b.po
}

func (b *QuoteBuilder) Path() trade.Path {
	return b.pf.description()
}
