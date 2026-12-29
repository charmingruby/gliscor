package main

import (
	"errors"
	"fmt"
	"regexp"

	"github.com/charmingruby/erebor/store/postgrex"
	"github.com/jmoiron/sqlx"
	"github.com/spf13/cobra"

	"github.com/charmingruby/gliscor/config"
)

var runIDPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{1,80}$`)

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
	if !runIDPattern.MatchString(runID) {
		return errors.New("run ID must contain 1 to 80 letters, digits, hyphens or underscores")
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

	tenant := "hurl-" + runID
	err = postgrex.RunInTx(ctx, db, func(tx *sqlx.Tx) error {
		_, err := tx.ExecContext(ctx, `
			INSERT INTO accounts (id, tenant_id, asset, opening_counterparty)
			VALUES ($1 || '-opening', $1, 'BRL', true),
			       ($1 || '-alice', $1, 'BRL', false),
			       ($1 || '-bob', $1, 'BRL', false)
			ON CONFLICT (id) DO NOTHING`, tenant)
		if err != nil {
			return fmt.Errorf("insert fixture accounts: %w", err)
		}

		// A nonzero sequence means this fixture was already funded.
		_, err = tx.ExecContext(ctx, `
			WITH funded AS (
				UPDATE accounts SET posted_balance_minor = 10000, available_balance_minor = 10000, last_seq = 1
				WHERE id = $1 || '-alice' AND last_seq = 0
				RETURNING id
			), debited AS (
				UPDATE accounts SET posted_balance_minor = posted_balance_minor - 10000,
				                    available_balance_minor = available_balance_minor - 10000, last_seq = last_seq + 1
				WHERE id = $1 || '-opening' AND EXISTS (SELECT 1 FROM funded)
				RETURNING last_seq
			), opening AS (
				INSERT INTO transactions (id, tenant_id, type, committed_at)
				SELECT $1 || '-seed', $1, 'opening', now() FROM debited
				RETURNING id
			)
			INSERT INTO posting (id, tenant_id, account_id, account_seq, transaction_id, asset, amount_minor)
			SELECT $1 || entry.suffix, $1, $1 || entry.account,
			       CASE WHEN entry.amount < 0 THEN debited.last_seq ELSE 1 END, opening.id, 'BRL', entry.amount
			FROM opening CROSS JOIN debited CROSS JOIN (
				VALUES ('-seed-debit', '-opening', -10000), ('-seed-credit', '-alice', 10000)
			) AS entry(suffix, account, amount)`, tenant)
		if err != nil {
			return fmt.Errorf("insert fixture balance and postings: %w", err)
		}
		return nil
	})
	if err != nil {
		return err
	}

	_, err = fmt.Fprintln(command.OutOrStdout(), tenant)
	return err
}
