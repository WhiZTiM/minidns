// Command minidns is a DNS server for homes and homelabs.
package main

import (
	"log/slog"
	"os"

	"github.com/spf13/cobra"

	"github.com/WhiZTiM/minidns/app/internal/resolver"
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stderr, nil))
	upstream := resolver.NewUpstream(
		resolver.WithProvider(resolver.DefaultProvider()),
		resolver.WithExchangePolicy(resolver.UDPFirst),
	)
	if err := newRootCmd(upstream).Execute(); err != nil {
		logger.Error("command failed", "error", err)
		os.Exit(1)
	}
}

func newRootCmd(r resolver.Resolver) *cobra.Command {
	cmd := &cobra.Command{
		Use:           "minidns",
		Short:         "A small DNS server for homes and homelabs",
		SilenceUsage:  true,
		SilenceErrors: true, // main logs them.
	}
	cmd.AddCommand(newLookupCmd(r))
	return cmd
}
