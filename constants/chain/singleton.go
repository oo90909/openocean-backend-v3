package chain

import (
	"sync"

	"backend.v3/pkg/cache"
)

type ChainInstances[T any] struct {
	mu        sync.RWMutex
	instances *cache.LoadableSimpleCache[ChainId, T]
}

func NewChainSingletons[T any](loader cache.Loader[ChainId, T]) *ChainInstances[T] {
	return &ChainInstances[T]{instances: cache.NewLoadableSimpleCache[ChainId, T](loader)}
}

func (ci *ChainInstances[T]) InstanceOf(chainId ChainId) T {
	ci.mu.RLock()
	instance, err := ci.instances.Get(chainId)
	if err != nil {
		panic(err)
	}
	return instance
}
