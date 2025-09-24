package route

import (
	"crypto/sha1"
	"encoding/hex"
	"math/big"
	goslices "slices"

	"backend.v3/constants"
	"backend.v3/distribution"
	"backend.v3/pkg/slices"
	"backend.v3/protocol"
	"backend.v3/protocol/wrapper"
	"backend.v3/token"
	"backend.v3/token/tax"
	"backend.v3/trade"
)

type subRoute struct {
	from      token.Token
	to        token.Token
	partition uint8
	protocols []protocol.Protocol
	parent    *Route
	dists     []distribution.Distribution
	values    []map[string]any
	maximums  []distribution.ComputationOutputs[protocol.Protocol]

	h string
}

func (sr *subRoute) hash() string {
	if sr.h == "" {
		h := sha1.New()
		h.Write(sr.from.Address().Bytes())
		for _, p := range sr.protocols {
			h.Write([]byte(p.Id()))
		}
		h.Write(sr.to.Address().Bytes())
		sr.h = hex.EncodeToString(h.Sum(nil))
	}
	return sr.h
}

func (sr *subRoute) output(idx uint8) *big.Int {
	return sr.dists[idx].Output()
}

func (sr *subRoute) outputs(idx uint8) []*big.Int {
	return sr.dists[idx].Outputs()
}

func (sr *subRoute) distribution(idx uint8) []uint8 {
	return sr.dists[idx].Distribution()
}

func (sr *subRoute) estimatedGas(idx uint8) *big.Int {
	return sr.dists[idx].EstimatedGas()
}

func (sr *subRoute) vals(idx uint8) map[string]any {
	values := sr.values[idx]
	if values == nil {
		values = make(map[string]any)
		sr.values[idx] = values
	}
	return values
}

func (sr *subRoute) compute(idx uint8, amount *big.Int, blockNumber uint64, prev *subRoute, next *subRoute) *subRoute {
	dist := sr.dists[idx]
	if dist == nil {
		args := protocol.ComputeArguments{
			Values: func() map[string]any { return sr.vals(idx) },
			PrevValues: func() map[string]any {
				if prev == nil {
					return nil
				}
				return prev.vals(idx)
			},
		}
		if prev != nil {
			args.Prev = prev.protocols
			args.PrevDistribution = prev.distribution(idx)
			args.PrevOutputs = prev.outputs(idx)
		}
		if next != nil {
			args.Next = next.protocols
		}

		outputs := make([]distribution.ComputationOutputs[protocol.Protocol], len(sr.protocols))
		for i, p := range sr.protocols {
			compute := args.EnsureCompute(p, p.Compute(sr.from, sr.to, blockNumber, args))
			if compute == nil {
				outputs[i] = distribution.NewEmptyComputationOutputs(p)
			} else {
				if t, ok := sr.from.(tax.TaxToken); ok {
					outputs[i] = distribution.NewLazyComputationOutputs(p, amount, sr.partition, func(i uint8, input *big.Int) (*big.Int, *big.Int, error) {
						return compute(i, t.Input(input, tax.TaxTokenArgs{
							Prev:             args.Prev,
							PrevOutputs:      args.PrevOutputs,
							PrevDistribution: args.PrevDistribution,
							Current:          p,
							Next:             args.Next,
						}))
					})
				} else if t, ok := sr.to.(tax.TaxToken); ok {
					outputs[i] = distribution.NewLazyComputationOutputs(p, amount, sr.partition, func(i uint8, input *big.Int) (*big.Int, *big.Int, error) {
						output, gas, err := compute(i, input)
						if err == nil {
							output = t.Output(output, tax.TaxTokenArgs{
								Prev:             args.Prev,
								PrevOutputs:      args.PrevOutputs,
								PrevDistribution: args.PrevDistribution,
								Current:          p,
								Next:             args.Next,
							})
						}
						return output, gas, err
					})
				} else if sr.to.Equals(token.UsdPlusZkSync) {
					outputs[i] = distribution.NewLazyComputationOutputs(p, amount, sr.partition, sr.computeEndureImpact(compute, 1))
				} else {
					outputs[i] = distribution.NewLazyComputationOutputs(p, amount, sr.partition, compute)
				}
			}
		}
		dist = distribution.NewGreedyDistribution(outputs, sr.partition)
		sr.dists[idx] = dist.Compute(sr.parent.pricesToNative[sr.to.Address()], sr.parent.gasPrice)
		if idx == sr.parent.partition-1 {
			sr.maximums = outputs // this case will always meet
		}
	}
	return sr
}

