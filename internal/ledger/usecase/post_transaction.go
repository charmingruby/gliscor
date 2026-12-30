package usecase

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"math/big"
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

type postingDecision struct {
	postedAt    time.Time
	declineCode string
	source      model.Account
	destination model.Account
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

		decision, err := u.evaluatePosting(ctx, tx, input)
		if err != nil {
			return err
		}

		outcome = model.Outcome{Code: decision.declineCode}
		if decision.declineCode == "" {
			outcome, err = u.recordPosting(ctx, tx, input, decision, transactionID, debitID, creditID)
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

func (u *Usecase) evaluatePosting(
	ctx context.Context,
	tx repository.Transaction,
	input PostTransactionInput,
) (postingDecision, error) {
	switch input.Command.Type {
	case model.Transfer:
		return u.evaluateTransfer(ctx, tx, input)
	case model.Reversal:
		return u.evaluateReversal(ctx, tx, input)
	case model.Adjustment, model.Opening:
		return u.evaluateAccountPosting(ctx, tx.Accounts, input.TenantID, input.Command)
	default:
		return postingDecision{declineCode: model.ErrInvalidCommand.Error()}, nil
	}
}

func (u *Usecase) evaluateTransfer(
	ctx context.Context,
	tx repository.Transaction,
	input PostTransactionInput,
) (postingDecision, error) {
	decision, err := u.evaluateAccountPosting(ctx, tx.Accounts, input.TenantID, input.Command)
	if err != nil || decision.declineCode != "" {
		return decision, err
	}

	limit := decision.source.DailyDebitLimitMinor
	if limit == nil {
		return decision, nil
	}

	windowStart := decision.postedAt.Truncate(24 * time.Hour)
	totalPosted, err := tx.Postings.TransferDebitsTotal(
		ctx, input.TenantID, decision.source.ID, windowStart, windowStart.AddDate(0, 0, 1),
	)
	if err != nil {
		return postingDecision{}, err
	}
	projectedTotal := new(big.Int).Add(totalPosted, big.NewInt(input.Command.AmountMinor))
	if projectedTotal.Cmp(big.NewInt(*limit)) > 0 {
		return postingDecision{declineCode: "daily_debit_limit_exceeded"}, nil
	}

	return decision, nil
}

func (u *Usecase) evaluateReversal(
	ctx context.Context,
	tx repository.Transaction,
	input PostTransactionInput,
) (postingDecision, error) {
	command := input.Command
	original, err := tx.Postings.OriginalTransfer(ctx, input.TenantID, command.OriginalTransactionID)
	if err != nil {
		return postingDecision{}, err
	}
	if len(original) != 2 {
		return postingDecision{declineCode: "original_transfer_not_found"}, nil
	}

	originalDebit, originalCredit := original[0], original[1]
	reversedAmount, err := tx.Postings.ReversedAmount(ctx, input.TenantID, command.OriginalTransactionID)
	if err != nil {
		return postingDecision{}, err
	}

	remainingAmount := originalCredit.AmountMinor - reversedAmount
	if command.AmountMinor > remainingAmount {
		return postingDecision{declineCode: "reversal_exceeds_original"}, nil
	}

	command.SourceAccountID = originalCredit.AccountID
	command.DestinationAccountID = originalDebit.AccountID
	command.Asset = originalCredit.Asset

	return u.evaluateAccountPosting(ctx, tx.Accounts, input.TenantID, command)
}

func (u *Usecase) evaluateAccountPosting(
	ctx context.Context,
	accountRepo *repository.AccountRepository,
	tenantID string,
	command model.Command,
) (postingDecision, error) {
	if command.SourceAccountID == command.DestinationAccountID {
		return postingDecision{declineCode: model.ErrInvalidCommand.Error()}, nil
	}

	accounts, err := accountRepo.Lock(ctx, tenantID, command)
	if err != nil {
		return postingDecision{}, err
	}
	if len(accounts) != 2 {
		return postingDecision{declineCode: "account_not_found"}, nil
	}

	source, destination := accounts[0], accounts[1]
	if destination.ID == command.SourceAccountID {
		source, destination = destination, source
	}
	if code := command.DeclineCode(source, destination); code != "" {
		return postingDecision{declineCode: code}, nil
	}

	return postingDecision{
		source:      source,
		destination: destination,
		postedAt:    time.Now().UTC().Truncate(time.Microsecond),
	}, nil
}

func (u *Usecase) recordPosting(
	ctx context.Context,
	tx repository.Transaction,
	input PostTransactionInput,
	decision postingDecision,
	transactionID, debitID, creditID string,
) (model.Outcome, error) {
	source, destination := decision.source, decision.destination
	outcome := model.Outcome{
		TransactionID: transactionID,
		CommittedAt:   &decision.postedAt,
		AccountVersions: map[string]int64{
			source.ID:      source.Sequence + 1,
			destination.ID: destination.Sequence + 1,
		},
	}

	if err := tx.Transactions.Create(ctx, input.TenantID, input.Command, outcome); err != nil {
		return model.Outcome{}, err
	}

	amount := input.Command.AmountMinor
	if err := tx.Postings.Create(
		ctx, debitID, transactionID, input.TenantID, source, -amount,
	); err != nil {
		return model.Outcome{}, err
	}

	if err := tx.Accounts.UpdateBalance(ctx, source, -amount); err != nil {
		return model.Outcome{}, err
	}

	if err := tx.Postings.Create(
		ctx, creditID, transactionID, input.TenantID, destination, amount,
	); err != nil {
		return model.Outcome{}, err
	}

	return outcome, tx.Accounts.UpdateBalance(ctx, destination, amount)
}
