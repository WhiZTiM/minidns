package blocklist

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"hash/crc32"
	"io"
	"maps"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/WhiZTiM/minidns/app/pkg/hashing"
)

var testSeed = [16]byte([]byte("0123456789abcdef"))

// testSubscription returns an ID that holds number, for readable tests.
func testSubscription(number uint16) (id SubscriptionID) {
	binary.BigEndian.PutUint16(id[subscriptionIDSize-2:], number)
	return id
}

func textSource(subscription uint16, list string) ListSource {
	return ListSource{Subscription: testSubscription(subscription), Open: func() (io.ReadCloser, error) {
		return io.NopCloser(strings.NewReader(list)), nil
	}}
}

// nameKey is what an entry stands for, apart from its lists.
type nameKey struct {
	hash              uint64
	includeSubdomains bool
}

func keyOf(name string) nameKey {
	parent, includeSubdomains := strings.CutPrefix(name, "*.")
	return nameKey{hashing.SipHash24(testSeed, parent), includeSubdomains}
}

// decodeCompiled checks all of a compiled file, and returns the [testSubscription] numbers of each name. It
// shares no code with the writer.
func decodeCompiled(t *testing.T, data []byte) map[nameKey][]uint16 {
	t.Helper()
	r, err := newBdbReader(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	u32 := func(offset uint32) uint32 { return binary.BigEndian.Uint32(data[offset:]) }

	index := r.header.bucketIndexOffset
	checksum := index + 65537*4
	if got := crc32.ChecksumIEEE(data[64:checksum]); got != u32(checksum) {
		t.Fatal("wrong body checksum")
	}
	if u32(index) != checksum+4 || u32(index+65536*4) != uint32(len(data)) {
		t.Fatal("the buckets do not span the rest of the file")
	}

	names := map[nameKey][]uint16{}
	entries := 0
	for bucket := range uint32(65536) {
		start, end := u32(index+bucket*4), u32(index+bucket*4+4)
		if start == end {
			continue
		}
		content := data[start : end-4]
		if len(content) == 0 || len(content)%8 != 0 {
			t.Fatalf("bucket %d has %d bytes of entries", bucket, len(content))
		}
		numbered := append(binary.BigEndian.AppendUint32(nil, bucket), content...)
		if crc32.ChecksumIEEE(numbered) != u32(end-4) {
			t.Fatalf("wrong checksum of bucket %d", bucket)
		}
		previous := uint64(0)
		for i := 0; i < len(content); i += 8 {
			entry := binary.BigEndian.Uint64(content[i:])
			if i > 0 && entry <= previous {
				t.Fatalf("bucket %d is not sorted", bucket)
			}
			previous = entry
			entries++
			key := nameKey{uint64(bucket)<<48 | entry>>16, entry&0x8000 != 0}
			for _, list := range r.bodyBase.uniqueSetList[entry&0x7fff] {
				id := r.bodyBase.subscriptionList[list]
				names[key] = append(names[key], binary.BigEndian.Uint16(id[subscriptionIDSize-2:]))
			}
			if !r.bodyBase.bloomFilter.TestHash(key.hash) {
				t.Fatal("a name is missing from the filter")
			}
		}
	}
	if entries != int(r.header.entryCount) {
		t.Errorf("found %d entries, but the header says %d", entries, r.header.entryCount)
	}
	return names
}

func compileForTest(t *testing.T, sources []ListSource, options CompileOptions) ([]byte, CompileResult) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "block.db")
	result, err := compile(t.Context(), path, dbKindBlocklist, testSeed, sources, options)
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if result.FileSize != int64(len(data)) {
		t.Errorf("the result says %d bytes, but the file has %d", result.FileSize, len(data))
	}
	requireFiles(t, filepath.Dir(path), "block.db")
	return data, result
}

func requireFiles(t *testing.T, dir string, want ...string) {
	t.Helper()
	files, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, file := range files {
		got = append(got, file.Name())
	}
	if !slices.Equal(got, want) {
		t.Errorf("directory has %v, want %v", got, want)
	}
}

