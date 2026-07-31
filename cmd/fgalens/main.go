package main

import (
	"log"
	"os"

	"github.com/goropikari/fgalens/internal/server"
	"github.com/spf13/cobra"
)

func main() {
	if err := newRootCommand().Execute(); err != nil {
		log.Fatal(err)
	}
}

func newRootCommand() *cobra.Command {
	var addr string

	serve := func(*cobra.Command, []string) error {
		return server.Run(addr)
	}

	root := &cobra.Command{
		Use:   "fgalens",
		Short: "Visualize OpenFGA tuples and authorization models",
		Args:  cobra.NoArgs,
		RunE:  serve,
	}
	root.PersistentFlags().StringVar(&addr, "addr", envOr("OPENFGA_VISUALIZER_ADDR", "127.0.0.1:8080"), "HTTP listen address")
	root.AddCommand(&cobra.Command{
		Use:   "serve",
		Short: "Start the FGA Lens HTTP server",
		Args:  cobra.NoArgs,
		RunE:  serve,
	})

	return root
}

func envOr(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}

	return fallback
}
