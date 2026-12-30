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
	err = u.txManager.Transact(ctx, func(tx repository.Transaction) error {
		claimed, err := tx.Idempotency.Claim(ctx, request, claimID, hash[:])
		if err != nil {
			return err
		}
		if !claimed {
			outcome, err = u.replayPostingOutcome(ctx, tx.Idempotency, request, hash[:])
			return err
		}

		outcome, err = u.validateAndPost(ctx, tx, request, transactionID, debitID, creditID)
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
	}

	return outcome, nil
}

func (u *Usecase) replayPostingOutcome(
	ctx context.Context,
	idempotencyRepo *repository.IdempotencyRepository,
	request model.Request,
	hash []byte,
) (model.Outcome, error) {
	saved, err := idempotencyRepo.Replay(ctx, request)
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

func (u *Usecase) validateAndPost(
	ctx context.Context,
	tx repository.Transaction,
	request model.Request,
	transactionID, debitID, creditID string,
) (model.Outcome, error) {
	command := request.Command
	if command.Type == model.Reversal {
		code, err := u.prepareReversal(ctx, tx.Postings, request.TenantID, &command)
		if err != nil || code != "" {
			return model.Outcome{Code: code}, err
		}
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

	postedAt := time.Now().UTC().Truncate(time.Microsecond)
	code, err := u.checkDailyDebitLimit(ctx, tx.Postings, request, source, postedAt)
	if err != nil || code != "" {
		return model.Outcome{Code: code}, err
	}

	outcome := model.Outcome{
		TransactionID: transactionID,
		CommittedAt:   &postedAt,
		AccountVersions: map[string]int64{
			source.ID:      source.Sequence + 1,
			destination.ID: destination.Sequence + 1,
		},
	}

	return outcome, u.recordPosting(ctx, tx, request, outcome, source, destination, debitID, creditID)
}

func (u *Usecase) checkDailyDebitLimit(
	ctx context.Context,
	postingRepo *repository.PostingRepository,
	request model.Request,
	source model.Account,
	postedAt time.Time,
) (string, error) {
	if request.Command.Type != model.Transfer || source.DailyDebitLimitMinor == nil {
		return "", nil
	}

	windowStart := postedAt.Truncate(24 * time.Hour)
	exceeded, err := postingRepo.ExceedsDailyDebitLimit(
		ctx, request.TenantID, source.ID, windowStart, request.Command.AmountMinor, *source.DailyDebitLimitMinor,
	)
	if err != nil {
		return "", err
	}
	if exceeded {
		return "daily_debit_limit_exceeded", nil
	}

	return "", nil
}

func (u *Usecase) recordPosting(
	ctx context.Context,
	tx repository.Transaction,
	request model.Request,
	outcome model.Outcome,
	source, destination model.Account,
	debitID, creditID string,
) error {
	if err := tx.Transactions.Create(ctx, request, outcome); err != nil {
		return err
	}

	amount := request.Command.AmountMinor
	if err := tx.Postings.Create(
		ctx, debitID, outcome.TransactionID, request.TenantID, source, -amount,
	); err != nil {
		return err
	}

	if err := tx.Accounts.UpdateBalance(ctx, source, -amount); err != nil {
		return err
	}

	if err := tx.Postings.Create(
		ctx, creditID, outcome.TransactionID, request.TenantID, destination, amount,
	); err != nil {
		return err
	}

	return tx.Accounts.UpdateBalance(ctx, destination, amount)
}

func (u *Usecase) prepareReversal(
	ctx context.Context,
	postingRepo *repository.PostingRepository,
	tenantID string,
	command *model.Command,
) (string, error) {
	original, err := postingRepo.OriginalTransfer(ctx, tenantID, command.OriginalTransactionID)
	if err != nil {
		return "", err
	}
	if len(original) != 2 {
		return "original_transfer_not_found", nil
	}

	originalDebit, originalCredit := original[0], original[1]
	reversedAmount, err := postingRepo.ReversedAmount(ctx, tenantID, command.OriginalTransactionID)
	if err != nil {
		return "", err
	}
	if command.AmountMinor > originalCredit.AmountMinor-reversedAmount {
		return "reversal_exceeds_original", nil
	}

	command.SourceAccountID = originalCredit.AccountID
	command.DestinationAccountID = originalDebit.AccountID
	command.Asset = originalCredit.Asset
	return "", nil
}
