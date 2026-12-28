package main

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/netip"
	"testing"

	"github.com/WhiZTiM/minidns/app/internal/resolver"
)

type fakeResolver struct {
	hostname string
	result   *resolver.Result
	err      error
}

func (f *fakeResolver) Lookup(_ context.Context, hostname string) (*resolver.Result, error) {
	f.hostname = hostname
	return f.result, f.err
}

func TestLookupPrintsResult(t *testing.T) {
	r := &fakeResolver{result: &resolver.Result{
		CNAMEs: []string{"target.example.com.", "\x1b[2J.example.com."},
		Addrs: []netip.Addr{
			netip.MustParseAddr("192.0.2.1"),
			netip.MustParseAddr("2001:db8::1"),
		},
	}}
	var out bytes.Buffer
	cmd := newRootCmd(r)
	cmd.SetOut(&out)
	cmd.SetArgs([]string{"lookup", "example.com"})
	if err := cmd.Execute(); err != nil {
		t.Fatal(err)
	}
	if r.hostname != "example.com" {
		t.Errorf("looked up %q, want example.com", r.hostname)
	}
	want := `CNAME target.example.com.
CNAME \x1b[2J.example.com.
A     192.0.2.1
AAAA  2001:db8::1
`
	if got := out.String(); got != want {
		t.Errorf("output = %q, want %q", got, want)
	}
}

func TestLookupErrors(t *testing.T) {
	for name, args := range map[string][]string{
		"missing name":     {"lookup"},
		"too many names":   {"lookup", "example.com", "example.org"},
		"resolver failure": {"lookup", "example.com"},
	} {
		t.Run(name, func(t *testing.T) {
			cmd := newRootCmd(&fakeResolver{err: errors.New("failed")})
			cmd.SetOut(io.Discard)
			cmd.SetErr(io.Discard)
			cmd.SetArgs(args)
			if err := cmd.Execute(); err == nil {
				t.Error("expected an error")
			}
		})
	}
}
