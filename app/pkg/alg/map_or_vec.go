package alg

import (
	"reflect"
	"slices"
)

// MapOrVec is a read-only set. It keeps a few items in a slice, which is faster to scan than a map is
// to look up, and more items in a map. It is safe for concurrent use.
type MapOrVec[T comparable] struct {
	mp map[T]struct{} // nil when the items are in vc
	vc []T
}

// NewMapOrVec returns a set of items, ignoring duplicates. It copies items, so the caller may change
// the slice afterwards.
func NewMapOrVec[T comparable](items []T) *MapOrVec[T] {
	limit := maxVecLen[T]()
	if len(items) <= limit {
		return &MapOrVec[T]{vc: slices.Clone(items)}
	}

	mp := make(map[T]struct{}, len(items))
	for _, item := range items {
		mp[item] = struct{}{}
	}
	if len(mp) > limit {
		return &MapOrVec[T]{mp: mp}
	}

	// Without the duplicates, the items are few enough for a slice.
	vc := make([]T, 0, len(mp))
	for item := range mp {
		vc = append(vc, item)
	}
	return &MapOrVec[T]{vc: vc}
}

// Contains reports whether item is in the set.
func (m *MapOrVec[T]) Contains(item T) bool {
	if m.mp != nil {
		_, found := m.mp[item]
		return found
	}
	return slices.Contains(m.vc, item)
}

// maxVecLen returns the most items of type T to keep in a slice. The limits come from
// BenchmarkContains on an Apple M4 Pro, and are a little below the size where a map becomes faster.
func maxVecLen[T comparable]() int {
	switch reflect.TypeFor[T]().Kind() {
	case reflect.Bool, reflect.Int8, reflect.Uint8, reflect.Int16, reflect.Uint16:
		return 32
	case reflect.Int, reflect.Uint, reflect.Int32, reflect.Uint32, reflect.Int64, reflect.Uint64,
		reflect.Uintptr, reflect.Pointer:
		// Go has faster maps for most of these types, so a map wins sooner.
		return 16
	case reflect.String:
		// Comparing strings follows a pointer for each item of the same length.
		return 4
	default:
		return 8
	}
}
