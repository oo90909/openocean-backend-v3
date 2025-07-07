package swap

import (
	"math/big"

	"backend.v3/config"
	"backend.v3/protocol"
	"backend.v3/route"
	"backend.v3/trade"
	"github.com/ethereum/go-ethereum/common/hexutil"
)

type CompositeSwapBuilder struct {
	Request trade.CompositeSwapRequest

	pf       *compositePathFinder
	builders []*SwapBuilder
}

func (b *CompositeSwapBuilder) Build(ctx protocol.Context) *CompositeSwapBuilder {
	requests := b.Request.Requests()
	amounts := make([]*big.Int, len(requests))
	if b.pf == nil {
		finders := make([]*pathFinder, len(requests))
		for i := range requests {
			req := &requests[i]

			amounts[i], _, _ = req.AmountAndFees()
			finders[i] = newPathFinder(
				ctx,
				req.In,
				req.Out,
				req.Connectors,
				req.DeepLevel,
				route.SimpleRoutePartition,
				req.GasPrice,
				route.NewBuilderExclusive(req.Disabled, protocolPredicate(req.Flags), route.SimpleSubRoutePartition, false),
			)
		}
		b.pf = &compositePathFinder{
			ctx:     ctx,
			finders: finders,
		}
	}
	b.pf = b.pf.ensure()

	if !config.Syncer() {
		b.pf = b.pf.compute(amounts, ctx.LatestBlockNumber())
	}
	return b
}

func (b *CompositeSwapBuilder) Settle() *CompositeSwapBuilder {
	requests := b.Request.Requests()
	b.builders = make([]*SwapBuilder, len(requests))
	for i := range requests {
		builder := &SwapBuilder{
			Request: requests[i],
			pf:      b.pf.finders[i],
		}
		builder.Settle()
		b.builders[i] = builder
	}
	return b
}

func (b *CompositeSwapBuilder) In(prices []float64) []trade.Token {
	in := make([]trade.Token, len(b.Request.In))
	for i := range b.Request.In {
		in[i].Address = b.Request.In[i].Address().Hex()
		in[i].Decimals = b.Request.In[i].Decimals()
		in[i].Symbol = b.Request.In[i].Symbol()
		in[i].Name = b.Request.In[i].Name()
		in[i].Price = prices[i]
	}
	return in
}

func (b *CompositeSwapBuilder) Swap() []trade.SingleSwap {
	swap := make([]trade.SingleSwap, len(b.builders))
	for i, builder := range b.builders {
		swap[i].Input = b.Request.Amount[i].String()
		swap[i].Output = builder.Output.String()
		swap[i].MinOutput = builder.MinOutput().String()
		swap[i].Value = builder.Value().String()
		swap[i].Data = hexutil.Encode(builder.Data())
	}
	return swap
}