func TestCompileCombinesLists(t *testing.T) {
	data, result := compileForTest(t, []ListSource{
		textSource(100, "a.example.com\nb.example.com\na.example.com\n"),
		textSource(200, "0.0.0.0 a.example.com\n||a.example.com^\n||c.example.com^\n"),
	}, CompileOptions{})

	want := map[nameKey][]uint16{
		keyOf("a.example.com"):   {100, 200},
		keyOf("*.a.example.com"): {200},
		keyOf("b.example.com"):   {100},
		keyOf("*.c.example.com"): {200},
	}
	if got := decodeCompiled(t, data); !maps.EqualFunc(got, want, slices.Equal[[]uint16]) {
		t.Errorf("got %v, want %v", got, want)
	}
	if result.Names != 3 || result.Entries != 4 || result.Sets != 3 || result.SpillSize != 0 {
		t.Errorf("unexpected result: %+v", result)
	}
	if first := result.Lists[0]; first.Names != 3 || first.Duplicates != 1 {
		t.Errorf("unexpected statistics: %+v", first)
	}
}

func TestCompileWithoutNames(t *testing.T) {
	for _, sources := range [][]ListSource{nil, {textSource(1, "")}, {textSource(1, "# nothing")}} {
		data, _ := compileForTest(t, sources, CompileOptions{})
		if got := decodeCompiled(t, data); len(got) != 0 {
			t.Errorf("got names %v from empty lists", got)
		}
	}
}

func TestCompileReadsGzip(t *testing.T) {
	var compressed bytes.Buffer
	w := gzip.NewWriter(&compressed)
	io.WriteString(w, "a.example.com\n")
	w.Close()

	data, _ := compileForTest(t, []ListSource{textSource(1, compressed.String())}, CompileOptions{})
	if got := decodeCompiled(t, data); len(got[keyOf("a.example.com")]) != 1 {
		t.Errorf("got %v", got)
	}
}

// Enough names for several runs with the smallest buffer, and overlapping lists.
func TestCompileIsTheSameWithAnyBuffer(t *testing.T) {
	random := rand.New(rand.NewPCG(1, 2))
	want := map[nameKey][]uint16{}
	var sources []ListSource
	for subscription := range uint16(6) {
		var list strings.Builder
		for range 50_000 {
			name := fmt.Sprintf("host-%d.example.com", random.IntN(120_000))
			rule := name
			if random.IntN(4) == 0 {
				name, rule = "*."+name, "||"+name+"^"
			}
			list.WriteString(rule + "\n")
			if key := keyOf(name); !slices.Contains(want[key], subscription) {
				want[key] = append(want[key], subscription)
			}
		}
		sources = append(sources, textSource(subscription, list.String()))
	}

	inMemory, result := compileForTest(t, sources, CompileOptions{BufferSize: 32 << 20})
	if result.SpillSize != 0 {
		t.Errorf("wrote %d temporary bytes with a large buffer", result.SpillSize)
	}
	if got := decodeCompiled(t, inMemory); !maps.EqualFunc(got, want, slices.Equal[[]uint16]) {
		t.Error("the compiled names differ from the lists")
	}

	tempDir := t.TempDir()
	spilled, result := compileForTest(t, sources, CompileOptions{TempDir: tempDir})
	if result.SpillSize == 0 {
		t.Error("the default buffer did not need a temporary file")
	}
	if !bytes.Equal(spilled, inMemory) {
		t.Error("the file depends on the buffer size")
	}
	requireFiles(t, tempDir)
}

func TestCompileRepeatedNameStaysInMemory(t *testing.T) {
	list := strings.Repeat("a.example.com\n", 500_000)
	_, result := compileForTest(t, []ListSource{textSource(1, list)}, CompileOptions{BufferSize: 1})
	if result.SpillSize != 0 || result.Entries != 1 || result.Lists[0].Duplicates != 499_999 {
		t.Errorf("unexpected result: %+v", result)
	}
}

