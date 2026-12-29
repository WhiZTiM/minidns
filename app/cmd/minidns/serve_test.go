package main

import (
	"bytes"
	"net"
	"strings"
	"testing"
)

// Every case fails to start, and the error shows which address the command chose. The addresses are in use, so
// nothing is served.
func TestServeErrors(t *testing.T) {
	// If this fails, another process has the port, which serves the test just as well.
	if ln, err := net.Listen("tcp", devHTTPAddr); err == nil {
		defer ln.Close()
	}
	busy, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer busy.Close()
	busyAddr := busy.Addr().String()

	for name, tt := range map[string]struct {
		args []string
		want string
	}{
		"no listeners":        {[]string{"serve"}, "--http-listener"},
		"only cluster":        {[]string{"serve", "--cluster-listener", busyAddr}, "--http-listener"},
		"dev default":         {[]string{"serve", "--dev"}, devHTTPAddr},
		"dev with http":       {[]string{"serve", "--dev", "--http-listener", busyAddr}, busyAddr},
		"dev with https":      {[]string{"serve", "--dev", "--https-listener", busyAddr}, busyAddr},
		"unexpected argument": {[]string{"serve", "example.com"}, "example.com"},
	} {
		t.Run(name, func(t *testing.T) {
			cmd := newRootCmd()
			cmd.SetArgs(tt.args)
			cmd.SetErr(&bytes.Buffer{})
			if err := cmd.Execute(); err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("error = %v, want one that contains %q", err, tt.want)
			}
		})
	}
}
