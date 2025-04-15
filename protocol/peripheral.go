package protocol

import (
	"math/big"

	"backend.v3/constants/chain"
	"backend.v3/distribution"
	"backend.v3/pkg/set"
	"backend.v3/pkg/slices"
	"backend.v3/protocol/name"
)

const (
	InvalidateExactOutput = "InvalidateExactOutput"
	ExclusiveGmxV2        = "ExclusiveGmxV2"
)

type ComputeArguments struct {
	Prev             []Protocol
	PrevOutputs      []*big.Int
	PrevDistribution []uint8
	Next             []Protocol
	Values           func() map[string]any
	PrevValues       func() map[string]any
}

func (args *ComputeArguments) PrevSupportExactOutput() bool {
	if len(args.Prev) == 0 {
		return true
	}
	if _, ok := args.PrevValues()[InvalidateExactOutput]; ok {
		return false
	}
	return slices.Every(args.PrevDistribution, func(i int, e uint8) bool {
		return e == 0 || args.Prev[i].Flags().Slipless
	})
}

func (args *ComputeArguments) PrevExclusiveGmxV2() bool {
	if (len(args.Prev)) > 0 {
		return slices.Every(args.PrevDistribution, func(i int, e uint8) bool {
			if e == 0 {
				return true
			}
			p := args.Prev[i]
			return p.ChainId() == chain.Arbitrum && p.Name() == string(name.GmxV2Arb) // TODO checkout gmxV2/avax
		})
	}
	return false
}

func (args *ComputeArguments) EnsureCompute(p Protocol, c distribution.Compute) distribution.Compute {
	if len(args.Prev) > 0 {
		if _, ok := args.PrevValues()[ExclusiveGmxV2]; !ok {
			args.PrevValues()[ExclusiveGmxV2] = args.PrevExclusiveGmxV2()
		}
		exclusive := args.PrevValues()[ExclusiveGmxV2].(bool)
		if exclusive && !GmxProtocols(p.ChainId()).Has(name.ProtocolName(p.Name())) {
			return nil
		}
	}
	return c
}

type SwapArguments struct {
	ProtocolId string
	Prev       []Protocol
	Next       []Protocol
	Siblings   []Protocol
	Output     *big.Int // expected output
	Values     func() map[string]any
	PrevValues func() map[string]any
}

func (args *SwapArguments) EverySiblings(predicate Predicate) bool {
	return slices.Every(args.Siblings, func(_ int, e Protocol) bool {
		return predicate(e)
	})
}

func (args *SwapArguments) SingleNextReceivable() bool {
	return len(args.Next) == 1 && args.Next[0].Flags().Recievable
}

func (args *SwapArguments) PrevSendable() bool {
	return len(args.Prev) > 0 && slices.Every(args.Prev, func(_ int, e Protocol) bool { return e.Flags().Sendable })
}

func (args *SwapArguments) NextRequireExactInput() bool {
	return slices.Some(args.Next, func(_ int, e Protocol) bool { return e.Flags().RequireExactInput })
}

func GmxProtocols(chainId chain.ChainId) set.Set[name.ProtocolName] {
	s := set.NewMapSet[name.ProtocolName]()
	if chainId == chain.Arbitrum {
		s.Add(name.GmxV2Arb) // TODO handling gmxV2/avax
	}
	return s
}
