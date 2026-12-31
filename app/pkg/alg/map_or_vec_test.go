package alg

import (
	"fmt"
	"math/rand/v2"
	"testing"
)

func TestMapOrVecContains(t *testing.T) {
	testContains(t, "uint16", func(i int) uint16 { return uint16(i) })
	testContains(t, "uint64", func(i int) uint64 { return uint64(i) })
	testContains(t, "string", func(i int) string { return fmt.Sprintf("host-%d.example.com", i) })
	testContains(t, "struct", func(i int) struct{ a, b int } { return struct{ a, b int }{i, -i} })
}

// testContains checks sizes on both sides of the limit, and that each uses the intended storage.
func testContains[T comparable](t *testing.T, typeName string, item func(int) T) {
	limit := maxVecLen[T]()
	for _, size := range []int{0, 1, limit, limit + 1, limit * 10} {
		t.Run(fmt.Sprintf("%s/%d", typeName, size), func(t *testing.T) {
			var items []T
			for i := range size {
				items = append(items, item(i))
			}
			set := NewMapOrVec(items)
			for i := range size {
				if !set.Contains(item(i)) {
					t.Errorf("item %d is missing", i)
				}
			}
			for i := size; i < size+10; i++ {
				if set.Contains(item(i)) {
					t.Errorf("item %d was found but not added", i)
				}
			}
			if usesMap := set.mp != nil; usesMap != (size > limit) {
				t.Errorf("uses a map: %t, with a limit of %d", usesMap, limit)
			}
		})
	}
}

func TestMapOrVecIgnoresDuplicates(t *testing.T) {
	items := make([]string, 1000)
	for i := range items {
		items[i] = []string{"a.example.com", "b.example.com"}[i%2]
	}
	set := NewMapOrVec(items)
	if set.mp != nil || len(set.vc) != 2 {
		t.Errorf("got %d items in the slice, map %v; want 2 items and no map", len(set.vc), set.mp)
	}
	if !set.Contains("a.example.com") || !set.Contains("b.example.com") || set.Contains("c.example.com") {
		t.Error("wrong contents after removing duplicates")
	}
}

func TestMapOrVecCopiesItems(t *testing.T) {
	items := []int{1, 2}
	set := NewMapOrVec(items)
	items[0] = 3
	if !set.Contains(1) || set.Contains(3) {
		t.Error("changing the input changed the set")
	}
}

var benchmarkFound int

// BenchmarkContains compares a list with a map at each size, to choose the limits in maxVecLen.
func BenchmarkContains(b *testing.B) {
	benchmarkContains(b, "uint16", func(i int) uint16 { return uint16(i * 31) })
	benchmarkContains(b, "uint32", func(i int) uint32 { return uint32(i) * 2654435761 })
	benchmarkContains(b, "uint64", func(i int) uint64 { return uint64(i) * 11400714819323198485 })
	benchmarkContains(b, "16bytes", func(i int) [16]byte { return [16]byte{0: 0x20, 1: 0x01, 14: byte(i >> 8), 15: byte(i)} })
	// Same length and a shared prefix: the slowest realistic strings to tell apart.
	benchmarkContains(b, "string", func(i int) string { return fmt.Sprintf("host-%04d.example.com", i) })
}

func benchmarkContains[T comparable](b *testing.B, typeName string, item func(int) T) {
	for _, size := range []int{4, 8, 12, 16, 24, 32, 48, 64, 96, 128} {
		vec := &MapOrVec[T]{}
		mapped := &MapOrVec[T]{mp: map[T]struct{}{}}
		for i := range size {
			vec.vc = append(vec.vc, item(i))
			mapped.mp[item(i)] = struct{}{}
		}
		// Half of the lookups are for items that are present, in random order.
		random := rand.New(rand.NewPCG(1, 2))
		queries := make([]T, 1<<14)
		for i := range queries {
			queries[i] = item(random.IntN(size * 2))
		}
		for _, kind := range []struct {
			name string
			set  *MapOrVec[T]
		}{{"vec", vec}, {"map", mapped}} {
			b.Run(fmt.Sprintf("%s/%d/%s", typeName, size, kind.name), func(b *testing.B) {
				found := 0
				for i := range b.N {
					if kind.set.Contains(queries[i&(len(queries)-1)]) {
						found++
					}
				}
				benchmarkFound += found
			})
		}
	}
}
