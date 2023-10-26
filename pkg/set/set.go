package set

type Set[V any] interface {
	Add(V) bool

	Remove(V) bool

	Has(V) bool

	Clear()

	Intersect(other Set[V]) Set[V]

	Range(func(V) bool)

	Size() int
}

var v struct{}
