package protocol

import (
	"encoding/json"
	"sync/atomic"

	"backend.v3/state"
	"github.com/ethereum/go-ethereum/accounts/abi"
)

type NilState struct{}

type baseStatefulStateAware[S any] struct {
	state.StatefulLogSubscriber[S]
	initialized   bool
	SkipSubscribe bool
}

func (aware *baseStatefulStateAware[S]) InitializeState(s any, blockNumber uint64) {
	var cast *S
	if s != nil {
		cast = s.(*S)
	}
	if !aware.initialized {
		aware.Initialize(blockNumber, state.StatefulInitialization[S]{State: cast, SkipSubscribe: aware.SkipSubscribe}) // TODO handle error
		aware.initialized = true
	}
}

func (aware *baseStatefulStateAware[S]) SetState(s any, blockNumber uint64) {
	var cast *S
	if s != nil {
		cast = s.(*S)
	}
	aware.StatefulLogSubscriber.SetState(cast, blockNumber)
}

func (aware *baseStatefulStateAware[S]) Stale() bool {
	return !aware.initialized || aware.Invalid()
}

type BaseStatefulProtocolFactory[S any] struct {
	state.StatefulLogSubscriber[S]
	BaseFactory
	Abi *abi.ABI
}

func (f *BaseStatefulProtocolFactory[S]) AfterRegistered(_ FactoryRegistry) {
	f.Initialize(f.ctx.LatestBlockNumber(), state.StatefulInitialization[S]{Nillable: true})
}

type BaseStatefulProtocol[S any] struct {
	baseStatefulStateAware[S]
	BaseProtocol
	Abi *abi.ABI

	// the fallback state if the current subscriber invalid flag is set
	fallback atomic.Pointer[S]
}

// adapt to state.RedisStateAware
func (p *BaseStatefulProtocol[S]) State(minBlockNumber uint64) *S {
	s := p.baseStatefulStateAware.State(minBlockNumber)
	if s == nil {
		s = p.fallback.Load()
	}
	return s
}

func (p *BaseStatefulProtocol[S]) UpdateStateInRedis(s *S, blockNumber uint64) {
	cache := state.RedisCacheOfChain(p.ChainId())
	cache.Update(p.Id(), &state.StateInRedis[S]{State: s, BlockNumber: blockNumber})
}

func (p *BaseStatefulProtocol[S]) InitializeState(s any, blockNumber uint64) {
	if p.AfterStateSet == nil {
		p.AfterStateSet = func(s *S, blockNumber uint64) {
			if s != nil {
				p.UpdateStateInRedis(s, blockNumber)
				p.fallback.Store(s)
			}
		}
	}
	if s == nil {
		p.baseStatefulStateAware.InitializeState(s, blockNumber)
		return
	}
	if !p.initialized {
		cast := s.(*S)
		p.fallback.Store(cast)
		p.Initialize(blockNumber, state.StatefulInitialization[S]{State: cast, CacheLoaded: true, SkipSubscribe: p.SkipSubscribe})
		p.initialized = true
	}
}

func (p *BaseStatefulProtocol[S]) Uninitialized() bool {
	return !p.initialized
}

func (p *BaseStatefulProtocol[S]) UnmarshalStateInRedis(value string) (any, uint64, error) {
	var s state.StateInRedis[S]
	err := json.Unmarshal([]byte(value), &s)
	if err != nil {
		return nil, 0, err
	}
	return s.State, s.BlockNumber, nil
}
