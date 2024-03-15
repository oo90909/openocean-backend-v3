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
	skipSubscribe bool
}

func (aware *baseStatefulStateAware[S]) SkipSubscribe() {
	aware.skipSubscribe = true
}

func (aware *baseStatefulStateAware[S]) Stale() bool {
	return !aware.initialized || aware.Invalid()
}

func (aware *baseStatefulStateAware[S]) InitializeState(s any, blockNumber uint64) {
	var cast *S
	if s != nil {
		cast = s.(*S)
	} else {
		var zero S
		cast = &zero
	}
	if !aware.initialized {
		aware.Initialize(blockNumber, state.StatefulInitialization[S]{State: cast, SkipSubscribe: aware.skipSubscribe})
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

type BaseStatefulProtocolFactory[S any] struct {
	state.StatefulLogSubscriber[S]
	BaseFactory
	Abi *abi.ABI
}

func (f *BaseStatefulProtocolFactory[S]) AfterRegistered(_ FactoryRegistry) {
	// set the initial state with zero blockNumber and zero state value
	var zero S
	f.Initialize(0, state.StatefulInitialization[S]{State: &zero})
}

type BaseStatefulProtocol[S any] struct {
	baseStatefulStateAware[S]
	BaseProtocol
	Abi *abi.ABI

	// the fallback state if the current subscriber invalid flag is set
	fallback atomic.Pointer[S]
}

func (p *BaseStatefulProtocol[S]) State(minBlockNumber uint64) *S {
	s := p.baseStatefulStateAware.State(minBlockNumber)
	if s == nil {
		s = p.fallback.Load()
	}
	return s
}

func (p *BaseStatefulProtocol[S]) UpdateStateInRedis(s *S) {
	cache := state.RedisCacheOfChain(p.ChainId())
	cache.UpdateProtocolState(p.Id(), &state.StateInRedis[S]{State: s, BlockNumber: p.StateBlockNumber()})
}

func (p *BaseStatefulProtocol[S]) InitializeState(s any, blockNumber uint64) {
	if p.AfterStateSet == nil {
		p.AfterStateSet = func(s *S, blockNumber uint64) {
			if s != nil {
				p.UpdateStateInRedis(s)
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
		p.Initialize(blockNumber, state.StatefulInitialization[S]{State: cast, CacheLoaded: true, SkipSubscribe: p.skipSubscribe})
		p.initialized = true
	}
}

// implements state.RedisStateAware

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

type redisStateUnmarshaler func(value string) (any, uint64, error)

func (p *BaseStatefulProtocol[S]) OnChannelPayload(channel string, payloads ...any) {
	payload := payloads[0].(string)
	if fn, ok := payloads[1].(redisStateUnmarshaler); ok {
		state, bn, err := fn(payload)
		if err != nil {
			p.Logger.Error().Str("value", payload).Err(err).Msg("failed to unmarshall state in redis")
			return
		}
		p.fallback.Store(state.(*S))
		p.SetState(state, bn)
		p.initialized = true
	}
}
