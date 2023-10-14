package set

var v struct{}

type mapSet[V comparable] struct {
	values map[V]struct{}
}

func NewMapSet[V comparable]() Set[V] {
	return &mapSet[V]{values: make(map[V]struct{})}
}

func (s *mapSet[V]) Add(value V) bool {
	if _, ok := s.values[value]; ok {
		return false
	}
	s.values[value] = v
	return true
}

func (s *mapSet[V]) Remove(value V) bool {
	if _, ok := s.values[value]; ok {
		delete(s.values, value)
		return true
	}
	return false
}

func (s *mapSet[V]) Has(value V) bool {
	_, ok := s.values[value]
	return ok
}

func (s *mapSet[V]) Clear() {
	s.values = make(map[V]struct{})
}
