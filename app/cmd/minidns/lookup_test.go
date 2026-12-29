package main

import (
	"bytes"
	"net/netip"
	"testing"

	"github.com/WhiZTiM/minidns/app/internal/resolver"
)

func TestPrintResult(t *testing.T) {
	var out bytes.Buffer
	printResult(&out, &resolver.Result{
		CNAMEs: []string{"target.example.com.", "\x1b[2J.example.com."},
		Addrs: []netip.Addr{
			netip.MustParseAddr("192.0.2.1"),
			netip.MustParseAddr("2001:db8::1"),
		},
	})
	want := `CNAME target.example.com.
CNAME \x1b[2J.example.com.
A     192.0.2.1
AAAA  2001:db8::1
`
	if got := out.String(); got != want {
		t.Errorf("output = %q, want %q", got, want)
	}
}

// These all fail before any query is sent.
func TestLookupErrors(t *testing.T) {
	for name, args := range map[string][]string{
		"missing name":   {"lookup"},
		"too many names": {"lookup", "example.com", "example.org"},
		"invalid name":   {"lookup", "a..example.com"},
	} {
		t.Run(name, func(t *testing.T) {
			cmd := newRootCmd()
			cmd.SetArgs(args)
			if err := cmd.Execute(); err == nil {
				t.Error("expected an error")
			}
		})
	}
}
