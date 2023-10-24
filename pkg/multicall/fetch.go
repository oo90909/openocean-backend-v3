package multicall

import (
	"context"
	"sync"
)

func Aggregate(m *Multicall, calls ...*ContractCall) []any {
	_, results, err := m.Aggregate(context.Background(), calls...)
	if err == nil {
		return results
	}
	// TODO logging error
	if len(calls) == 1 {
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
