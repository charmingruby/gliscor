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

func (u *Usecase) Post(ctx context.Context, req model.Request) (model.Outcome, error) {
	canonical, err := json.Marshal(req.Command)
	if err != nil {
		return model.Outcome{}, customerr.Internal("encode posting command", err)
	}

	hash := sha256.Sum256(canonical)
	claimID, transactionID := core.NewID(), core.NewID()
	debitID, creditID := core.NewID(), core.NewID()

	var outcome model.Outcome
	err = u.tx.Transact(ctx, func(repo *repository.PostingRepository) error {
		claimed, err := repo.Claim(ctx, req, claimID, hash[:])
		if err != nil {
			return err
		}
		if !claimed {
			outcome, err = replay(ctx, repo, req, hash[:])
			return err
		}

		outcome, err = apply(ctx, repo, req, transactionID, debitID, creditID)
		if err != nil {
			return err
		}
		return repo.Finish(ctx, claimID, outcome)
	})
	if err != nil {
		if customerr.IsType(err, customerr.TypeConflict) {
			return model.Outcome{}, err
		}
		if repository.IsUnavailable(err) {
			return model.Outcome{}, customerr.New(customerr.TypeUnavailable, "posting unavailable", err).
				WithCode("posting_unavailable")
		}
		return model.Outcome{}, customerr.Internal("post transaction", err)
	}
	if outcome.Code != "" {
		return outcome, customerr.Validation(outcome.Code).WithCode(outcome.Code)
	}
	return outcome, nil
}

func replay(
	ctx context.Context,
	repo *repository.PostingRepository,
	req model.Request,
	hash []byte,
) (model.Outcome, error) {
	saved, err := repo.Replay(ctx, req)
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

func apply(
	ctx context.Context,
	repo *repository.PostingRepository,
	req model.Request,
	transactionID, debitID, creditID string,
) (model.Outcome, error) {
	cmd := req.Command
	if cmd.SourceAccountID == cmd.DestinationAccountID {
		return model.Outcome{Code: model.ErrInvalidCommand.Error()}, nil
	}

	accounts, err := repo.LockAccounts(ctx, req.TenantID, cmd)
	if err != nil {
		return model.Outcome{}, err
	}
	if len(accounts) != 2 {
		return model.Outcome{Code: "account_not_found"}, nil
	}

	source, destination := accounts[0], accounts[1]
	if destination.ID == cmd.SourceAccountID {
		source, destination = destination, source
	}
	if err := cmd.Decline(source, destination); err != nil {
		return model.Outcome{Code: err.Error()}, nil //nolint:nilerr // Commit the refusal.
	}

	now := time.Now().UTC().Truncate(time.Microsecond)
	outcome := model.Outcome{
		TransactionID: transactionID,
		CommittedAt:   &now,
		AccountVersions: map[string]int64{
			source.ID: source.Sequence + 1, destination.ID: destination.Sequence + 1,
		},
	}

	return outcome, repo.Record(ctx, req, outcome, source, destination, debitID, creditID)
}
