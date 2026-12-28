package main

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/WhiZTiM/minidns/app/internal/resolver"
)

func newLookupCmd(r resolver.Resolver) *cobra.Command {
	return &cobra.Command{
		Use:     "lookup <name>",
		Short:   "Look up the CNAMEs and IP addresses of a hostname",
		Example: "  minidns lookup example.com",
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			result, err := r.Lookup(cmd.Context(), args[0])
			if err != nil {
				return err
			}
			out := cmd.OutOrStdout()
			for _, name := range result.CNAMEs {
				fmt.Fprintf(out, "CNAME %s\n", printable(name))
			}
			for _, addr := range result.Addrs {
				label := "AAAA"
				if addr.Is4() {
					label = "A"
				}
				fmt.Fprintf(out, "%-5s %s\n", label, addr)
			}
			return nil
		},
	}
}

// printable escapes control characters, so that a name from the network cannot send commands to the
// terminal.
func printable(name string) string {
	return strings.Trim(strconv.QuoteToASCII(name), `"`)
}
