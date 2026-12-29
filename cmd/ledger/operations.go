package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/jmoiron/sqlx"

	"github.com/charmingruby/gliscor/internal/ledger/model"
	"github.com/charmingruby/gliscor/internal/ledger/repository"
	"github.com/charmingruby/gliscor/internal/ledger/usecase"
)

func operation(ctx context.Context, db *sqlx.DB, args []string) error {
	repo := repository.New(db)
	switch args[0] {
	case "verify":
		if len(args) == 1 {
			return repo.Verify(ctx)
		}
	case "open":
		if len(args) != 7 {
			break
		}

		amount, err := strconv.ParseInt(args[6], 10, 64)
		if err != nil || amount <= 0 {
			return errors.New("amount must be a positive integer")
		}

		outcome, err := usecase.New(repo).Post(ctx, model.Request{
			TenantID: args[1], ClientID: "ledger-opening", Key: args[2],
			Command: model.Command{
				Type: model.Opening, SourceAccountID: args[3], DestinationAccountID: args[4],
				Asset: strings.ToUpper(strings.TrimSpace(args[5])), AmountMinor: amount,
			},
		})
		if err != nil {
			return err
		}
		if outcome.Code != "" {
			return fmt.Errorf("opening declined: %s", outcome.Code)
		}

		return json.NewEncoder(os.Stdout).Encode(outcome)
	}

	return errors.New("usage: ledger verify | ledger open TENANT KEY COUNTERPARTY ACCOUNT ASSET AMOUNT")
}
