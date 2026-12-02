package main

import (
	"os"

	"github.com/spf13/cobra"
)

func main() {
	root := &cobra.Command{
		Use:          "blue-bus-api",
		Short:        "Blue Bus booking API",
		SilenceUsage: true,
	}
	root.AddCommand(newServeCmd())
	root.AddCommand(newCreateUserCmd())
	root.AddCommand(newSeedCmd())

	if err := root.Execute(); err != nil {
		os.Exit(1)
	}
}