func (sr *subRoute) conflicts(other *subRoute) bool {
	if sr.from.Equals(other.from) && sr.to.Equals(other.to) {
		return !slices.Every(sr.protocols, func(_ int, e protocol.Protocol) bool {
			f := e.Factory().Flags()
			return f.Wrapping || f.Rfq
		}) || !slices.Every(other.protocols, func(_ int, e protocol.Protocol) bool {
			f := e.Factory().Flags()
			return f.Wrapping || f.Rfq
		})
	}
	if sr.from.Equals(other.to) && sr.to.Equals(other.from) {
		return !slices.Every(sr.protocols, func(_ int, e protocol.Protocol) bool {
			f := e.Factory().Flags()
			return f.Wrapping || f.Rfq
		}) || !slices.Every(other.protocols, func(_ int, e protocol.Protocol) bool {
			f := e.Factory().Flags()
			return f.Wrapping || f.Rfq
		})
	}
	return false
}

func (sr *subRoute) withinProtocols(predicate protocol.Predicate, idx uint8) bool {
	return slices.Every(sr.distribution(idx), func(i int, e uint8) bool {
		return e == 0 || predicate(sr.protocols[i])
	})
}

func (sr *subRoute) buildCalls(b *trade.CallsBuilder, idx uint8, prev *subRoute, next *subRoute) {
	var prevDistributed, nextDistribution trade.Distributed[protocol.Protocol]
	if prev != nil {
		prevDistributed = prev.distributed(idx)
		b.RouteAmount = prev.output(idx)
	}
	if next != nil {
		nextDistribution = next.distributed(idx)
	}
	outputs := sr.outputs(idx)
	distributed := sr.distributed(idx)

	distributed.Range(func(index int, part uint8, value protocol.Protocol, cd trade.CallDistribution) {
		args := protocol.SwapArguments{
			ProtocolId: value.Id(),
			Siblings: goslices.DeleteFunc(distributed.Values(), func(p protocol.Protocol) bool {
				return p == value
			}),
			Output: outputs[index],
			Values: func() map[string]any { return sr.vals(idx) },
			PrevValues: func() map[string]any {
				if prev == nil {
					return make(map[string]any)
				}
				return prev.vals(idx)
			},
		}
		if prevDistributed != nil {
			args.Prev = prevDistributed.Values()
		}
		if nextDistribution != nil {
			args.Next = nextDistribution.Values()
		}

		b = sr.preBuild(b, value, cd, args.Prev, args.Next)
		value.BuildCalls(sr.from, sr.to, b, args)
	})
}

