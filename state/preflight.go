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
	m          *multicall.Multicall
	preflights []MulticallStatePreflight
}

func NewMulticallPreflightFetcher(m *multicall.Multicall, preflights ...MulticallStatePreflight) *MulticallPreflightFetcher {
	return &MulticallPreflightFetcher{m, preflights}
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
	fetch(f.m, f.preflights, callCounts, calls, 0, func(preflight MulticallStatePreflight, raw any, blockNumber uint64) {
		preflight.SetPreflight(raw, blockNumber)
	})
	return nil
}
