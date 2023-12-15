package chain

import (
	"backend.v3/pkg/cache"
)

type ChainInstances[T any] struct {
	instances *cache.LoadableSimpleCache[ChainId, T]
}

func NewChainInstances[T any](loader cache.Loader[ChainId, T]) *ChainInstances[T] {
	return &ChainInstances[T]{instances: cache.NewLoadableSimpleCache[ChainId, T](loader)}
}

func (ci *ChainInstances[T]) InstanceOf(chainId ChainId) T {
	instance, err := ci.instances.Get(chainId)
	if err != nil {
		panic(err) // TODO handle error instead of panic
	}
	return instance
}
