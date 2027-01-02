package device

// Find returns the first item the predicate accepts, and whether there was
// one. A table lookup that reads "the row that matches" is one call, so a
// backend's own tables need no hand-written loop each.
func Find[T any](items []T, match func(T) bool) (T, bool) {
	for _, it := range items {
		if match(it) {
			return it, true
		}
	}
	var none T
	return none, false
}

// Where returns the items the predicate accepts, in their table order.
func Where[T any](items []T, keep func(T) bool) []T {
	out := make([]T, 0, len(items))
	for _, it := range items {
		if keep(it) {
			out = append(out, it)
		}
	}
	return out
}
