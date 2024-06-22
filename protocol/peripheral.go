package protocol

import (
	"math/big"

	"backend.v3/pkg/slices"
)

const (
	InvalidateExactOutput = "InvalidateExactOutput"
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
	return false
	// return slices.Every(args.PrevDistribution, func(i int, e uint8) bool {
	// 	return e == 0 || args.Prev[i].Flags().SupportExactOutput
	// })
}

type SwapArguments struct {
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
