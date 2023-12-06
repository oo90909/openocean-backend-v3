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
