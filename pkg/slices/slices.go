package slices

func Every[S ~[]E, E any](s S, predicate func(e E) bool) bool {
	for _, e := range s {
		if !predicate(e) {
			return false
		}
	}
	return true
}

func Some[S ~[]E, E any](s S, predicate func(e E) bool) bool {
	for _, e := range s {
		if predicate(e) {
			return true
		}
	}
	return false
}
