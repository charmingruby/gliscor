package usecase

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"

	"math/rand/v2"
	"time"

	"github.com/charmingruby/gliscor/internal/ledger/model"
	"github.com/charmingruby/gliscor/internal/ledger/repository"
	"github.com/charmingruby/gliscor/internal/shared/core"
	"github.com/charmingruby/gliscor/internal/shared/customerr"
)

type postingIDs struct {
	claim, transaction, debit, credit string
}

func (u *Usecase) Post(ctx context.Context, req model.Request) (model.Outcome, error) {
	canonical, err := json.Marshal(canonicalCommand(req.Command))
	if err != nil {
		return model.Outcome{}, customerr.Internal("encode posting command", err)
	}

	hash := sha256.Sum256(canonical)
	ids := postingIDs{claim: core.NewID(), transaction: core.NewID(), debit: core.NewID(), credit: core.NewID()}
	for attempt := 0; ; attempt++ {
		outcome, err := u.attempt(ctx, req, ids, hash[:])
		if !repository.IsSerializationFailure(err) || attempt == 3 {
			return outcome, postingError(outcome, err)
		}

		timer := time.NewTimer(time.Duration(1+rand.IntN(10<<attempt)) * time.Millisecond)
		select {
		case <-ctx.Done():
			timer.Stop()
			return model.Outcome{}, postingError(model.Outcome{}, ctx.Err())
		case <-timer.C:
		}
	}
}

func (u *Usecase) attempt(ctx context.Context, req model.Request, ids postingIDs, hash []byte) (model.Outcome, error) {
	var outcome model.Outcome
	err := u.tx.Transact(ctx, func(repo *repository.PostingRepository) error {
		claimed, err := repo.Claim(ctx, req, ids.claim, hash)
		if err != nil {
			return err
		}
		if !claimed {
			saved, err := repo.Replay(ctx, req)
			if err != nil {
				return err
			}
			if saved == nil {
				return errors.New("missing claimed posting outcome")
			}
			if !bytes.Equal(hash, saved.Hash) {
				return customerr.Conflict("idempotency_key_conflict").WithCode("idempotency_key_conflict")
			}
			outcome = saved.Outcome
			return nil
		}

		outcome, err = apply(ctx, repo, req, ids)
		if err != nil {
			return err
		}
		return repo.Finish(ctx, ids.claim, outcome)
	})
	if err != nil {
		return model.Outcome{}, err
	}
	return outcome, nil
}

func postingError(outcome model.Outcome, err error) error {
	switch {
	case customerr.IsType(err, customerr.TypeConflict):
		return err
	case repository.IsUnavailable(err), errors.Is(err, context.Canceled):
		return customerr.New(customerr.TypeUnavailable, "posting unavailable", err).WithCode("posting_unavailable")
	case err != nil:
		return customerr.Internal("post transaction", err)
	case outcome.Code != "":
		return customerr.Validation(outcome.Code).WithCode(outcome.Code)
	default:
		return nil
	}
}

func apply(
	ctx context.Context,
	repo *repository.PostingRepository,
	req model.Request,
	ids postingIDs,
) (model.Outcome, error) {
	cmd := req.Command
	if cmd.SourceAccountID == cmd.DestinationAccountID {
		return model.Outcome{Code: "invalid_command"}, nil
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
	if code := cmd.Decline(source, destination); code != "" {
		return model.Outcome{Code: code}, nil
	}

	return record(ctx, repo, req, ids, source, destination)
}

func record(
	ctx context.Context,
	repo *repository.PostingRepository,
	req model.Request,
	ids postingIDs,
	source, destination model.Account,
) (model.Outcome, error) {
	now := time.Now().UTC().Truncate(time.Microsecond)
	outcome := model.Outcome{
		TransactionID: ids.transaction,
		CommittedAt:   &now,
		AccountVersions: map[string]int64{
			source.ID: source.Sequence + 1, destination.ID: destination.Sequence + 1,
		},
	}

	if err := repo.InsertTransaction(ctx, req, outcome); err != nil {
		return model.Outcome{}, err
	}
	if err := repo.InsertPosting(
		ctx,
		ids.debit,
		ids.transaction,
		req.TenantID,
		source,
		-req.Command.AmountMinor,
	); err != nil {
		return model.Outcome{}, err
	}
	if err := repo.InsertPosting(
		ctx,
		ids.credit,
		ids.transaction,
		req.TenantID,
		destination,
		req.Command.AmountMinor,
	); err != nil {
		return model.Outcome{}, err
	}

	return outcome, nil
}

// Keep the canonical keys and order stable for already persisted hashes.
type canonicalCommand struct {
	Type                 string `json:"type"`
	SourceAccountID      string `json:"source_account_id"`
	DestinationAccountID string `json:"destination_account_id"`
	Asset                string `json:"asset"`
	BusinessReference    string `json:"business_reference,omitempty"`
	AmountMinor          int64  `json:"amount_minor"`
}
