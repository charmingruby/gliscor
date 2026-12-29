package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"

	"github.com/charmingruby/erebor/store/postgrex"
	"github.com/spf13/cobra"

	"github.com/charmingruby/gliscor/config"

	"github.com/charmingruby/gliscor/internal/ledger/model"
	"github.com/charmingruby/gliscor/internal/ledger/repository"
	"github.com/charmingruby/gliscor/internal/ledger/usecase"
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
		Use: "ledger-cli", Short: "Ledger support operations",
		SilenceUsage: true, SilenceErrors: true,
	}
	command.AddCommand(&cobra.Command{
		Use:   "open TENANT KEY COUNTERPARTY ACCOUNT ASSET AMOUNT",
		Short: "Post an opening balance in minor units",
		Args:  cobra.ExactArgs(6),
		RunE:  open,
	})

	return command.ExecuteContext(ctx)
}

func open(command *cobra.Command, args []string) error {
	amount, err := strconv.ParseInt(args[5], 10, 64)
	if err != nil || amount <= 0 {
		return errors.New("amount must be a positive integer")
	}

	cfg, err := config.LoadLedger()
	if err != nil {
		return fmt.Errorf("load Ledger configuration: %w", err)
	}

	ctx := command.Context()
	db, err := postgrex.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		return fmt.Errorf("connect to Ledger database: %w", err)
	}
	defer func() { _ = db.Close() }()

	outcome, err := usecase.New(repository.NewTransactionManager(db)).Post(ctx, model.Request{
		TenantID: args[0], ClientID: "ledger-opening", Key: args[1],
		Command: model.Command{
			Type: model.Opening, SourceAccountID: args[2], DestinationAccountID: args[3],
			Asset: strings.ToUpper(strings.TrimSpace(args[4])), AmountMinor: amount,
		},
	})
	if err != nil {
		return err
	}
	return json.NewEncoder(command.OutOrStdout()).Encode(outcome)
}
