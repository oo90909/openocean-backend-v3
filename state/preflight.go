package state

import (
	"backend.v3/pkg/multicall"
)

type StatePreflight interface {
	Preflight() bool

	SetPreflight(raw any, blockNumber uint64)
}

type MulticallStatePreflight interface {
	StatePreflight

	PreflightCalls() []*multicall.ContractCall
}

type MulticallPreflightFetcher struct {
	m           *multicall.Multicall
	preflights  []MulticallStatePreflight
	blockNumber uint64
}

func NewMulticallPreflightFetcher(m *multicall.Multicall, preflights ...MulticallStatePreflight) *MulticallPreflightFetcher {
	return &MulticallPreflightFetcher{m: m, preflights: preflights}
}

func NewMulticallPreflightFetcherWithBlock(m *multicall.Multicall, blockNumber uint64, preflights ...MulticallStatePreflight) *MulticallPreflightFetcher {
	return &MulticallPreflightFetcher{m, preflights, blockNumber}
}

func (f *MulticallPreflightFetcher) Fetch() error {
	callCounts := make([]int, 0, len(f.preflights))
	calls := make([]*multicall.ContractCall, 0)
	for _, aware := range f.preflights {
		awareCalls := aware.PreflightCalls()
		if len(awareCalls) == 0 {
			// return errors.New("cannot implement MulticallStatePreflight.Calls returning zero length slice")
			callCounts = append(callCounts, 0)
		} else {
			callCounts = append(callCounts, len(awareCalls))
			calls = append(calls, awareCalls...)
		}
	}
	Fetch(f.m, f.preflights, callCounts, calls, 0, func(preflight MulticallStatePreflight, raw any, blockNumber uint64) {
		preflight.SetPreflight(raw, blockNumber)
	}, f.blockNumber)
	return nil
}
