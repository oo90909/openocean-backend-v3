package state

import (
	"backend.v3/pkg/multicall"
)

type StateAware interface {
	Stale() bool

	InitializeState(state any, blockNumber uint64)

	SetState(state any, blockNumber uint64)
}

type MulticallStateAware interface {
	StateAware

	NormalizeState(raw any, blockNumber uint64) any

	Calls() []*multicall.ContractCall
}

type MulticallStateFetcher struct {
	m           *multicall.Multicall
	awares      []MulticallStateAware
	blockNumber uint64
}

func NewMulticallStateFetcher(m *multicall.Multicall, awares ...MulticallStateAware) *MulticallStateFetcher {
	return &MulticallStateFetcher{m: m, awares: awares}
}

func NewMulticallStateFetcherWithBlock(m *multicall.Multicall, blockNumber uint64, awares ...MulticallStateAware) *MulticallStateFetcher {
	return &MulticallStateFetcher{m, awares, blockNumber}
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
			// return errors.New("cannot implement MulticallStateAware.Calls returning zero length slice")
			callCounts = append(callCounts, 0)
		} else {
			callCounts = append(callCounts, len(awareCalls))
			calls = append(calls, awareCalls...)
		}
	}
	Fetch(f.m, f.awares, callCounts, calls, slice, func(aware MulticallStateAware, raw any, blockNumber uint64) {
		state := aware.NormalizeState(raw, blockNumber)
		aware.SetState(state, blockNumber)
	}, f.blockNumber)
	return nil
}

type StateInRedis[S any] struct {
	State       *S     `json:"s"`
	BlockNumber uint64 `json:"bn"`
}

type RedisStateAware interface {
	StateAware

	Uninitialized() bool

	UnmarshalStateInRedis(string) (any, uint64, error)
}

type ListenableRedisStateAware interface {
	RedisStateAware

	OnChannelPayload(string, ...any)
}
