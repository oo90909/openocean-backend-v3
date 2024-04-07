package protocol

import (
	"backend.v3/pkg/multicall"
	"backend.v3/state"
	"backend.v3/token"
)

type MulticallProtocolFetcher struct {
	m       *multicall.Multicall
	fetches []*protocolFetch
}

type protocolFetch struct {
	from      token.Token
	to        token.Token
	callable  CallableFactory
	calls     []*multicall.ContractCall
	protocols []Protocol
}

func (f *MulticallProtocolFetcher) Fetch() []Protocol {
	callCounts := make([]int, len(f.fetches))
	calls := make([]*multicall.ContractCall, 0)
	for i, fetch := range f.fetches {
		cs := fetch.callable.GetProtocolCalls(fetch.from, fetch.to)
		if len(cs) == 0 {
			callCounts[i] = 0
		} else {
			callCounts[i] = len(cs)
			calls = append(calls, cs...)
			fetch.calls = cs
		}
	}

	if len(calls) > 0 {
		state.Fetch(f.m, f.fetches, callCounts, calls, 100, func(fetch *protocolFetch, raw any, _ uint64) {
			results := raw.([]any)
			fetch.protocols = fetch.callable.AfterCalled(fetch.from, fetch.to, fetch.calls, results)
		}, 0)
		protocols := make([]Protocol, 0, 4)
		for _, fetch := range f.fetches {
			if len(fetch.protocols) > 0 {
				protocols = append(protocols, fetch.protocols...)
			}
		}
		return protocols
	}

	return nil
}
