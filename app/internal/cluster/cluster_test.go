package cluster

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/json"
	"encoding/pem"
	"log/slog"
	"math/big"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

// testCA signs certificates for test nodes, and writes them to a temporary directory.
type testCA struct {
	dir  string
	cert *x509.Certificate
	key  *ecdsa.PrivateKey
}

func newTestCA(t *testing.T) *testCA {
	t.Helper()
	ca := &testCA{dir: t.TempDir()}
	ca.cert, ca.key = ca.sign(t, "ca", &x509.Certificate{
		SerialNumber:          big.NewInt(1),
		Subject:               pkix.Name{CommonName: "test CA"},
		NotBefore:             time.Now().Add(-time.Hour),
		NotAfter:              time.Now().Add(time.Hour),
		IsCA:                  true,
		BasicConstraintsValid: true,
		KeyUsage:              x509.KeyUsageCertSign,
	})

	return ca
}

func (ca *testCA) sign(t *testing.T, file string, template *x509.Certificate) (*x509.Certificate, *ecdsa.PrivateKey) {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}

	parent, signer := ca.cert, ca.key
	if parent == nil {
		parent, signer = template, key
	}

	der, err := x509.CreateCertificate(rand.Reader, template, parent, &key.PublicKey, signer)
	if err != nil {
		t.Fatal(err)
	}

	keyDER, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}

	for name, block := range map[string]*pem.Block{
		file + ".crt": {Type: "CERTIFICATE", Bytes: der},
		file + ".key": {Type: "PRIVATE KEY", Bytes: keyDER},
	} {
		if err := os.WriteFile(filepath.Join(ca.dir, name), pem.EncodeToMemory(block), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	cert, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}

	return cert, key
}

// config returns a configuration without peers, for a node with a certificate for the given names.
func (ca *testCA) config(t *testing.T, name string, certNames ...string) Config {
	t.Helper()
	ca.sign(t, name, &x509.Certificate{
		SerialNumber: big.NewInt(2),
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(time.Hour),
		DNSNames:     certNames,
	})

	return Config{
		NodeName: name,
		Addr:     "127.0.0.1:0",
		CertFile: filepath.Join(ca.dir, name+".crt"),
		KeyFile:  filepath.Join(ca.dir, name+".key"),
		CAFile:   filepath.Join(ca.dir, "ca.crt"),
	}
}

// newTestCluster returns configurations for nodes that know each other. Their ports were free a moment ago.
func newTestCluster(t *testing.T, names ...string) map[string]Config {
	t.Helper()
	ca := newTestCA(t)
	configs := make(map[string]Config)
	for _, name := range names {
		listener, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		defer listener.Close() // Only at the end, so that every node gets another port.

		config := ca.config(t, name, name)
		config.Addr = listener.Addr().String()
		config.Peers = make(map[string]string)
		configs[name] = config
	}

	for name, config := range configs {
		for peer, peerConfig := range configs {
			if peer != name {
				config.Peers[peer] = peerConfig.Addr
			}
		}
	}

	return configs
}

// startNode runs a node with short intervals until stop is called or the test ends. prepare may be nil.
func startNode(t *testing.T, config Config, prepare func(*ClusterService)) (s *ClusterService, stop func()) {
	t.Helper()
	s = NewClusterService(config)
	s.heartbeatInterval = 20 * time.Millisecond
	s.maxSilence = time.Second
	if prepare != nil {
		prepare(s)
	}

	err := s.Listen()
	for range 20 { // Another process may have taken the port for a moment.
		if err == nil {
			break
		}

		time.Sleep(50 * time.Millisecond)
		err = s.Listen()
	}

	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	stopped := make(chan error, 1)
	go func() { stopped <- s.Run(ctx) }()
	stop = sync.OnceFunc(func() {
		cancel()
		select {
		case err := <-stopped:
			if err != nil {
				t.Errorf("Run returned %v after a shutdown", err)
			}
		case <-time.After(10 * time.Second):
			t.Error("the service did not stop")
		}
	})

	t.Cleanup(stop)
	return s, stop
}

func waitUntil(t *testing.T, what string, isDone func() bool) {
	t.Helper()
	for deadline := time.Now().Add(10 * time.Second); !isDone(); time.Sleep(5 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatalf("waited too long until %s", what)
		}
	}
}

// areReachable reports whether every peer of s is reachable and a standby.
func areReachable(s *ClusterService) bool {
	for _, peer := range s.Members().Peers() {
		if !peer.IsReachable || peer.State != NodeStateStandby {
			return false
		}
	}

	return true
}

