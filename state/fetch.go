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

	InitializeState(state any, blockNumber uint64)

	NormalizeState(raw any, blockNumber uint64) any

	SetState(state any, blockNumber uint64)
}

type MulticallStateAware interface {
	StateAware

	Calls() []*multicall.ContractCall
}

type MulticallStateFetcher struct {
	m      *multicall.Multicall
	awares []MulticallStateAware
}

func NewMulticallStateFetcher(m *multicall.Multicall, awares ...MulticallStateAware) *MulticallStateFetcher {
	return &MulticallStateFetcher{m, awares}
}

func (f *MulticallStateFetcher) Fetch() error {
	return f.FetchSlice(0)
}

func (f *MulticallStateFetcher) FetchSlice(slice int) error {
	callCounts := make([]int, 0, len(f.awares))
	calls := make([]*multicall.ContractCall, 0)
	for _, aware := range f.awares {
		awareCalls := aware.Calls()
		if len(awareCalls) == 0 {
			return errors.New("cannot implement MulticallStateAware.Calls returning zero length slice")
		}
		callCounts = append(callCounts, len(awareCalls))
		calls = append(calls, awareCalls...)
	}
	f.fetch(f.awares, callCounts, calls, slice)
	return nil
}

func (f *MulticallStateFetcher) fetch(awares []MulticallStateAware, callCounts []int, calls []*multicall.ContractCall, slice int) {
	sliceAwares := make([][]MulticallStateAware, 0)
	sliceCallCounts := make([][]int, 0)
	sliceCalls := make([][]*multicall.ContractCall, 0)

	for idx, size := f.slice(callCounts, calls, slice); len(callCounts) > 0; idx, size = f.slice(callCounts, calls, slice) {
		sliceAwares = append(sliceAwares, awares[:idx])
		sliceCallCounts = append(sliceCallCounts, callCounts[:idx])
		sliceCalls = append(sliceCalls, calls[:size])

		awares = awares[idx:]
		callCounts = callCounts[idx:]
		calls = calls[size:]
	}

	var wg sync.WaitGroup
	wg.Add(len(sliceAwares))
	for i, s := range sliceAwares {
		awares := s
		callCounts := sliceCallCounts[i]
		calls := sliceCalls[i]
		go func() {
			defer wg.Done()

			if len(calls) > 0 {
				blockNumber, results, err := f.m.Aggregate(context.Background(), calls...) // TODO context
				if err != nil {
					if len(awares) > 1 {
						f.fetch(awares, callCounts, calls, len(calls)/2) // recursive call
						return
					} else {
						// TODO logging error
						fmt.Println(err)
					}
				}
				split := 0
				for i, count := range callCounts {
					if count > 0 {
						aware := awares[i]
						raw := results[split : split+count]
						state := aware.NormalizeState(raw, blockNumber)
						aware.SetState(state, blockNumber)
						split = split + count
					}
				}
			}
		}()
	}
	wg.Wait()
}

func (f *MulticallStateFetcher) slice(callCounts []int, calls []*multicall.ContractCall, slice int) (int, int) {
	if slice == 0 {
		return len(callCounts), len(calls)
	}
	idx := 0
	size := 0
	for i, count := range callCounts {
		size += count
		if size > slice {
			return i + 1, size
		}
		idx = i + 1
	}
	return idx, size
}
