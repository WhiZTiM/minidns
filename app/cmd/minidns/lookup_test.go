package main

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/netip"
	"testing"
)

type fakeResolver struct {
	hostname string
	addrs    []netip.Addr
	err      error
}

func (f *fakeResolver) Lookup(_ context.Context, hostname string) ([]netip.Addr, error) {
	f.hostname = hostname
	return f.addrs, f.err
}

func TestLookupPrintsAddresses(t *testing.T) {
	r := &fakeResolver{addrs: []netip.Addr{
		netip.MustParseAddr("192.0.2.1"),
		netip.MustParseAddr("2001:db8::1"),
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
	if got, want := out.String(), "192.0.2.1\n2001:db8::1\n"; got != want {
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