func TestCompileFailureKeepsOldFile(t *testing.T) {
	var truncated bytes.Buffer
	w := gzip.NewWriter(&truncated)
	io.WriteString(w, strings.Repeat("a.example.com\n", 1000))
	w.Close()
	truncated.Truncate(truncated.Len() - 10)
	errOpen := errors.New("cannot open")
	cancelled, cancel := context.WithCancel(t.Context())
	cancel()

	for name, tc := range map[string]struct {
		ctx     context.Context
		source  ListSource
		options CompileOptions
		want    string
	}{
		"open fails":     {source: ListSource{Open: func() (io.ReadCloser, error) { return nil, errOpen }}, want: "cannot open"},
		"truncated gzip": {source: textSource(1, truncated.String()), want: "truncated"},
		"large list":     {source: textSource(1, "a.example.com\nb.example.com"), options: CompileOptions{MaxListSize: 20}, want: "larger than 20 bytes"},
		"many names":     {source: textSource(1, "a.example.com\nb.example.com"), options: CompileOptions{MaxNames: 1}, want: "more than 1 names"},
		"cancelled":      {ctx: cancelled, source: textSource(1, "a.example.com"), want: "canceled"},
	} {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "block.db")
			if err := os.WriteFile(path, []byte("old"), 0o600); err != nil {
				t.Fatal(err)
			}
			if tc.ctx == nil {
				tc.ctx = t.Context()
			}
			_, err := CompileBlocklist(tc.ctx, path, []ListSource{textSource(0, "ok.example.com"), tc.source}, tc.options)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("got error %v, want one containing %q", err, tc.want)
			}
			if data, _ := os.ReadFile(path); string(data) != "old" {
				t.Error("the old file changed")
			}
			requireFiles(t, filepath.Dir(path), "block.db")
		})
	}
}

func TestCompileAcceptsListAtSizeLimit(t *testing.T) {
	list := "a.example.com"
	compileForTest(t, []ListSource{textSource(1, list)}, CompileOptions{MaxListSize: int64(len(list))})
}

// With no room for sets, names on several lists must get one entry for each list.
func TestWriterWithoutRoomForSets(t *testing.T) {
	for _, maxBytes := range []int{0, 100, maxSetTableBytes} {
		sorter := newRecordSorter(100, t.TempDir())
		defer sorter.close()
		want := map[nameKey][]uint16{}
		for i := range 300 {
			key := keyOf(fmt.Sprintf("host-%d.example.com", i))
			for list := range uint16(3) {
				if i>>list&1 == 0 {
					continue
				}
				if err := sorter.add(record{key.hash, list}); err != nil {
					t.Fatal(err)
				}
				want[key] = append(want[key], list+10)
			}
		}
		if err := sorter.finish(); err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(t.TempDir(), "block.db")
		subscriptions := []SubscriptionID{testSubscription(10), testSubscription(11), testSubscription(12)}
		writer := bdbWriter{seed: testSeed, kind: dbKindBlocklist, subscriptions: subscriptions,
			sorter: sorter, sets: newUniqueSets(3, maxBytes)}
		if err := replaceFile(path, func(f *os.File) error { return writer.write(t.Context(), f) }); err != nil {
			t.Fatal(err)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if got := decodeCompiled(t, data); !maps.EqualFunc(got, want, slices.Equal[[]uint16]) {
			t.Errorf("with %d bytes for sets, the names differ", maxBytes)
		}
	}
}

func TestUniqueSetsStopAtTheLastNumber(t *testing.T) {
	sets := newUniqueSets(300, 1<<30)
	added := 0
	for a := range uint16(300) {
		for b := a + 1; b < 300; b++ {
			if sets.add([]uint16{a, b}) {
				added++
			}
		}
	}
	if added != 32768-300 || sets.count() != 32768 {
		t.Errorf("added %d sets, for a count of %d", added, sets.count())
	}
	if number, found := sets.find([]uint16{0, 1}); !found || number != 300 {
		t.Errorf("got set %d, %t; want 300", number, found)
	}
}

// BenchmarkCompile compiles 2.3 million lines, a sixth of them repeated on another list.
func BenchmarkCompile(b *testing.B) {
	var sources []ListSource
	for i := range 5 {
		var list bytes.Buffer
		for n := range 460_000 {
			if n%6 == 0 {
				fmt.Fprintf(&list, "shared-%d.example.com\n", n+i%2)
			} else {
				fmt.Fprintf(&list, "host-%d-%d.example.com\n", i, n)
			}
		}
		sources = append(sources, textSource(uint16(i), list.String()))
	}
	for _, size := range []int{1, 8, 32, 64} {
		b.Run(fmt.Sprintf("buffer=%dMiB", size), func(b *testing.B) {
			b.ReportAllocs()
			var result CompileResult
			for b.Loop() {
				var err error
				result, err = CompileBlocklist(b.Context(), filepath.Join(b.TempDir(), "block.db"), sources, CompileOptions{BufferSize: size << 20})
				if err != nil {
					b.Fatal(err)
				}
			}
			b.ReportMetric(float64(result.SpillSize)/1e6, "spillMB")
			b.ReportMetric(float64(result.FileSize)/1e6, "fileMB")
		})
	}
}
