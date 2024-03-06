package set

import (
	"sync"
	"sync/atomic"
)

type syncMapSet[V comparable] struct {
	values sync.Map
	size   atomic.Int32
}

func NewSyncMapSet[V comparable](values ...V) Set[V] {
	s := &syncMapSet[V]{}
	for _, value := range values {
		s.Add(value)
	}
	return s
}

func (s *syncMapSet[V]) Add(value V) bool {
	_, loaded := s.values.LoadOrStore(value, v)
	if !loaded {
		s.size.Add(1)
	}
	return !loaded
}

func (s *syncMapSet[V]) Remove(value V) bool {
	_, loaded := s.values.LoadAndDelete(value)
	if loaded {
		s.size.Add(-1)
	}
	return loaded
}

func (s *syncMapSet[V]) Has(value V) bool {
	_, ok := s.values.Load(value)
	return ok
}

func (s *syncMapSet[V]) Clear() {
	panic("not implemented")
}

func (s *syncMapSet[V]) Intersect(other Set[V]) Set[V] {
	intersection := NewSyncMapSet[V]()
	s.Range(func(value V) bool {
		if other.Has(value) {
			intersection.Add(value)
		}
		return true
	})
	return intersection
}

func (s *syncMapSet[V]) Range(f func(value V) bool) {
	s.values.Range(func(key, _ any) bool {
		return f(key.(V))
	})
}

func (s *syncMapSet[V]) Size() int {
	return int(s.size.Load())
}
