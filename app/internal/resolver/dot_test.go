package resolver

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"math/big"
	"net"
	"net/netip"
	"os"
	"path/filepath"
	"testing"
	"time"

	"codeberg.org/miekg/dns"
)

// startDoTServer runs a DNS over TLS server on a loopback port. Its self-signed certificate is valid for
// dns.example.com and 127.0.0.1, and is also written to the returned PEM file.
func startDoTServer(t *testing.T) (addr netip.AddrPort, certFile string) {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	template := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(time.Hour),
		DNSNames:     []string{"dns.example.com"},
		IPAddresses:  []net.IP{net.IPv4(127, 0, 0, 1)},
	}
	der, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	certFile = filepath.Join(t.TempDir(), "cert.crt")
	data := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	if err := os.WriteFile(certFile, data, 0o600); err != nil {
		t.Fatal(err)
	}

	ln, err := tls.Listen("tcp", "127.0.0.1:0", &tls.Config{
		Certificates: []tls.Certificate{{Certificate: [][]byte{der}, PrivateKey: key}},
		NextProtos:   dns.NextProtos,
	})
	if err != nil {
		t.Fatal(err)
	}
	srv := dns.NewServer()
	srv.Net, srv.Listener = "tcp", ln
	srv.Handler = dns.HandlerFunc(func(_ context.Context, w dns.ResponseWriter, r *dns.Msg) {
		answer(t, "tcp", w, r)
	})
	started := make(chan struct{})
	srv.NotifyStartedFunc = func(context.Context) { close(started) }
	go srv.ListenAndServe()
	<-started
	t.Cleanup(func() { srv.Shutdown(context.Background()) })
	return netip.MustParseAddrPort(ln.Addr().String()), certFile
}

func TestLookupDoT(t *testing.T) {
	addr, certFile := startDoTServer(t)
	rootCAs, err := LoadRootCAs(certFile)
	if err != nil {
		t.Fatal(err)
	}
	unusedPolicy := func(func(string) (*dns.Msg, error)) (*dns.Msg, error) {
		return nil, errors.New("the policy for plain DNS was used")
	}

	for _, tt := range []struct {
		name       string
		serverName string
		rootCAs    *x509.CertPool
		wantErr    any // A target for errors.As, or nil.
	}{
		{name: "supplied certificate", serverName: "dns.example.com", rootCAs: rootCAs},
		{name: "certificate checked by address", rootCAs: rootCAs},
		{name: "wrong name", serverName: "other.example.com", rootCAs: rootCAs, wantErr: new(x509.HostnameError)},
		{name: "not trusted by default", serverName: "dns.example.com", wantErr: new(*tls.CertificateVerificationError)},
	} {
		t.Run(tt.name, func(t *testing.T) {
			provider, err := NewStaticProvider(UpstreamResolver{
				Protocol:   ProtocolDoT,
				Addr:       addr,
				ServerName: tt.serverName,
				RootCAs:    tt.rootCAs,
			})
			if err != nil {
				t.Fatal(err)
			}
			u := NewUpstream(WithProvider(provider), WithExchangePolicy(unusedPolicy))
			result, err := u.Lookup(t.Context(), "both.example.com")
			if tt.wantErr != nil {
				if !errors.As(err, tt.wantErr) {
					t.Fatalf("error = %v, want a %T", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if len(result.CNAMEs) != 2 || len(result.Addrs) != 2 {
				t.Errorf("got %+v, want 2 CNAMEs and 2 addresses", result)
			}
		})
	}
}

func TestLoadRootCAsErrors(t *testing.T) {
	dir := t.TempDir()
	if _, err := LoadRootCAs(filepath.Join(dir, "missing.crt")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("missing file: error = %v, want %v", err, os.ErrNotExist)
	}
	invalid := filepath.Join(dir, "invalid.crt")
	if err := os.WriteFile(invalid, []byte("not a certificate"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadRootCAs(invalid); err == nil {
		t.Error("invalid file: expected an error")
	}
}

func TestUnknownProtocol(t *testing.T) {
	provider, err := NewStaticProvider(UpstreamResolver{Protocol: 255})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := NewUpstream(WithProvider(provider)).Lookup(t.Context(), "example.com"); err == nil {
		t.Error("expected an error")
	}
}