func findPeer(s *ClusterService, name string) Node {
	for _, peer := range s.Members().Peers() {
		if peer.Name == name {
			return peer
		}
	}

	return Node{}
}

func TestNodesFindEachOther(t *testing.T) {
	configs := newTestCluster(t, "a", "b", "c")
	a, _ := startNode(t, configs["a"], nil)
	b, _ := startNode(t, configs["b"], nil)
	c, stopC := startNode(t, configs["c"], nil)
	for _, s := range []*ClusterService{a, b, c} {
		waitUntil(t, "all nodes see each other", func() bool { return areReachable(s) })
	}

	stopC()
	waitUntil(t, "a misses c", func() bool { return !findPeer(a, "c").IsReachable })
	waitUntil(t, "a cannot send to c", func() bool { return findPeer(a, "c").LastError != "" })
	if !findPeer(a, "b").IsReachable {
		t.Error("b became unreachable with c")
	}

	c, _ = startNode(t, configs["c"], nil)
	waitUntil(t, "c is back", func() bool { return areReachable(a) && areReachable(b) && areReachable(c) })
	waitUntil(t, "a can send to c again", func() bool { return findPeer(a, "c").LastError == "" })
}

// Only a can open a connection, and still both hear each other.
func TestOneWayConnection(t *testing.T) {
	configs := newTestCluster(t, "a", "b")
	configs["b"].Peers["a"] = "127.0.0.1:1"
	a, _ := startNode(t, configs["a"], nil)
	b, _ := startNode(t, configs["b"], nil)
	waitUntil(t, "both nodes are reachable", func() bool { return areReachable(a) && areReachable(b) })
	waitUntil(t, "b reports its error", func() bool { return findPeer(b, "a").LastError != "" })
}

// A peer that accepts connections and never answers must not hold up the others, or the shutdown.
func TestStuckPeer(t *testing.T) {
	configs := newTestCluster(t, "a", "b", "stuck")
	stuck, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer stuck.Close()

	configs["a"].Peers["stuck"] = stuck.Addr().String()
	a, stopA := startNode(t, configs["a"], nil)
	startNode(t, configs["b"], nil)
	waitUntil(t, "b is reachable", func() bool { return findPeer(a, "b").IsReachable })
	heardAt := findPeer(a, "b").LastHeardAt
	waitUntil(t, "b is heard again", func() bool { return findPeer(a, "b").LastHeardAt.After(heardAt) })
	if findPeer(a, "stuck").IsReachable {
		t.Error("the stuck peer is reachable")
	}

	stoppedAt := time.Now()
	stopA()
	if took := time.Since(stoppedAt); took > 2*time.Second {
		t.Errorf("the shutdown took %v", took)
	}
}

func TestMessages(t *testing.T) {
	configs := newTestCluster(t, "a", "b", "c")
	var received [2]atomic.Int32
	a, _ := startNode(t, configs["a"], nil)
	for i, name := range []string{"b", "c"} {
		s, _ := startNode(t, configs[name], func(s *ClusterService) {
			s.PostOffice().Handle("greeting", func(_ context.Context, from string, body json.RawMessage) (any, error) {
				received[i].Add(1)
				return name + " heard " + from + " say " + string(body), nil
			})
		})

		waitUntil(t, name+" is up", func() bool { return findPeer(s, "a").IsReachable })
	}

	if err := a.PostOffice().SendAll(t.Context(), "greeting", "hello"); err != nil {
		t.Error(err)
	}

	if b, c := received[0].Load(), received[1].Load(); b != 1 || c != 1 {
		t.Errorf("received %d and %d times, want once each", b, c)
	}

	reply, err := a.PostOffice().SendOne(t.Context(), "b", "greeting", "hi")
	if want := `"b heard a say \"hi\""`; err != nil || string(reply) != want {
		t.Errorf("reply = %s, %v, want %s", reply, err, want)
	}

	if reply, err := a.PostOffice().SendOne(t.Context(), "b", "from_the_future", 1); err != nil || reply != nil {
		t.Errorf("unknown type: %s, %v, want no reply", reply, err)
	}

	if _, err := a.PostOffice().SendOne(t.Context(), "d", "greeting", "hi"); err == nil {
		t.Error("sent to a node that does not exist")
	}

	if _, err := a.PostOffice().SendOne(t.Context(), "b", "greeting", strings.Repeat("x", maxMessageSize)); err == nil {
		t.Error("sent a message that is too large")
	}

	// The same message again, as when its reply was lost.
	envelope, err := a.PostOffice().newEnvelope("greeting", "again")
	if err != nil {
		t.Fatal(err)
	}

	before := received[0].Load()
	for range 3 {
		if _, err := a.PostOffice().deliver(t.Context(), "b", envelope); err != nil {
			t.Error(err)
		}
	}

	if got := received[0].Load() - before; got != 1 {
		t.Errorf("a repeated message was handled %d times", got)
	}
}

