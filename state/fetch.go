package state

import (
	"fmt"
	"math"
	"sync"

	"backend.v3/config"
	"backend.v3/pkg/multicall"
	"backend.v3/pkg/slices"
)

type NillableStateful interface {
	// if nil result can be consumed
	NillableOnError(error) bool
}

func sliceWhere(callCounts []int, calls []*multicall.ContractCall, slice int) (int, int) {
	if slice == 0 {
		return len(callCounts), len(calls)
	}
	idx := 0
	size := 0
	for i, count := range callCounts {
		size += count
		if i > 0 && size > slice {
			return i, size - count
		}
		idx = i + 1
	}
	return idx, size
}

func Fetch[S ~[]C, C any](m *multicall.Multicall, consumers S, callCounts []int, calls []*multicall.ContractCall, slice int, consume func(C, any, uint64), bn uint64) {
	sliceConsumers := make([][]C, 0)
	sliceCallCounts := make([][]int, 0)
	sliceCalls := make([][]*multicall.ContractCall, 0)

	for idx, size := sliceWhere(callCounts, calls, slice); len(callCounts) > 0; idx, size = sliceWhere(callCounts, calls, slice) {
		sliceConsumers = append(sliceConsumers, consumers[:idx])
		sliceCallCounts = append(sliceCallCounts, callCounts[:idx])
		sliceCalls = append(sliceCalls, calls[:size])

		consumers = consumers[idx:]
		callCounts = callCounts[idx:]
		calls = calls[size:]
	}

	var wg sync.WaitGroup
	wg.Add(len(sliceConsumers))
	for i, s := range sliceConsumers {
		consumers := s
		callCounts := sliceCallCounts[i]
		calls := sliceCalls[i]
		go func() {
			defer wg.Done()

			if len(calls) > 0 {
				var blockNumber uint64
				var results []any
				var err error
				ctx, cancel := config.RpcContext()
				defer cancel()

				if bn == math.MaxUint64 {
					blockNumber, err = m.BlockNumber(ctx)
					if err != nil {
						Fetch(m, consumers, callCounts, calls, slice, consume, bn)
						return
					}

					ctx, cancel = config.RpcContext()
					defer cancel()
					_, results, err = m.Aggregate(ctx, calls...)
				} else if bn > 0 {
					blockNumber, results, err = m.AggregateWithBlock(ctx, bn, calls...)
				} else {
					blockNumber, results, err = m.Aggregate(ctx, calls...)
				}

				if err != nil {
					m.Logger.Trace().Str("scope", "multicall").Int("slice", slice).Int("consumers", len(consumers)).Int("calls", len(calls)).Err(err).Send()
					if slices.Count(callCounts, func(_, e int) bool { return e > 0 }) > 1 {
						Fetch(m, consumers, callCounts, calls, len(calls)/2, consume, bn) // recursive call
						return
					} else {
						stringers := make([]fmt.Stringer, len(calls))
						for i, call := range calls {
							stringers[i] = call
						}
						m.Logger.Error().Str("scope", "multicall").Stringers("calls", stringers).Err(err).Send()
						if stateful, ok := any(consumers[0]).(NillableStateful); ok && stateful.NillableOnError(err) {
							ctx, cancel = config.RpcContext()
							defer cancel()
							blockNumber, _ = m.BlockNumber(ctx)
							consume(consumers[0], nil, blockNumber)
						}
						return
					}
				}

				split := 0
				for i, count := range callCounts {
					if count > 0 {
						consumer := consumers[i]
						raw := results[split : split+count]
						consume(consumer, raw, blockNumber)
						split = split + count
					}
				}
			}
		}()
	}
	wg.Wait()
}
