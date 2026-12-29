package main

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"strconv"
	"strings"

	"github.com/jmoiron/sqlx"

	"github.com/charmingruby/gliscor/internal/ledger/model"
	"github.com/charmingruby/gliscor/internal/ledger/repository"
	"github.com/charmingruby/gliscor/internal/ledger/usecase"
)

func operation(ctx context.Context, db *sqlx.DB, args []string) error {
	if len(args) != 7 || args[0] != "open" {
		return errors.New("usage: ledger open TENANT KEY COUNTERPARTY ACCOUNT ASSET AMOUNT")
	}

	amount, err := strconv.ParseInt(args[6], 10, 64)
	if err != nil || amount <= 0 {
		return errors.New("amount must be a positive integer")
	}

	outcome, err := usecase.New(repository.NewTransactionManager(db)).Post(ctx, model.Request{
		TenantID: args[1], ClientID: "ledger-opening", Key: args[2],
		Command: model.Command{
			Type: model.Opening, SourceAccountID: args[3], DestinationAccountID: args[4],
			Asset: strings.ToUpper(strings.TrimSpace(args[5])), AmountMinor: amount,
		},
	})
	if err != nil {
		return err
	}
	return json.NewEncoder(os.Stdout).Encode(outcome)
}
