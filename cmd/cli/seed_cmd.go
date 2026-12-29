package main

import (
	"fmt"

	"github.com/charmingruby/erebor/store/postgrex"
	"github.com/spf13/cobra"

	"github.com/charmingruby/gliscor/config"
)

func seedCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "seed RUN_ID",
		Short: "Provision and fund the local API test accounts",
		Args:  cobra.ExactArgs(1),
		RunE:  seed,
	}
}

func seed(command *cobra.Command, args []string) error {
	runID := args[0]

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

	tenant := "hurl-" + runID
	_, err = db.ExecContext(ctx, `
		INSERT INTO accounts (
			id, tenant_id, asset, opening_counterparty,
			posted_balance_minor, available_balance_minor
		)
		VALUES ($1 || '-opening', $1, 'BRL', true, -10000, -10000),
		       ($1 || '-alice', $1, 'BRL', false, 10000, 10000),
		       ($1 || '-bob', $1, 'BRL', false, 0, 0)
		ON CONFLICT (id) DO NOTHING`, tenant)
	if err != nil {
		return fmt.Errorf("insert test accounts: %w", err)
	}

	_, err = fmt.Fprintln(command.OutOrStdout(), tenant)
	return err
}
