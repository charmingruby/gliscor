package usecase

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"time"

	"github.com/charmingruby/gliscor/internal/ledger/model"
	"github.com/charmingruby/gliscor/internal/ledger/repository"
	"github.com/charmingruby/gliscor/internal/shared/core"
	"github.com/charmingruby/gliscor/internal/shared/customerr"
)

func (u *Usecase) PostTransaction(ctx context.Context, request model.Request) (model.Outcome, error) {
	commandJSON, err := json.Marshal(request.Command)
	if err != nil {
		return model.Outcome{}, customerr.Internal("encode posting command", err)
	}

	hash := sha256.Sum256(commandJSON)
	claimID, transactionID := core.NewID(), core.NewID()
	debitID, creditID := core.NewID(), core.NewID()

	var outcome model.Outcome
	err = u.tx.Transact(ctx, func(tx repository.Transaction) error {
		claimed, err := tx.Idempotency.Claim(ctx, request, claimID, hash[:])
		if err != nil {
			return err
		}
		if !claimed {
			outcome, err = u.replayTransaction(ctx, tx.Idempotency, request, hash[:])
			return err
		}

		outcome, err = u.createTransaction(ctx, tx, request, transactionID, debitID, creditID)
		if err != nil {
			return err
		}
		return tx.Idempotency.Finish(ctx, claimID, outcome)
	})
	switch {
	case customerr.IsType(err, customerr.TypeConflict):
		return model.Outcome{}, err
	case errors.Is(err, repository.ErrCommitUncertain):
		return model.Outcome{}, customerr.New(customerr.TypeUnavailable, "posting unavailable", err).
			WithCode("posting_unavailable")
	case err != nil:
		return model.Outcome{}, customerr.Internal("post transaction", err)
	case outcome.Code != "":
		return outcome, customerr.Validation(outcome.Code).WithCode(outcome.Code)
	default:
		return outcome, nil
	}
}

func (u *Usecase) replayTransaction(
	ctx context.Context,
	repo *repository.IdempotencyRepository,
	request model.Request,
	hash []byte,
) (model.Outcome, error) {
	saved, err := repo.Replay(ctx, request)
	if err != nil {
		return model.Outcome{}, err
	}
	if saved == nil {
		return model.Outcome{}, errors.New("missing claimed posting outcome")
	}
	if !bytes.Equal(hash, saved.Hash) {
		return model.Outcome{}, customerr.Conflict("idempotency_key_conflict").WithCode("idempotency_key_conflict")
	}
	return saved.Outcome, nil
}

func (u *Usecase) createTransaction(
	ctx context.Context,
	tx repository.Transaction,
	request model.Request,
	transactionID, debitID, creditID string,
) (model.Outcome, error) {
	command := request.Command
	if command.Type == model.Reversal {
		original, err := tx.Postings.OriginalTransfer(ctx, request.TenantID, command.OriginalTransactionID)
		if err != nil {
			return model.Outcome{}, err
		}
		if len(original) != 2 {
			return model.Outcome{Code: "original_transfer_not_found"}, nil
		}

		reversed, err := tx.Postings.ReversedAmount(ctx, request.TenantID, command.OriginalTransactionID)
		if err != nil {
			return model.Outcome{}, err
		}
		if command.AmountMinor > original[1].AmountMinor-reversed {
			return model.Outcome{Code: "reversal_exceeds_original"}, nil
		}

		command.SourceAccountID = original[1].AccountID
		command.DestinationAccountID = original[0].AccountID
		command.Asset = original[1].Asset
	}

	if command.SourceAccountID == command.DestinationAccountID {
		return model.Outcome{Code: model.ErrInvalidCommand.Error()}, nil
	}

	accounts, err := tx.Accounts.Lock(ctx, request.TenantID, command)
	if err != nil {
		return model.Outcome{}, err
	}
	if len(accounts) != 2 {
		return model.Outcome{Code: "account_not_found"}, nil
	}

	source, destination := accounts[0], accounts[1]
	if destination.ID == command.SourceAccountID {
		source, destination = destination, source
	}
	switch decline := command.Decline(source, destination); decline {
	case nil:
	default:
		return model.Outcome{Code: decline.Error()}, nil
	}

	now := time.Now().UTC().Truncate(time.Microsecond)
	if command.Type == model.Transfer && source.DailyDebitLimitMinor != nil {
		exceeded, err := tx.Postings.ExceedsDailyDebitLimit(
			ctx, request.TenantID, source.ID, now.Truncate(24*time.Hour),
			command.AmountMinor, *source.DailyDebitLimitMinor,
		)
		if err != nil {
			return model.Outcome{}, err
		}
		if exceeded {
			return model.Outcome{Code: "daily_debit_limit_exceeded"}, nil
		}
	}
	outcome := model.Outcome{
		TransactionID: transactionID,
		CommittedAt:   &now,
		AccountVersions: map[string]int64{
			source.ID: source.Sequence + 1, destination.ID: destination.Sequence + 1,
		},
	}

	if err := tx.Transactions.Create(ctx, request, outcome); err != nil {
		return model.Outcome{}, err
	}

	if err := tx.Postings.Create(
		ctx, debitID, transactionID, request.TenantID, source, -command.AmountMinor,
	); err != nil {
		return model.Outcome{}, err
	}

	if err := tx.Accounts.UpdateBalance(ctx, source, -command.AmountMinor); err != nil {
		return model.Outcome{}, err
	}

	if err := tx.Postings.Create(
		ctx, creditID, transactionID, request.TenantID, destination, command.AmountMinor,
	); err != nil {
		return model.Outcome{}, err
	}

	return outcome, tx.Accounts.UpdateBalance(ctx, destination, command.AmountMinor)
}
