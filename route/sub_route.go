package route

import (
	"crypto/sha1"
	"encoding/hex"
	"math/big"

	"backend.v3/distribution"
	"backend.v3/pkg/slices"
	"backend.v3/protocol"
	"backend.v3/token"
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
			compute := p.Compute(sr.from, sr.to, blockNumber, args)
			if compute == nil {
				outputs[i] = distribution.NewEmptyComputationOutputs(p)
			} else {
				outputs[i] = distribution.NewLazyComputationOutputs(p, amount, sr.partition, compute)
			}
		}
		dist = distribution.NewComputationOutputsDistribution(outputs, sr.partition)
		sr.dists[idx] = dist.Compute(sr.parent.pricesToNative[sr.to.Address()], sr.parent.gasPrice)
		if idx == sr.parent.partition-1 {
			sr.maximums = outputs // this case should always meet
		}
	}
	return sr
}

func (sr *subRoute) conflicts(other *subRoute) bool {
	if sr.from.Equals(other.from) && sr.to.Equals(other.to) {
		return !slices.Every(sr.protocols, func(e protocol.Protocol) bool {
			return e.Factory().Flags().Wrapping
		}) || !slices.Every(other.protocols, func(e protocol.Protocol) bool {
			return e.Factory().Flags().Wrapping
		})
	}
	if sr.from.Equals(other.to) && sr.to.Equals(other.from) {
		return !slices.Every(sr.protocols, func(e protocol.Protocol) bool {
			f := e.Factory().Flags()
			return f.Wrapping || f.Rfq
		}) || !slices.Every(other.protocols, func(e protocol.Protocol) bool {
			f := e.Factory().Flags()
			return f.Wrapping || f.Rfq
		})
	}
	return false
}
