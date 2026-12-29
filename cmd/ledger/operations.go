package main

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/jmoiron/sqlx"

	"github.com/charmingruby/gliscor/internal/ledger/model"
	"github.com/charmingruby/gliscor/internal/ledger/repository"
	"github.com/charmingruby/gliscor/internal/ledger/usecase"
)

func operation(ctx context.Context, db *sqlx.DB, args []string) error {
	switch args[0] {
	case "verify":
		if len(args) == 1 {
			repo, err := repository.NewPostingRepository(db)
			if err != nil {
				return err
			}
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
		return json.NewEncoder(os.Stdout).Encode(openingResponse{
			TransactionID: outcome.TransactionID, CommittedAt: outcome.CommittedAt,
			AccountVersions: outcome.AccountVersions,
		})
	}

	return errors.New("usage: ledger verify | ledger open TENANT KEY COUNTERPARTY ACCOUNT ASSET AMOUNT")
}

type openingResponse struct {
	CommittedAt     *time.Time       `json:"committed_at"`
	AccountVersions map[string]int64 `json:"account_versions"`
	TransactionID   string           `json:"transaction_id"`
}
