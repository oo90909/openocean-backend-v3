package multicall

import (
	"sync"

	"backend.v3/config"
)

func Aggregate(m *Multicall, calls ...*ContractCall) []any {
	ctx, cancel := config.RpcContext()
	defer cancel()

	_, results, err := m.Aggregate(ctx, calls...)
	if err == nil {
		return results
	}
	if len(calls) == 1 {
		m.Logger.Error().Str("scope", "multicall").Stringer("call", calls[0]).Err(err).Send()
		return []any{nil}
	}
	results = make([]any, len(calls))
	split := len(calls) / 2
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		firstCalls := calls[:split]
		first := Aggregate(m, firstCalls...)
		copy(results[:split], first)
	}()
	go func() {
		defer wg.Done()
		secondCalls := calls[split:]
		second := Aggregate(m, secondCalls...)
		copy(results[split:], second)
	}()
	wg.Wait()
	return results
}
