package cache

import (
	"errors"
	"fmt"
	"sync/atomic"
)

// Entry status constants
const (
	invalid uint32 = iota
	loading
	active
)

type Remover[K any] interface {
	Remove(K)
}

type entry[K any, V any] struct {
	key    K
	value  V
	loader Loader[K, V]
	status atomic.Uint32
	signal chan struct{}
	err    error
}

var ErrCanNotLoadValue = errors.New("can't load value")

func newEntry[K any, V any](key K, loader Loader[K, V]) *entry[K, V] {
	return &entry[K, V]{key: key, loader: loader, signal: make(chan struct{})}
}

func (e *entry[K, V]) getOrLoad(r Remover[K]) (V, error) {
	switch e.status.Load() {
	case invalid:
		if e.status.CompareAndSwap(invalid, loading) {
			defer func() {
				if r := recover(); r != nil {
					if err, ok := r.(error); ok {
						e.err = err
					} else {
						e.err = fmt.Errorf("%v", r)
					}
				}
				if e.err == nil {
					e.status.CompareAndSwap(loading, active)
				} else if r != nil {
					r.Remove(e.key)
				}
				// optimize for gc
				e.loader = nil
				// close the signal chan to wake up all blocking goroutines
				close(e.signal)
			}()

			value, err := e.loader(e.key)
			e.value = value
			e.err = err
			return value, err
		}
		<-e.signal
		return e.value, e.err
	case loading:
		<-e.signal
		return e.value, e.err
	default:
		return e.value, e.err
	}
}

// Loader is responsible for loading the cache value if it
// hasn't been cached yet.
type Loader[K any, V any] func(K) (V, error)

type Reloader[K any, V any] func(key K, current V) (V, error)
