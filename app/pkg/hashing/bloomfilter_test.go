package hashing

import (
	"bytes"
	"fmt"
	"testing"
)

var testBloomSeed = []byte{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16}

func newEmptyBloomFilter(t *testing.T, expectedEntries uint32) *BloomFilter {
	t.Helper()
	f, err := NewBloomFilter(testBloomSeed, expectedEntries)
	if err != nil {
		t.Fatal(err)
	}
	return f
}

func newTestBloomFilter(t *testing.T, entries int) *BloomFilter {
	t.Helper()
	f := newEmptyBloomFilter(t, uint32(entries))
	for i := range entries {
		f.Add(fmt.Sprintf("listed-%d.example.com", i))
	}
	return f
}

func TestBloomFilterFindsEveryAddedName(t *testing.T) {
	const entries = 100_000
	f := newTestBloomFilter(t, entries)
	for i := range entries {
		if name := fmt.Sprintf("listed-%d.example.com", i); !f.Test(name) {
			t.Fatalf("%s was added but not found", name)
		}
	}
}

func TestBloomFilterFalsePositiveRate(t *testing.T) {
	const entries, queries = 100_000, 200_000
	f := newTestBloomFilter(t, entries)
	found := 0
	for i := range queries {
		if f.Test(fmt.Sprintf("unlisted-%d.example.com", i)) {
			found++
		}
	}
	rate := float64(found) / queries
	t.Logf("false positive rate: %.3f%%", rate*100)
	if rate > 0.01 {
		t.Errorf("false positive rate is %.3f%%, want at most 1%%", rate*100)
	}
}

func TestEmptyBloomFilterFindsNothing(t *testing.T) {
	f := newEmptyBloomFilter(t, 0)
	for _, name := range []string{"", "example.com"} {
		if f.Test(name) {
			t.Errorf("empty filter found %q", name)
		}
	}
}

func TestBloomFilterSize(t *testing.T) {
	for _, tc := range []struct {
		entries uint32
		want    int
	}{
		{0, 1 << 10},
		{819, 1 << 10},
		{820, 1 << 11},
		{100_000, 1 << 17},
		{2_000_000, 1 << 22},
	} {
		if got := len(newEmptyBloomFilter(t, tc.entries).Bytes()); got != tc.want {
			t.Errorf("%d entries: got %d bytes, want %d", tc.entries, got, tc.want)
		}
	}
}

func TestBloomFilterRoundTrip(t *testing.T) {
	const entries = 1000
	original := newTestBloomFilter(t, entries)
	loaded, err := LoadBloomFilter(testBloomSeed, bytes.Clone(original.Bytes()))
	if err != nil {
		t.Fatal(err)
	}
	for i := range entries {
		if name := fmt.Sprintf("listed-%d.example.com", i); !loaded.Test(name) {
			t.Fatalf("%s is missing after loading", name)
		}
	}
	if !bytes.Equal(loaded.Bytes(), original.Bytes()) {
		t.Error("the loaded filter serializes differently")
	}
}

func TestLoadBloomFilterRejectsInvalidSizes(t *testing.T) {
	for _, size := range []int{0, 1, 512, 1023, 1025, 3 << 10} {
		if _, err := LoadBloomFilter(testBloomSeed, make([]byte, size)); err == nil {
			t.Errorf("accepted %d bytes", size)
		}
	}
}

func TestBloomFilterRejectsInvalidSeeds(t *testing.T) {
	for _, size := range []int{0, 15, 17, 32} {
		seed := make([]byte, size)
		if _, err := NewBloomFilter(seed, 100); err == nil {
			t.Errorf("NewBloomFilter accepted a seed of %d bytes", size)
		}
		if _, err := LoadBloomFilter(seed, make([]byte, 1024)); err == nil {
			t.Errorf("LoadBloomFilter accepted a seed of %d bytes", size)
		}
	}
}
