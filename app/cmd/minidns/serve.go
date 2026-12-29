package main

import (
	"context"
	"errors"
	"log/slog"
	"os/signal"
	"syscall"

	"github.com/spf13/cobra"

	"github.com/WhiZTiM/minidns/app/internal/server"
)

const devHTTPAddr = "127.0.0.1:8778"

func newServeCmd() *cobra.Command {
	var (
		config      server.HTTPConfig
		dev         bool
		clusterAddr string
	)
	cmd := &cobra.Command{
		Use:     "serve",
		Short:   "Run the server",
		Example: "  minidns serve --http-listener 0.0.0.0:80 --https-listener 0.0.0.0:443\n  minidns serve --dev",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			logger := slog.New(slog.NewTextHandler(cmd.ErrOrStderr(), nil))

			if config.HTTPAddr == "" && config.HTTPSAddr == "" {
				if !dev {
					return errors.New("nothing to listen on: pass --http-listener, --https-listener or --dev")
				}
				config.HTTPAddr = devHTTPAddr
			}
			if cmd.Flags().Changed("cluster-listener") {
				logger.Warn("clustering is not implemented, so --cluster-listener is ignored", "address", clusterAddr)
			}

			ctx, stop := signal.NotifyContext(cmd.Context(), syscall.SIGINT, syscall.SIGTERM)
			defer stop()
			context.AfterFunc(ctx, stop) // A second signal ends the process without waiting for the shutdown.

			httpService := server.NewHTTPService(
				config,
				server.WithLogger(logger),
			)
			if err := httpService.Listen(); err != nil {
				return err
			}
			return httpService.Run(ctx)
		},
	}
	cmd.Flags().StringVar(&config.HTTPAddr, "http-listener", "", "address to serve HTTP on, such as 0.0.0.0:80")
	cmd.Flags().StringVar(&config.HTTPSAddr, "https-listener", "", "address to serve HTTPS on, such as 0.0.0.0:443")
	cmd.Flags().BoolVar(&dev, "dev", false, "development mode: without a listener flag, serve HTTP on "+devHTTPAddr)
	cmd.Flags().StringVar(&clusterAddr, "cluster-listener", "0.0.0.0:8768", "address for clustering, not used yet")
	return cmd
}