func TestRefusedCertificates(t *testing.T) {
	configs := newTestCluster(t, "a", "b")
	a, _ := startNode(t, configs["a"], nil)

	// Another CA, with the right name.
	stranger := newTestCA(t).config(t, "b", "b")
	stranger.Peers = map[string]string{"a": configs["a"].Addr}
	b, stopB := startNode(t, stranger, nil)
	waitUntil(t, "the stranger fails", func() bool { return findPeer(b, "a").LastError != "" })
	if findPeer(a, "b").IsReachable || findPeer(b, "a").IsReachable {
		t.Error("nodes with different CAs heard each other")
	}

	stopB()

	// A certificate of the right CA, for a node that a does not know.
	ca := &testCA{dir: filepath.Dir(configs["a"].CertFile)}
	pair, err := tls.LoadX509KeyPair(filepath.Join(ca.dir, "ca.crt"), filepath.Join(ca.dir, "ca.key"))
	if err != nil {
		t.Fatal(err)
	}

	ca.cert, ca.key = pair.Leaf, pair.PrivateKey.(*ecdsa.PrivateKey)
	unknown := ca.config(t, "d", "d")
	unknown.Peers = map[string]string{"a": configs["a"].Addr}
	d, _ := startNode(t, unknown, nil)
	waitUntil(t, "a refuses d", func() bool { return strings.Contains(findPeer(d, "a").LastError, "not a member") })
}

func TestBadMessages(t *testing.T) {
	configs := newTestCluster(t, "a", "b")
	a, _ := startNode(t, configs["a"], nil)
	tlsConfig, err := configs["b"].loadTLS()
	if err != nil {
		t.Fatal(err)
	}

	connection := newConnection("a", configs["a"].Addr, tlsConfig)
	defer connection.close()

	for name, tt := range map[string]struct {
		message string
		status  int
	}{
		"empty":              {"", http.StatusBadRequest},
		"not JSON":           {"\x00\xff\x00", http.StatusBadRequest},
		"cut off":            {`{"v":1,"id":"1","from":"b"`, http.StatusBadRequest},
		"wrong types":        {`{"v":"1","id":[]}`, http.StatusBadRequest},
		"deeply nested":      {strings.Repeat("[", maxMessageSize/2), http.StatusBadRequest},
		"too large":          {`{"v":1,"id":"1","from":"b","type":"x","body":"` + strings.Repeat("x", maxMessageSize) + `"}`, http.StatusBadRequest},
		"other version":      {`{"v":2,"id":"1","from":"b","type":"x"}`, http.StatusBadRequest},
		"no ID":              {`{"v":1,"from":"b","type":"x"}`, http.StatusBadRequest},
		"long ID":            {`{"v":1,"id":"` + strings.Repeat("1", maxIDLength+1) + `","from":"b","type":"x"}`, http.StatusBadRequest},
		"from another node":  {`{"v":1,"id":"1","from":"c","type":"x"}`, http.StatusBadRequest},
		"relayed":            {`{"v":1,"id":"6","from":"c","via":["b"],"type":"x"}`, http.StatusBadRequest},
		"heartbeat, no body": {`{"v":1,"id":"2","from":"b","type":"heartbeat"}`, http.StatusBadRequest},
		"heartbeat, null":    {`{"v":1,"id":"3","from":"b","type":"heartbeat","body":null}`, http.StatusBadRequest},
		"unknown type":       {`{"v":1,"id":"4","from":"b","type":"x","new":true}`, http.StatusNoContent},
		"good heartbeat":     {`{"v":1,"id":"5","from":"b","type":"heartbeat","body":{"state":"standby"}}`, http.StatusOK},
	} {
		t.Run(name, func(t *testing.T) {
			resp, err := connection.client.Post(connection.url, "application/json", strings.NewReader(tt.message))
			if err != nil {
				t.Fatal(err)
			}

			resp.Body.Close()
			if resp.StatusCode != tt.status || resp.ProtoMajor != 1 {
				t.Errorf("got %s %d, want HTTP/1.1 %d", resp.Proto, resp.StatusCode, tt.status)
			}
		})
	}

	startNode(t, configs["b"], nil)
	waitUntil(t, "a still works", func() bool { return areReachable(a) })
}

