package resolver

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"os"

	"codeberg.org/miekg/dns"
)

// LoadRootCAs reads PEM certificates from a file, for use as [UpstreamResolver.RootCAs]. The file holds
// the certificate authority that signed the server's certificate, or a self-signed certificate itself.
func LoadRootCAs(path string) (*x509.CertPool, error) {
	pem, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read certificates: %w", err)
	}
	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM(pem) {
		return nil, fmt.Errorf("no valid PEM certificates in %s", path)
	}
	return pool, nil
}

// exchangeDoT sends one query over a new TLS connection to server.
func exchangeDoT(ctx context.Context, server UpstreamResolver, query *dns.Msg) (*dns.Msg, error) {
	client := dns.NewClient()
	client.TLSConfig = &tls.Config{
		ServerName: server.ServerName, // If empty, the address is checked instead.
		RootCAs:    server.RootCAs,
		MinVersion: tls.VersionTLS12,
	}
	reply, _, err := client.Exchange(ctx, query, "tcp", server.Addr.String())
	return reply, err
}
