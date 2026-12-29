package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/spf13/cobra"

	"github.com/charmingruby/gliscor/internal/cli"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	command := &cobra.Command{
		Use: "cli", Short: "Gliscor support operations",
		SilenceUsage: true, SilenceErrors: true,
	}

	command.AddCommand(cli.OpenLedgerCmd(), cli.SeedCmd())

	return command.ExecuteContext(ctx)
}
