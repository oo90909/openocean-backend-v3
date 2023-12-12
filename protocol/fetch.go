package protocol

import (
	"backend.v3/pkg/multicall"
	"backend.v3/state"
	"backend.v3/token"
)

type MulticallProtocolFetcher struct {
	m         *multicall.Multicall
	from      token.Token
	to        token.Token
	callables []CallableFactory
}

func (f *MulticallProtocolFetcher) Fetch() []Protocol {
	callCounts := make([]int, len(f.callables))
	calls := make([]*multicall.ContractCall, 0)
	for i, c := range f.callables {
		cs := c.GetProtocolCalls(f.from, f.to)
		if len(cs) == 0 {
			callCounts[i] = 0
		} else {
			callCounts[i] = len(cs)
			calls = append(calls, cs...)
		}
	}

	if len(calls) > 0 {
		protocols := make([]Protocol, 0, len(f.callables))
		split := 0
		state.Fetch(f.m, f.callables, callCounts, calls, 100, func(cf CallableFactory, raw any, _ uint64) {
			results := (raw.([]any))
			count := len(raw.([]any))
			ps := cf.AfterCalled(f.from, f.to, calls[split:split+count], results)
			if len(ps) > 0 {
				protocols = append(protocols, ps...)
			}
			split = split + count
		}, 0)
		return protocols
	}

	return nil
}