func (sr *subRoute) preBuild(
	b *trade.CallsBuilder,
	p protocol.Protocol,
	cd trade.CallDistribution,
	prev []protocol.Protocol,
	next []protocol.Protocol,
) *trade.CallsBuilder {
	if !b.Flags.IsSet(trade.DisableEffectiveInput) {
		b.FirstInRoute = len(prev) == 0 || (b.Direct && slices.Every(prev, func(_ int, e protocol.Protocol) bool {
			return e.Flags().Slipless
		})) // the mutation order is important, must set before `Direct`
	}
	b.Direct = len(prev) == 0 || b.Flags.IsSet(trade.ForceNextDirect)
	b.SetDistribution(cd)
	b.Flags = b.Flags.UnSet(trade.ForceNextDirect) // must unset the flag after b.SetDistribution() because it's used in the method

	singleRoute, _ := b.SingleAndDirectRoute()
	if singleRoute && !b.Flags.IsSet(trade.DisableGasOptimization) {
		if !cd.All() {
			b.Flags = b.Flags.Set(trade.DisableUniswapV2Caller, trade.DisableUniswapV3Caller)
		} else if _, ok := p.(*wrapper.NativeWrapper); ok {
			if (len(prev) > 0 && len(next) > 0) || (len(prev) == 0 && len(next) == 0) {
				b.Flags = b.Flags.Set(trade.DisableUniswapV2Caller, trade.DisableUniswapV3Caller)
			}
		} else {
			if c, ok := p.(trade.UniswapV2Caller); !ok || c.DisableUniswapV2Call() {
				b.Flags = b.Flags.Set(trade.DisableUniswapV2Caller)
			} else {
				c.AppendUniswapV2Pool(b, sr.from, sr.to, next)
			}
			if c, ok := p.(trade.UniswapV3Caller); !ok || c.DisableUniswapV3Call() {
				b.Flags = b.Flags.Set(trade.DisableUniswapV3Caller)
			} else {
				c.AppendUniswapV3Pool(b, sr.from, sr.to, prev, next)
			}
		}
	} else {
		b.Flags = b.Flags.Set(trade.DisableUniswapV2Caller, trade.DisableUniswapV3Caller)
	}

	return b
}

func (sr *subRoute) distributed(idx uint8) trade.Distributed[protocol.Protocol] {
	d := make(trade.Distributed[protocol.Protocol], 0, 1)
	partition := sr.partition
	for i, part := range sr.distribution(idx) {
		if part > 0 {
			d = append(d, trade.DistributedValue[protocol.Protocol]{Index: i, Partition: partition, Part: part, Value: sr.protocols[i]})
			partition -= part
		}
	}
	// make sure protocols which require exact input reside at front positions
	goslices.SortStableFunc(d, func(a, b trade.DistributedValue[protocol.Protocol]) int {
		first := a.Value.Flags().RequireExactInput
		second := b.Value.Flags().RequireExactInput
		if first && !second {
			return -1
		}
		if !first && second {
			return 1
		}
		return 0
	})
	return d
}

func (sr *subRoute) description(idx uint8) trade.SubRoute {
	dexes := make([]trade.Dex, 0, 1)
	for i, parts := range sr.distribution(idx) {
		if parts > 0 {
			p := sr.protocols[i]
			var fee float64
			if fp, ok := p.(protocol.FeeProtocol); ok {
				fee = fp.ProtocolFee(sr.from, sr.to)
			}
			_, native := p.(*wrapper.NativeWrapper)
			dexes = append(dexes, trade.Dex{
				Name:       p.Name(),
				Id:         p.Id(),
				Parts:      parts,
				Percentage: float32(parts) * 100 / float32(sr.partition),
				Fee:        fee,
				Native:     native && parts == sr.partition,
			})
		}
	}
	return trade.SubRoute{
		From:  sr.from.Hex(),
		To:    sr.to.Hex(),
		Parts: sr.partition,
		Dexes: dexes,
	}
}

func (sr *subRoute) computeEndureImpact(compute distribution.Compute, impact float64) distribution.Compute {
	return func(i uint8, input *big.Int) (*big.Int, *big.Int, error) {
		output, gas, err := compute(i, input)

		pi, po := new(big.Int), new(big.Int)
		if p, ok := sr.parent.pricesToNative[sr.from.Address()]; ok {
			pi.Set(p)
		}
		if p, ok := sr.parent.pricesToNative[sr.to.Address()]; ok {
			po.Set(p)
		}
		if pi.Sign() != 0 && po.Sign() != 0 {
			r := new(big.Rat).Quo(
				new(big.Rat).SetFrac(new(big.Int).Mul(output, constants.BigPows[18]), po),
				new(big.Rat).SetFrac(new(big.Int).Mul(input, constants.BigPows[18]), pi),
			)
			f, _ := r.Float64()
			if f >= impact {
				return constants.BigZero, constants.BigZero, nil
			}
		}

		return output, gas, err
	}
}
