package main

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/WhiZTiM/minidns/app/api"
	"github.com/WhiZTiM/minidns/app/internal/cluster"
	"github.com/WhiZTiM/minidns/app/internal/server"
)

func TestChooseNodeName(t *testing.T) {
	for _, tt := range []struct{ configured, systemName, want string }{
		{"pi-1", "nas.example.com", "pi-1"},
		{"", "nas.example.com", "nas"},
		{"", "nas", "nas"},
		{"", "", defaultNodeName},
		{"", "self", defaultNodeName},
		{"", "my computer", defaultNodeName},
	} {
		if got := chooseNodeName(tt.configured, tt.systemName); got != tt.want {
			t.Errorf("chooseNodeName(%q, %q) = %q, want %q", tt.configured, tt.systemName, got, tt.want)
		}
	}
}

// Only --dev on loopback addresses lets anybody in without signing in.
func TestNewAPIAuthentication(t *testing.T) {
	for name, tt := range map[string]struct {
		isDev      bool
		addr       string
		isAccepted bool
	}{
		"dev on loopback":       {true, "127.0.0.1:0", true},
		"dev on every address":  {true, "0.0.0.0:0", false},
		"loopback without dev":  {false, "127.0.0.1:0", false},
		"every address, no dev": {false, "0.0.0.0:0", false},
	} {
		t.Run(name, func(t *testing.T) {
			nodeAPI, err := newAPI(apiConfig{
				nodeName:  "node-a",
				isDev:     tt.isDev,
				listeners: server.HTTPConfig{HTTPAddr: tt.addr},
			}, nil, slog.New(slog.DiscardHandler))
			if err != nil {
				t.Fatal(err)
			}
			httpServer := httptest.NewServer(nodeAPI.NewHandler([]api.Route{{
				Method: "GET", Path: "/a", Role: api.RoleRoot,
				Handler: func(w http.ResponseWriter, req *http.Request) error { return api.WriteData(w, req, "ok") },
			}}))
			defer httpServer.Close()
			resp, err := httpServer.Client().Get(httpServer.URL + api.BasePath + "/a")
			if err != nil {
				t.Fatal(err)
			}
			resp.Body.Close()
			want := http.StatusUnauthorized
			if tt.isAccepted {
				want = http.StatusOK
			}
			if resp.StatusCode != want {
				t.Errorf("status = %d, want %d", resp.StatusCode, want)
			}
		})
	}
}

func TestNewAPIErrors(t *testing.T) {
	for want, config := range map[string]apiConfig{
		"node name":    {nodeName: "primary"},
		"allowed host": {allowedHosts: []string{"http://example.com"}},
	} {
		if _, err := newAPI(config, nil, slog.New(slog.DiscardHandler)); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("error = %v, want one that contains %q", err, want)
		}
	}
}

func TestClusterNodes(t *testing.T) {
	service := cluster.NewClusterService(cluster.Config{
		NodeName: "node-a",
		Peers:    map[string]string{"node-b": "192.0.2.2:8768"},
	})
	nodes := clusterNodes{service.Members()}
	if name, isKnown := nodes.Primary(); isKnown {
		t.Errorf("primary = %q before there is one", name)
	}
	for name, want := range map[string]bool{"node-a": true, "node-b": true, "node-c": false} {
		if got := nodes.IsMember(name); got != want {
			t.Errorf("IsMember(%q) = %v", name, got)
		}
	}
}
