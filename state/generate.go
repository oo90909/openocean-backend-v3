package state

import (
	"context"

	"backend.v3/pkg/multicall"
)

type StateAware[S any] interface {
	Stale() bool

	NormalizeState(raw any) *S

	SetState(state *S, blockNumber uint64)
}

type MulticallStateAware[S any] interface {
	StateAware[S]

	Calls() []*multicall.ContractCall
}

type MulticallStateGenerator struct {
	awares []MulticallStateAware[any]
	m      *multicall.Multicall
}

func NewMulticallStateGenerator(m *multicall.Multicall, awares ...MulticallStateAware[any]) *MulticallStateGenerator {
	return &MulticallStateGenerator{awares, m}
}

func (gen *MulticallStateGenerator) Generate(ctx context.Context) error {
	callCounts := make([]int, len(gen.awares))
	calls := make([]*multicall.ContractCall, 0)
	for _, aware := range gen.awares {
		awareCalls := aware.Calls()
		if awareCalls == nil {
			callCounts = append(callCounts, 0)
		} else {
			callCounts = append(callCounts, len(awareCalls))
			calls = append(calls, awareCalls...)
		}
	}

	// TODO
	blockNumber, results, err := gen.m.Aggregate(ctx, calls...)
	if err != nil {
		return err
	}
	split := 0
	for i, count := range callCounts {
		if count > 0 {
			aware := gen.awares[i]
			raw := results[split : split+count]
			state := aware.NormalizeState(raw)
			aware.SetState(state, blockNumber)
			split = split + count
		}
	}

	return nil
}
