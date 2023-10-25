package state

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"backend.v3/pkg/multicall"
)

type StateAware interface {
	Stale() bool

	NormalizeState(raw any) any

	SetStateAny(state any, blockNumber uint64)
}

type MulticallStateAware interface {
	StateAware

	Calls() []*multicall.ContractCall
}

type MulticallStateGenerator struct {
	m      *multicall.Multicall
	awares []MulticallStateAware
}

func NewMulticallStateGenerator(m *multicall.Multicall, awares ...MulticallStateAware) *MulticallStateGenerator {
	return &MulticallStateGenerator{m, awares}
}

func (gen *MulticallStateGenerator) Generate() error {
	return gen.GenerateSlice(0)
}

func (gen *MulticallStateGenerator) GenerateSlice(slice int) error {
	callCounts := make([]int, 0, len(gen.awares))
	calls := make([]*multicall.ContractCall, 0)
	for _, aware := range gen.awares {
		awareCalls := aware.Calls()
		if len(awareCalls) == 0 {
			return errors.New("cannot implement MulticallStateAware.Calls returning zero length slice")
		}
		callCounts = append(callCounts, len(awareCalls))
		calls = append(calls, awareCalls...)
	}
	gen.callSlice(gen.awares, callCounts, calls, slice)
	return nil
}

func (gen *MulticallStateGenerator) callSlice(awares []MulticallStateAware, callCounts []int, calls []*multicall.ContractCall, slice int) {
	sliceAwares := make([][]MulticallStateAware, 0)
	sliceCallCounts := make([][]int, 0)
	sliceCalls := make([][]*multicall.ContractCall, 0)

	for idx := gen.slice(callCounts, slice); len(callCounts) > 0; idx = gen.slice(callCounts, slice) {
		sliceAwares = append(sliceAwares, awares[:idx])
		sliceCallCounts = append(sliceCallCounts, callCounts[:idx])
		sliceCalls = append(sliceCalls, calls[:idx])

		awares = awares[idx:]
		callCounts = callCounts[idx:]
		calls = calls[idx:]
	}

	var wg sync.WaitGroup
	wg.Add(len(sliceAwares))
	for i, s := range sliceAwares {
		awares := s
		callCounts := sliceCallCounts[i]
		calls := sliceCalls[i]
		go func() {
			defer wg.Done()

			blockNumber, results, err := gen.m.Aggregate(context.Background(), calls...) // TODO context
			if err != nil {
				// TODO logging error
				fmt.Println(err)
				if len(awares) > 1 {
					gen.callSlice(awares, callCounts, calls, len(calls)/2) // recursive call
					return
				}
			}
			split := 0
			for i, count := range callCounts {
				if count > 0 {
					aware := awares[i]
					raw := results[split : split+count]
					state := aware.NormalizeState(raw)
					aware.SetStateAny(state, blockNumber)
					split = split + count
				}
			}
		}()
	}
	wg.Wait()
}

func (gen *MulticallStateGenerator) slice(callCounts []int, slice int) int {
	if slice == 0 {
		return len(callCounts)
	}
	idx := 0
	size := 0
	for i, count := range callCounts {
		size += count
		if size > slice {
			return i + 1
		}
		idx = i + 1
	}
	return idx
}
