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

type callableConsumer struct {
	callable  CallableFactory
	calls     []*multicall.ContractCall
	protocols []Protocol
}

func (f *MulticallProtocolFetcher) Fetch() []Protocol {
	callCounts := make([]int, len(f.callables))
	calls := make([]*multicall.ContractCall, 0)
	consumers := make([]*callableConsumer, len(f.callables))
	for i, cf := range f.callables {
		cs := cf.GetProtocolCalls(f.from, f.to)
		if len(cs) == 0 {
			callCounts[i] = 0
		} else {
			callCounts[i] = len(cs)
			calls = append(calls, cs...)
			consumers[i] = &callableConsumer{
				callable: cf,
				calls:    cs,
			}
		}
	}

	if len(calls) > 0 {
		state.Fetch(f.m, consumers, callCounts, calls, 100, func(consumer *callableConsumer, raw any, _ uint64) {
			results := raw.([]any)
			consumer.protocols = consumer.callable.AfterCalled(f.from, f.to, consumer.calls, results)
		}, 0)
		protocols := make([]Protocol, 0, len(calls))
		for _, c := range consumers {
			if len(c.protocols) > 0 {
				protocols = append(protocols, c.protocols...)
			}
		}
		return protocols
	}

	return nil
}