func TestListenErrors(t *testing.T) {
	ca := newTestCA(t)
	good := ca.config(t, "a", "a")
	good.Peers = map[string]string{"b": "192.0.2.2:8768"}
	for name, tt := range map[string]struct {
		change func(*Config)
		want   string
	}{
		"no name":              {func(c *Config) { c.NodeName = "" }, "no name"},
		"itself as peer":       {func(c *Config) { c.Peers = map[string]string{"a": "192.0.2.1:8768"} }, "name of this node"},
		"address without port": {func(c *Config) { c.Peers = map[string]string{"b": "192.0.2.2"} }, "missing port"},
		"no certificate":       {func(c *Config) { c.CertFile = "" }, "certificates"},
		"other certificate":    {func(c *Config) { c.NodeName = "c" }, "is for node"},
		"two names":            {func(c *Config) { *c = ca.config(t, "e", "e", "f") }, "is for node"},
		"CA is not PEM":        {func(c *Config) { c.CAFile = os.DevNull }, "no certificate in"},
	} {
		t.Run(name, func(t *testing.T) {
			config := good
			tt.change(&config)
			err := NewClusterService(config).Listen()
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("error = %v, want one that contains %q", err, tt.want)
			}
		})
	}
}

func TestMarkSilentPeers(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var logged bytes.Buffer
		m := newMembers(
			"a",
			"192.0.2.1:8768",
			map[string]string{"b": "192.0.2.2:8768"},
			slog.New(slog.NewTextHandler(&logged, nil)),
		)
		check := func(wantReachable bool, wantLogs int) {
			t.Helper()
			for range 3 {
				m.markSilentPeers(defaultMaxSilence)
			}

			if got := m.Peers()[0].IsReachable; got != wantReachable {
				t.Errorf("reachable = %v, want %v", got, wantReachable)
			}

			if got := strings.Count(logged.String(), "\n"); got != wantLogs {
				t.Errorf("%d log lines, want %d:\n%s", got, wantLogs, logged.String())
			}
		}

		check(false, 0) // Not heard yet, and too early to complain.
		time.Sleep(defaultMaxSilence + time.Second)
		check(false, 1)
		m.recordHeard("b", NodeStateStandby)
		check(true, 2)
		time.Sleep(defaultMaxSilence)
		check(true, 2)
		time.Sleep(time.Second)
		check(false, 3)
	})
}

func TestCheckRoute(t *testing.T) {
	for name, tt := range map[string]struct {
		from    string
		via     []string
		isValid bool
	}{
		"direct":              {"b", nil, true},
		"direct, forged":      {"c", nil, false},
		"relayed":             {"c", []string{"d", "b"}, true},
		"relayed, forged":     {"c", []string{"b", "d"}, false},
		"writer not in route": {"b", []string{"c"}, false},
		"passed self already": {"c", []string{"self", "b"}, false},
		"written by self":     {"self", []string{"b"}, false},
		"longest route":       {"c", []string{"d", "e", "f", "g", "h", "b"}, true},
		"route too long":      {"c", []string{"d", "e", "f", "g", "h", "i", "b"}, false},
	} {
		t.Run(name, func(t *testing.T) {
			err := MsgEnvelope{From: tt.from, Via: tt.via}.checkRoute("b", "self")
			if (err == nil) != tt.isValid {
				t.Errorf("got %v, want valid %t", err, tt.isValid)
			}
		})
	}
}

func TestSeenMessagesForgetsTheOldest(t *testing.T) {
	seen := seenMessages{known: make(map[messageKey]bool)}
	first := MsgEnvelope{From: "a", ID: "first"}
	if seen.isRepeated(first) || !seen.isRepeated(first) {
		t.Error("a message is repeated the second time only")
	}

	if seen.isRepeated(MsgEnvelope{From: "b", ID: "first"}) {
		t.Error("the ID of another node counts")
	}

	for range maxSeenMessages {
		seen.isRepeated(MsgEnvelope{From: "a", ID: rand.Text()})
	}

	if len(seen.known) != maxSeenMessages {
		t.Errorf("remembers %d messages, want %d", len(seen.known), maxSeenMessages)
	}

	if seen.isRepeated(first) {
		t.Error("the oldest message was not forgotten")
	}
}
