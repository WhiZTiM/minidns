package main

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/WhiZTiM/minidns/app/internal/resolver"
)

func newLookupCmd(r resolver.Resolver) *cobra.Command {
	return &cobra.Command{
		Use:     "lookup <name>",
		Short:   "Look up the IP addresses of a hostname",
		Example: "  minidns lookup example.com",
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			addrs, err := r.Lookup(cmd.Context(), args[0])
			if err != nil {
				return err
			}
			for _, addr := range addrs {
				fmt.Fprintln(cmd.OutOrStdout(), addr)
			}
			return nil
		},
	}
}
