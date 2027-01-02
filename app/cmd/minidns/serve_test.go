package main

import (
	"bufio"
	"bytes"
	"context"
	"net"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

// TestMain lets a test run minidns as a process of its own: this program, with MINIDNS_RUN_MAIN set.
func TestMain(m *testing.M) {
	if os.Getenv("MINIDNS_RUN_MAIN") != "" {
		main()
		return
	}
	os.Exit(m.Run())
}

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

	// If a case does start by mistake, it stops at once and fails instead of hanging.
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	for name, tt := range map[string]struct {
		args []string
		want string
	}{
		"no listeners":        {[]string{"serve"}, "--http-listener"},
		"only cluster":        {[]string{"serve", "--cluster-listener", busyAddr}, "--http-listener"},
		"peer without name":   {[]string{"serve", "--cluster-peer", "b=192.0.2.2:8768"}, "no name"},
		"dev default":         {[]string{"serve", "--dev"}, devHTTPAddr},
		"dev with http":       {[]string{"serve", "--dev", "--http-listener", busyAddr}, busyAddr},
		"dev with https":      {[]string{"serve", "--dev", "--https-listener", busyAddr}, busyAddr},
		"unexpected argument": {[]string{"serve", "example.com"}, "example.com"},
	} {
		t.Run(name, func(t *testing.T) {
			cmd := newRootCmd()
			cmd.SetArgs(tt.args)
			cmd.SetErr(&bytes.Buffer{})
			if err := cmd.ExecuteContext(ctx); err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("error = %v, want one that contains %q", err, tt.want)
			}
		})
	}
}

func TestServeClusterListenerIsIgnored(t *testing.T) {
	busy, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer busy.Close()

	// The server starts, then stops at once.
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	var stderr bytes.Buffer
	cmd := newRootCmd()
	cmd.SetArgs([]string{"serve", "--http-listener", "127.0.0.1:0", "--cluster-listener", busy.Addr().String()})
	cmd.SetErr(&stderr)
	if err := cmd.ExecuteContext(ctx); err != nil {
		t.Errorf("the address in use was not ignored: %v", err)
	}
	if !strings.Contains(stderr.String(), "--cluster-listener is ignored") {
		t.Errorf("no warning in %q", stderr.String())
	}
}

// Without protection, the first entry after the reader of the log is gone ends the process with SIGPIPE.
func TestServeOutlivesTheReaderOfItsLog(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, os.Args[0], "serve", "--http-listener", "127.0.0.1:0")
	cmd.Env = append(os.Environ(), "MINIDNS_RUN_MAIN=1")
	stderr, err := cmd.StderrPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	log := bufio.NewScanner(stderr)
	for log.Scan() && !strings.Contains(log.Text(), "listening") {
	}
	stderr.Close()
	if err := cmd.Process.Signal(os.Interrupt); err != nil { // It logs that it shuts down.
		t.Fatal(err)
	}
	if err := cmd.Wait(); err != nil {
		t.Errorf("minidns did not stop cleanly: %v", err)
	}
}
