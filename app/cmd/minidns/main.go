// Command minidns is a DNS server for homes and homelabs.
package main

import (
	"log/slog"
	"os"

	"github.com/spf13/cobra"

	"github.com/WhiZTiM/minidns/app/internal/logging"
)

func main() {
	stderr := logging.NewQueuedWriter(os.Stderr)
	cmd := newRootCmd()
	cmd.SetErr(stderr) // Commands log to it.
	err := cmd.Execute()
	if err != nil {
		slog.New(slog.NewTextHandler(stderr, nil)).Error("command failed", "error", err)
	}
	stderr.Close()
	if err != nil {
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
