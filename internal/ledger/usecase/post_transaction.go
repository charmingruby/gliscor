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

type PostTransactionInput struct {
	TenantID       string
	ClientID       string
	IdempotencyKey string
	Command        model.Command
}

func (u *Usecase) PostTransaction(ctx context.Context, input PostTransactionInput) (model.Outcome, error) {
	commandJSON, err := json.Marshal(input.Command)
	if err != nil {
		return model.Outcome{}, customerr.Internal("encode posting command", err)
	}

	hash := sha256.Sum256(commandJSON)
	claimID, transactionID := core.NewID(), core.NewID()
	debitID, creditID := core.NewID(), core.NewID()

	var outcome model.Outcome
	err = u.txManager.Transact(ctx, func(tx repository.Transaction) error {
		claimed, err := tx.Idempotency.Claim(
			ctx, input.TenantID, input.ClientID, input.IdempotencyKey, claimID, hash[:],
		)
		if err != nil {
			return err
		}
		if !claimed {
			outcome, err = u.replayPostingOutcome(ctx, tx.Idempotency, input, hash[:])
			return err
		}

		command := input.Command
		declineCode, err := u.resolvePostingCommand(ctx, tx.Postings, input.TenantID, &command)
		if err != nil {
			return err
		}

		outcome = model.Outcome{Code: declineCode}
		if declineCode == "" {
			outcome, err = u.postMovement(ctx, tx, input.TenantID, command, transactionID, debitID, creditID)
			if err != nil {
				return err
			}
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
	input PostTransactionInput,
	hash []byte,
) (model.Outcome, error) {
	saved, err := idempotencyRepo.Replay(ctx, input.TenantID, input.ClientID, input.IdempotencyKey)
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

func (u *Usecase) resolvePostingCommand(
	ctx context.Context,
	postingRepo *repository.PostingRepository,
	tenantID string,
	command *model.Command,
) (string, error) {
	if command.Type != model.Reversal {
		return "", nil
	}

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
	remainingAmount := originalCredit.AmountMinor - reversedAmount
	if command.AmountMinor > remainingAmount {
		return "reversal_exceeds_original", nil
	}

	command.SourceAccountID = originalCredit.AccountID
	command.DestinationAccountID = originalDebit.AccountID
	command.Asset = originalCredit.Asset
	return "", nil
}

func (u *Usecase) postMovement(
	ctx context.Context,
	tx repository.Transaction,
	tenantID string,
	command model.Command,
	transactionID, debitID, creditID string,
) (model.Outcome, error) {
	if command.SourceAccountID == command.DestinationAccountID {
		return model.Outcome{Code: model.ErrInvalidCommand.Error()}, nil
	}

	accounts, err := tx.Accounts.Lock(ctx, tenantID, command)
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
	if code := command.DeclineCode(source, destination); code != "" {
		return model.Outcome{Code: code}, nil
	}

	postedAt := time.Now().UTC().Truncate(time.Microsecond)
	exceeded, err := u.checkDailyDebitLimit(ctx, tx.Postings, tenantID, command, source, postedAt)
	if err != nil {
		return model.Outcome{}, err
	}
	if exceeded {
		return model.Outcome{Code: "daily_debit_limit_exceeded"}, nil
	}

	outcome := model.Outcome{
		TransactionID: transactionID,
		CommittedAt:   &postedAt,
		AccountVersions: map[string]int64{
			source.ID:      source.Sequence + 1,
			destination.ID: destination.Sequence + 1,
		},
	}

	return outcome, u.recordPosting(
		ctx, tx, tenantID, command, outcome, source, destination, debitID, creditID,
	)
}

func (u *Usecase) checkDailyDebitLimit(
	ctx context.Context,
	postingRepo *repository.PostingRepository,
	tenantID string,
	command model.Command,
	source model.Account,
	postedAt time.Time,
) (bool, error) {
	if command.Type != model.Transfer || source.DailyDebitLimitMinor == nil {
		return false, nil
	}

	windowStart := postedAt.Truncate(24 * time.Hour)
	return postingRepo.ExceedsDailyDebitLimit(
		ctx, tenantID, source.ID, windowStart, command.AmountMinor, *source.DailyDebitLimitMinor,
	)
}

func (u *Usecase) recordPosting(
	ctx context.Context,
	tx repository.Transaction,
	tenantID string,
	command model.Command,
	outcome model.Outcome,
	source, destination model.Account,
	debitID, creditID string,
) error {
	if err := tx.Transactions.Create(ctx, tenantID, command, outcome); err != nil {
		return err
	}

	amount := command.AmountMinor
	if err := tx.Postings.Create(
		ctx, debitID, outcome.TransactionID, tenantID, source, -amount,
	); err != nil {
		return err
	}

	if err := tx.Accounts.UpdateBalance(ctx, source, -amount); err != nil {
		return err
	}

	if err := tx.Postings.Create(
		ctx, creditID, outcome.TransactionID, tenantID, destination, amount,
	); err != nil {
		return err
	}

	return tx.Accounts.UpdateBalance(ctx, destination, amount)
}
