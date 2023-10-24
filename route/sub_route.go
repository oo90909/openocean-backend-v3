package route

import (
	"crypto/sha1"
	"encoding/hex"
	"math/big"

	"backend.v3/distribution"
	"backend.v3/protocol"
	"backend.v3/token"
)

type SubRoute struct {
	from      token.Token
	to        token.Token
	partition uint8
	protocols []protocol.Protocol
	parent    *Route
	dists     []distribution.Distribution

	h string
}

func (sr *SubRoute) hash() string {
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

func (sr *SubRoute) output(idx uint8) *big.Int {
	return sr.dists[idx].Output()
}

func (sr *SubRoute) outputs(idx uint8) []*big.Int {
	return sr.dists[idx].Outputs()
}

func (sr *SubRoute) distribution(idx uint8) []uint8 {
	return sr.dists[idx].Distribution()
}

func (sr *SubRoute) estimateGas(idx uint8) *big.Int {
	return sr.dists[idx].EstimateGas()
}

func (sr *SubRoute) compute(idx uint8, amount *big.Int, blockNumber uint64) *SubRoute {
	dist := sr.dists[idx]
	if dist == nil {
		inputs := distribution.Interpolation(amount, sr.partition)
		outputs := make([]distribution.ComputationOutputs[protocol.Protocol], len(sr.protocols))
		for i, p := range sr.protocols {
			outputs[i] = p.ComputeOutputs(sr.from, sr.to, inputs, blockNumber)
		}
		dist = distribution.NewComputationOutputsDistribution(outputs, sr.partition).Compute()
		sr.dists[idx] = dist
	}
	return sr
}
