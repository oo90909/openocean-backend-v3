package protocol

import (
	"time"

	"backend.v3/config"
	"backend.v3/constants/chain"
	"backend.v3/pkg/set"
	"backend.v3/state"
	"github.com/rs/zerolog"
)

func AdaptiveInterval(interval time.Duration) time.Duration {
	if config.Master() {
		return interval
	}
	return max(interval/10, 5*time.Minute)
}

type nilSet struct {
	f   Factory
	raw set.Set[string]
}

func (s *nilSet) Add(v string) bool {
	return s.raw.Add(v)
}

func (s *nilSet) Remove(v string) bool {
	if config.Master() {
		// in master node, publish a notification when a value is removed
		go state.RedisCacheOfChain(s.f.ChainId()).PublishFactoryState(s.f.Id(), v)
	}
	return s.raw.Remove(v)
}

func (s *nilSet) Has(v string) bool {
	return s.raw.Has(v)
}

func (s *nilSet) Clear() {
	s.raw.Clear()
}

func (s *nilSet) Intersect(other set.Set[string]) set.Set[string] {
	panic("not implemented")
}

func (s *nilSet) Range(f func(string) bool) {
	s.raw.Range(f)
}

func (s *nilSet) Size() int {
	return s.raw.Size()
}

type scale struct {
	chainId   chain.ChainId
	callbacks map[string]func(string)
	logger    zerolog.Logger
}

func (s *scale) NilSet(f Factory, raw set.Set[string]) set.Set[string] {
	nils := &nilSet{f: f, raw: raw}
	if config.Slave() {
		// in slave nodes, remove the value according to the notification
		s.OnNotification(f, func(value string) {
			nils.Remove(value)
		})
	}
	return nils
}

func (s *scale) Notify(f Factory, value any) {
	if config.Master() {
		s.logger.Debug().Str("factory", f.ProtocolName()).Any("notification", value).Send()
		state.RedisCacheOfChain(s.chainId).PublishFactoryState(f.Id(), value)
	}
}

func (s *scale) OnNotification(f Factory, cb func(value string)) {
	if config.Slave() {
		if _, ok := s.callbacks[f.Id()]; ok {
			panic("duplicated callback")
		}
		s.callbacks[f.Id()] = func(v string) {
			s.logger.Debug().Str("factory", f.ProtocolName()).Str("notification", v).Send()
			cb(v)
		}
	}
}

var scaleInstances = chain.NewChainInstances(func(chainId chain.ChainId) (*scale, error) {
	s := &scale{
		chainId:   chainId,
		callbacks: make(map[string]func(string)),
		logger:    chainId.Logger().With().Str("scope", "scale").Logger(),
	}
	if config.Slave() {
		state.RedisCacheOfChain(chainId).SubscribeFactoryStates(func(id, value string) {
			if cb, ok := s.callbacks[id]; ok {
				cb(value)
			}
		})
	}
	return s, nil
})

func scaleOfChain(chainId chain.ChainId) *scale {
	return scaleInstances.InstanceOf(chainId)
}
