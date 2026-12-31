package blocklist

import (
	"slices"
	"strings"
	"testing"
)

// parseTestList returns the accepted names, with "*." before those that include subdomains.
func parseTestList(t *testing.T, kind dbKind, list string) ([]string, ListStats) {
	t.Helper()
	var names []string
	var stats ListStats
	parser := listParser{kind: kind, stats: &stats, add: func(name []byte, includeSubdomains bool) error {
		if includeSubdomains {
			names = append(names, "*."+string(name))
		} else {
			names = append(names, string(name))
		}
		return nil
	}}
	if err := parser.parse(t.Context(), strings.NewReader(list)); err != nil {
		t.Fatal(err)
	}
	return names, stats
}

func TestListParserFormats(t *testing.T) {
	longLabel := strings.Repeat("a", 64)
	for _, tc := range []struct {
		name, list string
		kind       dbKind
		want       []string
		wantStats  ListStats
	}{
		{name: "plain names", list: "a.example.com\nb.example.com", want: []string{"a.example.com", "b.example.com"}},
		{name: "hosts file", list: "0.0.0.0 a.example.com b.example.com\r\n::1\tc.example.com\r\n",
			want: []string{"a.example.com", "b.example.com", "c.example.com"}},
		{name: "case and final dot", list: "A.Example.COM.", want: []string{"a.example.com"}},
		{name: "byte order mark", list: "\xef\xbb\xbfa.example.com", want: []string{"a.example.com"}},
		{name: "comments", list: "# x.example.com\n! x.example.com\n; x.example.com\n[Adblock Plus]\n\na.example.com # x.example.com\nb.example.com ## x\n",
			want: []string{"a.example.com", "b.example.com"}},
		{name: "local names", list: "127.0.0.1 localhost\n127.0.0.1 localhost.localdomain\n255.255.255.255 broadcasthost\nfe80::1%lo0 localhost\n0.0.0.0 0.0.0.0"},
		{name: "block rules", list: "||a.example.com^\n||zip^", want: []string{"*.a.example.com", "*.zip"}},
		{name: "allow rule in a blocklist", list: "@@||a.example.com^", wantStats: ListStats{WrongKind: 1}},
		{name: "allow rule", kind: dbKindAllowlist, list: "@@||a.example.com^", want: []string{"*.a.example.com"}},
		{name: "block rule in an allowlist", kind: dbKindAllowlist, list: "||a.example.com^", wantStats: ListStats{WrongKind: 1}},
		{name: "browser rules", list: "||example.com^$script\n||example.com/ads\n/banner/*\n||ads*.example.com^\n*.example.com\nexample.com##.ad\nexample.com#@#.ad",
			wantStats: ListStats{Unsupported: 7}},
		{name: "invalid names", list: "word\na..example.com\n.example.com\n1.2.3.400\nb\xc3\xbc.example.com\n" + longLabel + ".example.com\n" + strings.Repeat("a.", 130) + "com",
			wantStats: ListStats{Invalid: 7}},
		{name: "long line", list: strings.Repeat("x", 200_000) + "\na.example.com", want: []string{"a.example.com"}, wantStats: ListStats{TooLong: 1}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.kind == 0 {
				tc.kind = dbKindBlocklist
			}
			got, stats := parseTestList(t, tc.kind, tc.list)
			if !slices.Equal(got, tc.want) {
				t.Errorf("got %q, want %q", got, tc.want)
			}
			tc.wantStats.Names = len(tc.want)
			if stats != tc.wantStats {
				t.Errorf("got %+v, want %+v", stats, tc.wantStats)
			}
		})
	}
}

func FuzzListParser(f *testing.F) {
	f.Add("0.0.0.0 a.example.com # x\n||b.example.com^\n@@||c.example.com^\nd.example.com##.ad")
	f.Fuzz(func(t *testing.T, list string) {
		names, _ := parseTestList(t, dbKindBlocklist, list)
		for _, name := range names {
			name = strings.TrimPrefix(name, "*.")
			if len(name) == 0 || len(name) > 253 || strings.ToLower(name) != name || strings.HasSuffix(name, ".") {
				t.Errorf("accepted %q", name)
			}
		}
	})
}
