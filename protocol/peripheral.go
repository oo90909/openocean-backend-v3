package protocol

import "math/big"

type ComputeArguments struct {
	Prev             []Protocol
	PrevOutputs      []*big.Int
	PrevDistribution []uint8
	Next             []Protocol
	Values           func() map[string]any
	PrevValues       func() map[string]any
}

type SwapArguments struct{}
