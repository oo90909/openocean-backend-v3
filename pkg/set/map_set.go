package set

type mapSet[V comparable] struct {
	values map[V]struct{}
	size   int
}

func NewMapSet[V comparable](values ...V) Set[V] {
	s := &mapSet[V]{values: make(map[V]struct{})}
	for _, value := range values {
		s.Add(value)
	}
	return s
}

func (s *mapSet[V]) Add(value V) bool {
	if _, ok := s.values[value]; !ok {
		s.values[value] = v
		s.size++
		return true
	}
	return false
}

func (s *mapSet[V]) Remove(value V) bool {
	if _, ok := s.values[value]; ok {
		delete(s.values, value)
		s.size--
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
	s.size = 0
}

func (s *mapSet[V]) Intersect(other Set[V]) Set[V] {
	intersection := NewMapSet[V]()
	s.Range(func(value V) bool {
		if other.Has(value) {
			intersection.Add(value)
		}
		return true
	})
	return intersection
}

func (s *mapSet[V]) Range(f func(value V) bool) {
	for value := range s.values {
		if !f(value) {
			break
		}
	}
}

func (s *mapSet[V]) Size() int {
	return s.size
}
