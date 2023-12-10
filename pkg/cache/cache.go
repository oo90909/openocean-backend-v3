package cache

import (
	"errors"
	"sync/atomic"
)

// Entry status constants
const (
	invalid uint32 = iota
	initialized
	loading
	active
)

type Remover[K any] interface {
	Remove(K)
}

type entry[K any, V any] struct {
	key    K
	value  V
	status atomic.Uint32
	signal chan struct{}
	err    error
}

var ErrCanNotLoadValue = errors.New("can't load value")

func newEntry[K any, V any](key K) *entry[K, V] {
	return &entry[K, V]{key: key, signal: make(chan struct{})}
}

func (e *entry[K, V]) getOrLoad(r Remover[K], loader Loader[K, V]) (V, error) {
	var zero V
	switch e.status.Load() {
	case invalid:
		if e.status.CompareAndSwap(invalid, loading) {
			value, err := loader(e.key)
			// nil value is not allowed because it will cause the
			// data inconsistency with the persistence layer.
			if err == ErrCanNotLoadValue {
				// err = fmt.Errorf("can't load value of key: [%v]", e.key) TODO
				e.value = zero
			} else {
				e.value = value
			}
			e.err = err
			if err == nil {
				e.status.CompareAndSwap(loading, active)
			} else {
				r.Remove(e.key)
			}
			// close the signal chan to wake up all blocking goroutines
			close(e.signal)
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

func (e *entry[K, V]) initialize() bool {
	return e.status.CompareAndSwap(invalid, initialized)
}

// Loader is responsible for loading the cache value if it
// hasn't been cached yet.
type Loader[K any, V any] func(K) (V, error)

type Reloader[K any, V any] func(key K, current V) (V, error)
