package set

type Set[V any] interface {
	Add(V) bool

	Remove(V) bool

	Has(V) bool

	Clear()
}

var v struct{}
