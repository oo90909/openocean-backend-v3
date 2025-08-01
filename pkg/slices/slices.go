package slices

func Every[S ~[]E, E any](s S, predicate func(i int, e E) bool) bool {
	for i, e := range s {
		if !predicate(i, e) {
			return false
		}
	}
	return true
}

func Some[S ~[]E, E any](s S, predicate func(i int, e E) bool) bool {
	for i, e := range s {
		if predicate(i, e) {
			return true
		}
	}
	return false
}

func Flat[S ~[][]E, E any](s S) []E {
	var size int
	for _, e := range s {
		size += len(e)
	}
	result := make([]E, 0, size)
	for _, e := range s {
		result = append(result, e...)
	}
	return result
}

func Count[S ~[]E, E any](s S, predicate func(i int, e E) bool) (count int) {
	for i, e := range s {
		if predicate(i, e) {
			count++
		}
	}
	return
}

func Map[S ~[]E, T []F, E, F any](s S, mapper func(i int, e E) F) T {
	t := make(T, len(s))
	for i, v := range s {
		t[i] = mapper(i, v)
	}
	return t
}
