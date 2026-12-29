// Command minidns is a DNS server for homes and homelabs.
package main

import (
	"log/slog"
	"os"

	"github.com/spf13/cobra"
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stderr, nil))
	if err := newRootCmd().Execute(); err != nil {
		logger.Error("command failed", "error", err)
		os.Exit(1)
	}
}

func newRootCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:           "minidns",
		Short:         "A small DNS server for homes and homelabs",
		SilenceUsage:  true,
		SilenceErrors: true, // main logs them.
	}
	cmd.AddCommand(
		newLookupCmd(),
		newServeCmd(),
	)
	return cmd
}
