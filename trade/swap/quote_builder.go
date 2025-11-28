package swap

import (
	"math/big"

	"backend.v3/config"
	"backend.v3/protocol"
	"backend.v3/route"
	"backend.v3/trade"
)

type QuoteBuilder struct {
	Request trade.QuoteRequest

	pf *pathFinder
	po map[string]*big.Int

	Output *big.Int
}

func (b *QuoteBuilder) Build(ctx protocol.Context) *QuoteBuilder {
	amount, _, _ := b.Request.AmountAndFees()
	if b.pf == nil {
		predicate := protocolPredicate(b.Request.Flags)
		partition := route.SubRoutePartition(b.Request.ChainId)
		builders := []route.Builder{}
		if b.Request.Flags.IsSet(trade.EnableDegen) {
			builders = append(builders, route.NewDegenBuilder(b.Request.Disabled, predicate, partition, b.Request.DegenPool))
		} else {
			builders = append(builders, route.NewBuilder(b.Request.Disabled, predicate, partition))
		}
		if b.Request.Flags.IsSet(trade.EnableGmxV2) {
			builders = append(builders, route.NewGmxV2Builder(b.Request.Disabled, predicate, partition, protocol.GmxProtocols(b.Request.ChainId)))
		}
		b.pf = newPathFinder(
			ctx,
			b.Request.In,
			b.Request.Out,
			b.Request.Connectors,
			b.Request.DeepLevel,
			route.RoutePartition(b.Request.ChainId),
			b.Request.GasPrice,
			builders...,
		)
	}
	b.pf = b.pf.ensure()

	if !config.Syncer() {
		b.pf = b.pf.compute(amount, ctx.LatestBlockNumber())

		b.Output = b.pf.output()
		// if b.Request.Fee > 0 && b.pf.tradingFeeChargeable() {
		// 	fee := new(big.Int).Mul(b.Output, big.NewInt(int64(b.Request.Fee))) // reuse the referrer fee variable
		// 	b.Output = new(big.Int).Sub(b.Output, fee.Div(fee, big.NewInt(10000)))
		// }

		if b.po == nil {
			b.po = make(map[string]*big.Int)
		}
		pos := b.pf.protocolOutputs()
		for _, po := range pos {
			name := po.Backend().Name()
			output, _, err := po.Output(po.Partition() - 1)
			if err != nil || output.Sign() == 0 {
				continue
			}
			if max, ok := b.po[name]; !ok || max.Cmp(output) < 0 {
				b.po[name] = output
			}
		}
	}
	return b
}

func (b *QuoteBuilder) EstimatedGas() *big.Int {
	return estimatedGas(b.pf)
}

func (b *QuoteBuilder) ProtocolOutputs() map[string]*big.Int {
	return b.po
}

func (b *QuoteBuilder) Path() trade.Path {
	return trade.Path{
		From:   b.pf.from.Hex(),
		To:     b.pf.to.Hex(),
		Parts:  b.pf.partition,
		Routes: b.pf.description(),
	}
}
