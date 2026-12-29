package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/charmingruby/erebor/store/postgrex"
	"github.com/spf13/cobra"

	"github.com/charmingruby/gliscor/config"
	"github.com/charmingruby/gliscor/internal/ledger/model"
	"github.com/charmingruby/gliscor/internal/ledger/repository"
	"github.com/charmingruby/gliscor/internal/ledger/usecase"
)

func openLedgerCmd() *cobra.Command {
	var key, asset, counterparty string
	command := &cobra.Command{
		Use:   "open TENANT ACCOUNT AMOUNT",
		Short: "Post an opening balance in minor units",
		Args:  cobra.ExactArgs(3),
		RunE: func(command *cobra.Command, args []string) error {
			return open(command, args, key, asset, counterparty)
		},
	}
	command.Flags().StringVarP(&key, "key", "k", "", "Idempotency key (required)")
	command.Flags().StringVar(&asset, "asset", "BRL", "Account asset")
	command.Flags().StringVar(&counterparty, "counterparty", "", "Counterparty account (default TENANT-opening)")
	return command
}

func open(command *cobra.Command, args []string, key, asset, counterparty string) error {
	tenant, account := strings.TrimSpace(args[0]), strings.TrimSpace(args[1])
	key = strings.TrimSpace(key)
	asset = strings.ToUpper(strings.TrimSpace(asset))
	counterparty = strings.TrimSpace(counterparty)
	if key == "" {
		return errors.New("an idempotency key is required (--key)")
	}
	if tenant == "" || account == "" || asset == "" {
		return errors.New("tenant, account and asset must be non-empty")
	}
	if counterparty == "" {
		counterparty = tenant + "-opening"
	}

	amount, err := strconv.ParseInt(args[2], 10, 64)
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
		TenantID: tenant, ClientID: "ledger-opening", Key: key,
		Command: model.Command{
			Type: model.Opening, SourceAccountID: counterparty, DestinationAccountID: account,
			Asset: asset, AmountMinor: amount,
		},
	})
	if err != nil {
		return err
	}

	return json.NewEncoder(command.OutOrStdout()).Encode(outcome)
}
