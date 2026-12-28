// Command minidns is a DNS server for homes and homelabs.
package main

import (
	"os"

	"github.com/spf13/cobra"

	"github.com/WhiZTiM/minidns/app/internal/resolver"
)

func main() {
	upstream := resolver.NewUpstream(resolver.DefaultProvider())
	if err := newRootCmd(upstream).Execute(); err != nil {
		os.Exit(1) // Cobra has already printed the error.
	}
}

func newRootCmd(r resolver.Resolver) *cobra.Command {
	cmd := &cobra.Command{
		Use:          "minidns",
		Short:        "A small DNS server for homes and homelabs",
		SilenceUsage: true,
	}
	cmd.AddCommand(newLookupCmd(r))
	return cmd
}
