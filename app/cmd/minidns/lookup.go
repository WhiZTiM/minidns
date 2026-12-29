package main

import (
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/WhiZTiM/minidns/app/internal/resolver"
)

func newLookupCmd() *cobra.Command {
	var dot bool
	cmd := &cobra.Command{
		Use:     "lookup <name>",
		Short:   "Look up the CNAMEs and IP addresses of a hostname",
		Example: "  minidns lookup example.com\n  minidns lookup --dot example.com",
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			provider := resolver.DefaultProvider()
			if dot {
				provider = resolver.DefaultDoTProvider()
			}

			upstream := resolver.NewUpstream(
				resolver.WithProvider(provider),
				resolver.WithExchangePolicy(resolver.UDPFirst),
			)

			result, err := upstream.Lookup(cmd.Context(), args[0])
			if err != nil {
				return err
			}
			
			printResult(cmd.OutOrStdout(), result)
			return nil
		},
	}
	cmd.Flags().BoolVar(&dot, "dot", false, "encrypt the queries with DNS over TLS (DoT)")
	return cmd
}

func printResult(w io.Writer, result *resolver.Result) {
	for _, name := range result.CNAMEs {
		fmt.Fprintf(w, "CNAME %s\n", sanitizeStringForTerminal(name))
	}
	for _, addr := range result.Addrs {
		label := "AAAA"
		if addr.Is4() {
			label = "A"
		}
		fmt.Fprintf(w, "%-5s %s\n", label, addr)
	}
}

// sanitizeStringForTerminal escapes control characters, so that a name from the network cannot send commands to the
// terminal.
func sanitizeStringForTerminal(name string) string {
	return strings.Trim(strconv.QuoteToASCII(name), `"`)
}
