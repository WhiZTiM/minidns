package main

import (
	"log/slog"
	"os"
	"strings"

	"github.com/WhiZTiM/minidns/app/api"
	"github.com/WhiZTiM/minidns/app/internal/cluster"
	"github.com/WhiZTiM/minidns/app/internal/server"
)

// defaultNodeName is for a system whose own name cannot be the name of a node.
const defaultNodeName = "minidns"

// chooseNodeName returns the name from the configuration, or else the first part of the system's own name.
func chooseNodeName(configured, systemName string) string {
	if configured != "" {
		return configured
	}
	if name, _, _ := strings.Cut(systemName, "."); api.IsNodeName(name) {
		return name
	}
	return defaultNodeName
}

// apiConfig is what the flags say about the API.
type apiConfig struct {
	nodeName     string // Empty for a default.
	allowedHosts []string
	isDev        bool
	listeners    server.HTTPConfig
}

// newAPI connects the API to the rest of the server. members is nil if the node is alone.
func newAPI(config apiConfig, members *cluster.Members, logger *slog.Logger) (*api.API, error) {
	hosts, err := api.NewSystemAllowedHosts(config.allowedHosts...)
	if err != nil {
		return nil, err
	}
	opts := []api.APIOption{
		api.WithLogger(logger),
		api.WithHosts(hosts),
	}
	if members != nil {
		opts = append(opts, api.WithNodes(clusterNodes{members}))
	}
	if config.isDev {
		authenticator, err := api.NewInsecureDevAuthenticator(config.isDev, config.listeners.HTTPAddr, config.listeners.HTTPSAddr)
		if err != nil {
			logger.Warn("nobody can sign in to the API: with --dev, that needs listeners on loopback addresses only", "error", err)
		} else {
			logger.Warn("development mode: whoever reaches the API is root")
			opts = append(opts, api.WithAuthenticator(authenticator))
		}
	}
	systemName, _ := os.Hostname() // Without it, there is a default.
	return api.NewAPI(chooseNodeName(config.nodeName, systemName), opts...)
}

// clusterNodes shows the members of the cluster to the API.
type clusterNodes struct{ members *cluster.Members }

// Primary implements [api.Nodes]. It goes by what the nodes say about themselves.
func (n clusterNodes) Primary() (string, bool) {
	if self := n.members.Self(); self.State == cluster.NodeStatePrimary {
		return self.Name, true
	}
	for _, peer := range n.members.Peers() {
		if peer.IsReachable && peer.State == cluster.NodeStatePrimary {
			return peer.Name, true
		}
	}
	return "", false
}

// IsMember implements [api.Nodes].
func (n clusterNodes) IsMember(name string) bool {
	return name == n.members.Self().Name || n.members.IsPeer(name)
}
