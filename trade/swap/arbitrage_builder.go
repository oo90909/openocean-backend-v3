package swap

import (
	"math/big"

	"backend.v3/abis"
	"backend.v3/abis/generated/openocean"
	"backend.v3/config"
	"backend.v3/constants"
	"backend.v3/protocol"
	"backend.v3/route"
	"backend.v3/trade"
	"backend.v3/trade/gasstation"
)

type ArbitrageBuilder struct {
	Request trade.ArbitrageRequest

	pivotPf  *pathFinder
	targetPf *pathFinder
	data     []byte

	Output *big.Int
}

func (b *ArbitrageBuilder) Build(ctx protocol.Context) *ArbitrageBuilder {
	r := b.Request
	if b.pivotPf == nil {
		predicate := protocolPredicate(r.PivotFlags())
		partition := route.SubRoutePartition(r.ChainId)
		builder := route.NewBuilder(r.Disabled, predicate, partition)
		b.pivotPf = newPathFinder(
			ctx,
			r.Target,
			r.Pivot,
			route.DefaultConnectors(b.Request.ChainId), // TODO
			r.DeepLevel,
			route.RoutePartition(r.ChainId),
			r.GasPrice,
			builder,
		)
	}
	b.pivotPf.ensure()
	if !config.Syncer() {
		b.pivotPf = b.pivotPf.compute(r.Amount, ctx.LatestBlockNumber())
	}

	if b.targetPf == nil {
		predicate := protocolPredicate(r.TargetFlags())
		partition := route.SubRoutePartition(r.ChainId)
		builder := route.NewBuilder(r.Disabled, predicate, partition)
		b.targetPf = newPathFinder(
			ctx,
			r.Pivot,
			r.Target,
			route.DefaultConnectors(b.Request.ChainId), // TODO
			r.DeepLevel,
			route.RoutePartition(r.ChainId),
			r.GasPrice,
			builder,
		)
	}
	if amount := b.pivotPf.output(); amount.Sign() > 0 {
		b.targetPf.ensure()
		if !config.Syncer() {
			b.targetPf = b.targetPf.compute(amount, ctx.LatestBlockNumber())
		}
	}

	return b
}

func (b *ArbitrageBuilder) Settle() {
	var calls []openocean.IOpenOceanCallerCallDescription
	if b.Output = b.targetPf.output(); b.Request.Account != constants.ZeroAddress && b.Output.Sign() > 0 {
		swap := b.Request.PivotSwap()
		cb := &trade.CallsBuilder{
			Request:     swap,
			Amount:      swap.Amount,
			Flags:       swap.Flags,
			SrcReceiver: swap.Caller,
		}
		cb = b.pivotPf.buildCalls(cb)
		srcReceiver := cb.SrcReceiver
		calls = append(calls, cb.Calls()...)

		swap = b.Request.TargetSwap(b.pivotPf.output())
		cb = &trade.CallsBuilder{
			Request:     swap,
			Amount:      swap.Amount,
			Flags:       swap.Flags,
			SrcReceiver: swap.Caller,
		}
		cb = b.targetPf.buildCalls(cb)
		cb.Settle(trade.Settlement{})

		calls = append(calls, cb.Calls()...)

		flags := new(big.Int)
		flags.SetInt64(1) // TODO only use inner assets for now
		// if !b.Request.Target.Native() {
		// 	flags.SetInt64(2) // TODO more flags?
		// }
		desc := openocean.ArbitrageExchangeArbitrageDescription{
			SrcToken:    b.Request.Target.Address(),
			SrcReceiver: srcReceiver,
			Amount:      b.Request.Amount,
			Flags:       flags,
		}
		b.data, _ = abis.ArbitrageAbi.Pack("execute", b.Request.Caller, desc, calls)
	}
}

func (b *ArbitrageBuilder) Routes() []trade.Route {
	return append(b.pivotPf.description(), b.targetPf.description()...)
}

func (b *ArbitrageBuilder) Value() *big.Int {
	value := new(big.Int)
	if b.Request.Target.Native() {
		value.Set(b.Request.Amount)
	}
	return value
}

func (b *ArbitrageBuilder) EstimatedGas() *big.Int {
	gas := new(big.Int)
	if g := b.pivotPf.estimatedGas(); g != nil {
		gas = gas.Add(gas, g)
	}
	if g := b.targetPf.estimatedGas(); g != nil {
		gas = gas.Add(gas, g)
	}
	if base, ok := gasstation.Base(b.Request.ChainId); ok {
		gas = base.Add(base, gas)
	}
	return randomizeGas(gas)
}

func (b *ArbitrageBuilder) Data() []byte {
	return b.data
}
