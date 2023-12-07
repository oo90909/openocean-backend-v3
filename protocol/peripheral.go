package protocol

import (
	"math/big"

	"backend.v3/pkg/slices"
)

type ComputeArguments struct {
	Prev             []Protocol
	PrevOutputs      []*big.Int
	PrevDistribution []uint8
	Next             []Protocol
	Values           func() map[string]any
	PrevValues       func() map[string]any
}

type StaticPart struct {
	Part      uint8
	Partition uint8
}

type SwapArguments struct {
	Prev             []Protocol
	PrevOutput       *big.Int
	Next             []Protocol
	NextDistribution []uint8
	Siblings         []Protocol
	Part             StaticPart
	Output           *big.Int // expected output
	Values           func() map[string]any
	PrevValues       func() map[string]any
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

func (args *SwapArguments) RequireExactInput() bool {
	for i, part := range args.NextDistribution {
		if part > 0 && args.Next[i].Flags().RequireExactInput {
			return true
		}
	}
	return false
}
