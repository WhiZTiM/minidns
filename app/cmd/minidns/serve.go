package main

import (
	"context"
	"errors"
	"log/slog"
	"os/signal"
	"syscall"

	"github.com/VictoriaMetrics/metrics"
	"github.com/spf13/cobra"

	"github.com/WhiZTiM/minidns/app/internal/dnsserver"
	"github.com/WhiZTiM/minidns/app/internal/resolver"
	"github.com/WhiZTiM/minidns/app/internal/router"
	"github.com/WhiZTiM/minidns/app/internal/server"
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
		config      server.HTTPConfig
		dnsAddr     string
		dev         bool
		clusterAddr string
	)
	cmd := &cobra.Command{
		Use:     "serve",
		Short:   "Run the server",
		Example: "  minidns serve --http-listener 0.0.0.0:80 --https-listener 0.0.0.0:443\n  minidns serve --dns-listener 0.0.0.0:53\n  minidns serve --dev",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			logger := slog.New(slog.NewTextHandler(cmd.ErrOrStderr(), nil))

			if dev && config.HTTPAddr == "" && config.HTTPSAddr == "" {
				config.HTTPAddr = devHTTPAddr
			}
			if dev && dnsAddr == "" {
				dnsAddr = devDNSAddr
			}
			if cmd.Flags().Changed("cluster-listener") {
				logger.Warn("clustering is not implemented, so --cluster-listener is ignored", "address", clusterAddr)
			}

			ctx, stop := signal.NotifyContext(cmd.Context(), syscall.SIGINT, syscall.SIGTERM)
			defer stop()
			context.AfterFunc(ctx, stop) // A second signal ends the process without waiting for the shutdown.

			metrics.ExposeMetadata(true) // Without it, the output does not say which metrics are counters.
			metricsSet := metrics.NewSet()

			var services []service
			if config.HTTPAddr != "" || config.HTTPSAddr != "" {
				services = append(services, server.NewHTTPService(
					config,
					router.NewRouter(metricsSet),
					server.WithLogger(logger),
				))
			}
			if dnsAddr != "" {
				services = append(services, dnsserver.NewDNSService(
					dnsAddr,
					resolver.NewUpstream(resolver.WithMetrics(metricsSet)),
					dnsserver.WithLogger(logger),
					dnsserver.WithMetrics(metricsSet),
				))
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
	cmd.Flags().StringVar(&dnsAddr, "dns-listener", "", "address to serve DNS on, over UDP and TCP, such as 0.0.0.0:53")
	cmd.Flags().BoolVar(&dev, "dev", false, "development mode: use "+devHTTPAddr+" for HTTP and "+devDNSAddr+" for DNS unless given")
	cmd.Flags().StringVar(&clusterAddr, "cluster-listener", "0.0.0.0:8768", "address for clustering, not used yet")
	return cmd
}
