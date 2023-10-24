package set

import "sync"

type syncMapSet[V comparable] struct {
	values sync.Map
}

func NewSyncMapSet[V comparable]() Set[V] {
	return &syncMapSet[V]{}
}

func (s *syncMapSet[V]) Add(value V) bool {
	_, loaded := s.values.LoadOrStore(value, v)
	return !loaded
}

func (s *syncMapSet[V]) Remove(value V) bool {
	_, loaded := s.values.LoadAndDelete(value)
	return loaded
}

func (s *syncMapSet[V]) Has(value V) bool {
	_, ok := s.values.Load(value)
	return ok
}

func (s *syncMapSet[V]) Clear() {
	panic("not implemented")
}
