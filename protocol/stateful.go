package protocol

import (
	"encoding/json"
	"math/big"
	"sync/atomic"

	"backend.v3/config"
	"backend.v3/constants"
	"backend.v3/constants/chain"
	"backend.v3/pkg/solidity"
	"backend.v3/state"
	"github.com/ethereum/go-ethereum/accounts/abi"
)

type NilState struct{}

type Erc4626State struct {
	TotalSupply   *big.Int `json:"ts"`
	TotalAssets   *big.Int `json:"ta"`
	DecimalOffset uint8    `json:"dec"`
}

func (s *Erc4626State) Deposit(amount *big.Int) *big.Int {
	return solidity.MulDivRoundingDown(
		amount,
		new(big.Int).Add(s.TotalSupply, constants.BigPows[s.DecimalOffset]),
		new(big.Int).Add(s.TotalAssets, constants.BigOne),
	)
}

func (s *Erc4626State) Redeem(amount *big.Int) *big.Int {
	return solidity.MulDivRoundingDown(
		amount,
		new(big.Int).Add(s.TotalAssets, constants.BigOne),
		new(big.Int).Add(s.TotalSupply, constants.BigPows[s.DecimalOffset]),
	)
}

func (s *Erc4626State) Gas() *big.Int {
	return big.NewInt(800_000)
}

type BlockState struct {
	BlockNumber uint64 `json:"bn"`
}

type baseStatefulStateAware[S any] struct {
	state.StatefulLogSubscriber[S]
	initialized   atomic.Bool
	skipSubscribe bool
}

func (aware *baseStatefulStateAware[S]) SkipSubscribe() {
	aware.skipSubscribe = true
}

func (aware *baseStatefulStateAware[S]) Stale() bool {
	return !aware.initialized.Load() || aware.Invalid()
}

func (aware *baseStatefulStateAware[S]) InitializeState(s any, blockNumber uint64) {
	if !aware.initialized.Load() {
		var cast *S
		if s != nil {
			cast = s.(*S)
		}
		aware.Initialize(blockNumber, state.StatefulInitialization[S]{State: cast, SkipSubscribe: aware.skipSubscribe})
		aware.initialized.Store(true)
	}
}

func (aware *baseStatefulStateAware[S]) SetState(s any, blockNumber uint64) {
	if s != nil {
		aware.StatefulLogSubscriber.SetState(s.(*S), blockNumber)
	}
}

type BaseStatefulProtocolFactory[S any] struct {
	state.StatefulLogSubscriber[S]
	BaseFactory
	Abi *abi.ABI
}

func (f *BaseStatefulProtocolFactory[S]) AfterRegistered(_ FactoryRegistry) {
	f.EnsureBaseStatefulProtocolFactory()
	// set the initial state with zero blockNumber and zero state value
	var zero S
	if f.LogSubscriberConfig.PollingBlocks > 0 {
		// mustn't specify state block number as zero so PollingBlocks will take effect
		f.Initialize(1, state.StatefulInitialization[S]{State: &zero})
	} else {
		f.Initialize(0, state.StatefulInitialization[S]{State: &zero})
	}
}

func (f *BaseStatefulProtocolFactory[S]) EnsureBaseStatefulProtocolFactory() {
	if f.BeforeInvalidate == nil {
		f.BeforeInvalidate = func() bool {
			// stateful factories will never be invalid
			return false
		}
	}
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

func (p *BaseStatefulProtocol[S]) EnsureBaseStatefulProtocol() {
	if config.Master() {
		if p.AfterStateSet == nil {
			p.AfterStateSet = func(s *S, blockNumber uint64) {
				if s != nil {
					p.fallback.Store(s)
					p.UpdateStateInRedis(s)
				}
			}
		}
		if !config.Test() && p.AfterInvalidate == nil {
			p.AfterInvalidate = func() {
				ctx := p.factory.Context()
				if pr, ok := ctx.GetProtocol(p.Id()); ok && ctx.ChainId() == chain.Base {
					go ctx.UpdateStates(pr)
				}
			}
		}
	}
}

func (p *BaseStatefulProtocol[S]) InitializeState(s any, blockNumber uint64) {
	p.EnsureBaseStatefulProtocol()
	if s == nil {
		p.baseStatefulStateAware.InitializeState(s, blockNumber)
		return
	}
	if !p.initialized.Load() {
		cast := s.(*S)
		p.Initialize(blockNumber, state.StatefulInitialization[S]{State: cast, CacheLoaded: true, SkipSubscribe: p.skipSubscribe})
		p.fallback.Store(cast)
		p.initialized.Store(true)
	}
}

// implements state.RedisStateAware

func (p *BaseStatefulProtocol[S]) Uninitialized() bool {
	return !p.initialized.Load()
}

func (p *BaseStatefulProtocol[S]) UnmarshalStateInRedis(value string) (any, uint64, error) {
	// TODO changed json schema may cause protocol unable to initialize
	var s state.StateInRedis[S]
	err := json.Unmarshal([]byte(value), &s)
	if err != nil {
		return nil, 0, err
	}
	return s.State, s.BlockNumber, nil
}

type redisStateUnmarshaler func(value string) (any, uint64, error)

func (p *BaseStatefulProtocol[S]) OnChannelPayload(channel string, payloads ...any) {
	if p.initialized.Load() {
		payload := payloads[0].(string)
		if fn, ok := payloads[1].(redisStateUnmarshaler); ok {
			state, bn, err := fn(payload)
			if err != nil {
				p.Logger.Error().Str("value", payload).Err(err).Msg("failed to unmarshall state in redis")
				return
			}
			p.SetState(state, bn)
			p.fallback.Store(state.(*S))
		}
	}
}
