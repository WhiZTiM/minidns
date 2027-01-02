package main

import (
	"context"
	"errors"
	"log/slog"
	"os/signal"
	"syscall"

	"github.com/VictoriaMetrics/metrics"
	"github.com/spf13/cobra"

	"github.com/WhiZTiM/minidns/app/internal/cluster"
	"github.com/WhiZTiM/minidns/app/internal/dnsserver"
	"github.com/WhiZTiM/minidns/app/internal/resolver"
	"github.com/WhiZTiM/minidns/app/internal/server"
	"github.com/WhiZTiM/minidns/app/router"
)

const (
	devHTTPAddr = "127.0.0.1:8778"
	devDNSAddr  = "127.0.0.1:8753"
)

// service is a part of the server that runs until its context is done.
type service interface {
	Listen() error
	Run(ctx context.Context) error
}

func newServeCmd() *cobra.Command {
	var (
		config        server.HTTPConfig
		allowedHosts  []string
		dnsAddr       string
		dev           bool
		clusterConfig cluster.Config
	)
	cmd := &cobra.Command{
		Use:     "serve",
		Short:   "Run the server",
		Example: "  minidns serve --http-listener 0.0.0.0:80 --https-listener 0.0.0.0:443\n  minidns serve --dns-listener 0.0.0.0:53\n  minidns serve --dev",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			logger := slog.New(slog.NewTextHandler(cmd.ErrOrStderr(), nil))
			// Otherwise the server ends when the program that reads its log does.
			signal.Ignore(syscall.SIGPIPE)
			limitMemory(logger)

			if dev && config.HTTPAddr == "" && config.HTTPSAddr == "" {
				config.HTTPAddr = devHTTPAddr
			}
			if dev && dnsAddr == "" {
				dnsAddr = devDNSAddr
			}
			if len(clusterConfig.Peers) == 0 && cmd.Flags().Changed("cluster-listener") {
				logger.Warn("there is no --cluster-peer, so --cluster-listener is ignored", "address", clusterConfig.Addr)
			}

			ctx, stop := signal.NotifyContext(cmd.Context(), syscall.SIGINT, syscall.SIGTERM)
			defer stop()
			context.AfterFunc(ctx, stop) // A second signal ends the process without waiting for the shutdown.

			metrics.ExposeMetadata(true) // Without it, the output does not say which metrics are counters.
			metricsSet := metrics.NewSet()

			var clusterService *cluster.ClusterService
			var members *cluster.Members // Nil if the node is alone.
			if len(clusterConfig.Peers) > 0 {
				clusterService = cluster.NewClusterService(
					clusterConfig,
					cluster.WithLogger(logger),
				)
				members = clusterService.Members()
			}

			var services []service
			if config.HTTPAddr != "" || config.HTTPSAddr != "" {
				nodeAPI, err := newAPI(apiConfig{
					nodeName:     clusterConfig.NodeName,
					allowedHosts: allowedHosts,
					isDev:        dev,
					listeners:    config,
				}, members, logger)
				if err != nil {
					return err
				}
				services = append(services, server.NewHTTPService(
					config,
					router.NewRouter(metricsSet, nodeAPI),
					server.WithLogger(logger),
				))
			}
			if dnsAddr != "" {
				services = append(services, dnsserver.NewDNSService(
					dnsAddr,
					resolver.NewUpstream(
						resolver.WithLogger(logger),
						resolver.WithMetrics(metricsSet),
					),
					dnsserver.WithLogger(logger),
					dnsserver.WithMetrics(metricsSet),
				))
			}
			if clusterService != nil {
				services = append(services, clusterService)
			}
			if len(services) == 0 {
				return errors.New("nothing to listen on: pass --dns-listener, --http-listener, --https-listener or --dev")
			}
			for _, s := range services {
				if err := s.Listen(); err != nil {
					return err
				}
			}

			// When one service stops, for whatever reason, the others stop too.
			ctx, stopServices := context.WithCancel(ctx)
			defer stopServices()
			stopped := make(chan error, len(services))
			for _, s := range services {
				go func() { stopped <- s.Run(ctx) }()
			}
			var err error
			for range services {
				err = errors.Join(err, <-stopped)
				stopServices()
			}
			return err
		},
	}
	cmd.Flags().StringVar(&config.HTTPAddr, "http-listener", "", "address to serve HTTP on, such as 0.0.0.0:80")
	cmd.Flags().StringVar(&config.HTTPSAddr, "https-listener", "", "address to serve HTTPS on, such as 0.0.0.0:443")
	cmd.Flags().StringSliceVar(&allowedHosts, "http-allowed-host", nil, "another host name or IP address that clients reach the API by, such as that of a reverse proxy. Repeat it for each")
	cmd.Flags().StringVar(&dnsAddr, "dns-listener", "", "address to serve DNS on, over UDP and TCP, such as 0.0.0.0:53")
	cmd.Flags().BoolVar(&dev, "dev", false, "development mode: use "+devHTTPAddr+" for HTTP and "+devDNSAddr+" for DNS unless given. On loopback addresses only, whoever reaches the API is root")
	cmd.Flags().StringVar(&clusterConfig.Addr, "cluster-listener", "0.0.0.0:8768", "address for the other nodes of the cluster, used if there is a --cluster-peer")
	cmd.Flags().StringToStringVar(&clusterConfig.Peers, "cluster-peer", nil, "another node of the cluster, as name=host:port. Repeat it for each node")
	cmd.Flags().StringVar(&clusterConfig.NodeName, "cluster-node-name", "", "name of this node in the cluster")
	cmd.Flags().StringVar(&clusterConfig.CertFile, "cluster-cert-file", "", "certificate of this node, with its name as the only DNS name")
	cmd.Flags().StringVar(&clusterConfig.KeyFile, "cluster-cert-key-file", "", "private key of the certificate")
	cmd.Flags().StringVar(&clusterConfig.CAFile, "cluster-ca-file", "", "certificate of the CA that signs the certificates of all nodes")
	return cmd
}
