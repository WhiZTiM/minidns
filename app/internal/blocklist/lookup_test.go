package blocklist

import (
	"bytes"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

func openForTest(t *testing.T, data []byte) *bdbReader {
	t.Helper()
	r, err := newBdbReader(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestLookup(t *testing.T) {
	data, _ := compileForTest(t, []ListSource{
		textSource(10, "exact.example.com\nboth.example.com\nshared.example.com"),
		textSource(20, "||tree.example.com^\n||both.example.com^\nshared.example.com\n||example.net^"),
		textSource(30, "||deep.tree.example.com^"),
	}, CompileOptions{})
	r := openForTest(t, data)
	only := func(wanted uint16) func(uint16) bool {
		return func(subscription uint16) bool { return subscription == wanted }
	}

	for _, tc := range []struct {
		name    string
		applies func(uint16) bool
		want    blocklistLookupResult // no name if not found
	}{
		{"exact.example.com", nil, blocklistLookupResult{"exact.example.com", BlockRuleExact, 10}},
		{"Exact.EXAMPLE.com.", nil, blocklistLookupResult{"exact.example.com", BlockRuleExact, 10}},
		{"www.exact.example.com", nil, blocklistLookupResult{}},
		{"tree.example.com", nil, blocklistLookupResult{"tree.example.com", BlockRuleAllSubdomains, 20}},
		{"a.b.tree.example.com", nil, blocklistLookupResult{"tree.example.com", BlockRuleAllSubdomains, 20}},
		{"a.deep.tree.example.com", nil, blocklistLookupResult{"deep.tree.example.com", BlockRuleAllSubdomains, 30}},
		{"notexample.net", nil, blocklistLookupResult{}},
		{"example.com", nil, blocklistLookupResult{}},
		{"com", nil, blocklistLookupResult{}},
		{"", nil, blocklistLookupResult{}},
		{".", nil, blocklistLookupResult{}},
		// Lists that do not apply are passed over, for another entry, another list or a parent.
		{"both.example.com", only(20), blocklistLookupResult{"both.example.com", BlockRuleAllSubdomains, 20}},
		{"shared.example.com", only(20), blocklistLookupResult{"shared.example.com", BlockRuleExact, 20}},
		{"a.deep.tree.example.com", only(20), blocklistLookupResult{"tree.example.com", BlockRuleAllSubdomains, 20}},
		{"exact.example.com", only(20), blocklistLookupResult{}},
	} {
		got, found, err := r.lookup(tc.name, tc.applies)
		if err != nil || got != tc.want || found != (tc.want.name != "") {
			t.Errorf("%q: got %+v, %t, %v; want %+v", tc.name, got, found, err, tc.want)
		}
	}
}

// Compares lookups with a plain search of the lists, from several goroutines at once.
func TestLookupMatchesLists(t *testing.T) {
	random := rand.New(rand.NewPCG(3, 4))
	randomName := func(random *rand.Rand) string {
		labels := make([]string, 1+random.IntN(4))
		for i := range labels {
			labels[i] = string(rune('a' + random.IntN(12)))
		}
		return strings.Join(labels, ".") + ".example.com"
	}
	listed := map[string]map[uint16]bool{} // "*." before those with subdomains
	var sources []ListSource
	for subscription := range uint16(4) {
		var list strings.Builder
		for range 2000 {
			name := randomName(random)
			key := name
			if random.IntN(3) == 0 {
				key = "*." + name
				name = "||" + name + "^"
			}
			list.WriteString(name + "\n")
			if listed[key] == nil {
				listed[key] = map[uint16]bool{}
			}
			listed[key][subscription] = true
		}
		sources = append(sources, textSource(subscription, list.String()))
	}
	data, _ := compileForTest(t, sources, CompileOptions{})
	r := openForTest(t, data)

	isListed := func(name string, subscription uint16) bool {
		if listed[name][subscription] {
			return true
		}
		for parent := name; parent != ""; _, parent, _ = strings.Cut(parent, ".") {
			if listed["*."+parent][subscription] {
				return true
			}
		}
		return false
	}
	var wg sync.WaitGroup
	for worker := range uint64(4) {
		wg.Go(func() {
			random := rand.New(rand.NewPCG(5, worker))
			for range 10_000 {
				name, wanted := randomName(random), uint16(random.IntN(4))
				_, found, err := r.lookup(name, func(subscription uint16) bool { return subscription == wanted })
				if want := isListed(name, wanted); err != nil || found != want {
					t.Errorf("%s on list %d: got %t, %v; want %t", name, wanted, found, err, want)
					return
				}
			}
		})
	}
	wg.Wait()
}

func TestLookupReportsDamagedBucket(t *testing.T) {
	data, _ := compileForTest(t, []ListSource{textSource(1, "a.example.com\n||example.com^")}, CompileOptions{})
	r := openForTest(t, data)
	bucket := keyOf("a.example.com").hash >> 48
	data[r.bodyBase.bucketIndex[bucket]] ^= 1 // The reader uses the same bytes.

	// The parent is in another bucket, and still counts.
	if got, found, err := r.lookup("a.example.com", nil); !found || err != nil || got.name != "example.com" {
		t.Errorf("got %+v, %t, %v; want the parent", got, found, err)
	}
	noLists := func(uint16) bool { return false }
	if _, found, err := r.lookup("a.example.com", noLists); found || err == nil {
		t.Errorf("got %t, %v; want an error", found, err)
	}
}

func TestBdbReaderRejectsDamagedFile(t *testing.T) {
	data, _ := compileForTest(t, []ListSource{textSource(1, "a.example.com")}, CompileOptions{})
	for name, size := range map[string]int{"header": 30, "body": 5000, "last bucket": len(data) - 1} {
		if _, err := newBdbReader(bytes.NewReader(data[:size])); err == nil {
			t.Errorf("accepted a file cut off in the %s", name)
		}
	}
	for _, offset := range []int{30, 70, 500, 100_000} {
		damaged := bytes.Clone(data)
		damaged[offset] ^= 1
		if _, err := newBdbReader(bytes.NewReader(damaged)); err == nil {
			t.Errorf("accepted a file with a wrong byte at %d", offset)
		}
	}
}

// BenchmarkLookup uses a million names. The names looked up have one label more than the listed ones.
func BenchmarkLookup(b *testing.B) {
	var list strings.Builder
	for i := range 1_000_000 {
		fmt.Fprintf(&list, "||host-%d.example.com^\n", i)
	}
	path := filepath.Join(b.TempDir(), "block.db")
	if _, err := CompileBlocklist(b.Context(), path, []ListSource{textSource(1, list.String())}, CompileOptions{}); err != nil {
		b.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		b.Fatal(err)
	}
	file, err := os.Open(path)
	if err != nil {
		b.Fatal(err)
	}
	defer file.Close()
	fromFile, err := newBdbReader(file)
	if err != nil {
		b.Fatal(err)
	}
	inMemory, err := newBdbReader(bytes.NewReader(data))
	if err != nil {
		b.Fatal(err)
	}

	listed, absent := make([]string, 1<<16), make([]string, 1<<16)
	for i := range listed {
		listed[i] = fmt.Sprintf("www.host-%d.example.com", rand.IntN(1_000_000))
		absent[i] = fmt.Sprintf("www.other-%d.example.com", i)
	}
	for _, storage := range []struct {
		name   string
		reader *bdbReader
	}{{"memory", inMemory}, {"file", fromFile}} {
		for _, queries := range []struct {
			name   string
			names  []string
			listed bool
		}{{"listed", listed, true}, {"absent", absent, false}} {
			b.Run(storage.name+"/"+queries.name, func(b *testing.B) {
				b.ReportAllocs()
				for i := range b.N {
					_, found, err := storage.reader.lookup(queries.names[i&(1<<16-1)], nil)
					if err != nil || found != queries.listed {
						b.Fatalf("got %t, %v", found, err)
					}
				}
			})
		}
	}
}
