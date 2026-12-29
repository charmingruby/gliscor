package usecase

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"math"
	"math/rand/v2"
	"time"

	"github.com/jmoiron/sqlx"

	"github.com/charmingruby/gliscor/internal/ledger/model"
	"github.com/charmingruby/gliscor/internal/ledger/repository"
	"github.com/charmingruby/gliscor/internal/shared/core"
)

var ErrKeyConflict = errors.New("idempotency_key_conflict")

type Usecase struct {
	repo *repository.Repository
}

func New(repo *repository.Repository) *Usecase {
	return &Usecase{repo: repo}
}

func (u *Usecase) Post(ctx context.Context, req model.Request) (model.Outcome, error) {
	canonical, err := json.Marshal(req.Command)
	if err != nil {
		return model.Outcome{}, err
	}

	hash := sha256.Sum256(canonical)
	ids := [4]string{core.NewID(), core.NewID(), core.NewID(), core.NewID()}
	for attempt := 0; ; attempt++ {
		outcome, err := u.attempt(ctx, req, ids, hash[:])
		var state interface{ SQLState() string }
		if !errors.As(err, &state) || state.SQLState() != "40001" || attempt == 3 {
			return outcome, err
		}

		timer := time.NewTimer(time.Duration(1+rand.IntN(10<<attempt)) * time.Millisecond)
		select {
		case <-ctx.Done():
			timer.Stop()
			return model.Outcome{}, ctx.Err()
		case <-timer.C:
		}
	}
}

func (u *Usecase) attempt(ctx context.Context, req model.Request, ids [4]string, hash []byte) (model.Outcome, error) {
	tx, err := u.repo.Begin(ctx)
	if err != nil {
		return model.Outcome{}, err
	}
	defer func() { _ = tx.Rollback() }()

	claimed, err := repository.Claim(ctx, tx, req, ids[0], hash)
	if err != nil {
		return model.Outcome{}, err
	}

	var outcome model.Outcome
	if !claimed {
		saved, err := repository.Replay(ctx, tx, req)
		if err != nil {
			return outcome, err
		}
		if !bytes.Equal(hash, saved.Hash) {
			return outcome, ErrKeyConflict
		}

		err = json.Unmarshal(saved.Payload, &outcome)
		return outcome, err
	}

	outcome, err = apply(ctx, tx, req, ids)
	if err != nil {
		return model.Outcome{}, err
	}

	if err := repository.Finish(ctx, tx, ids[0], outcome); err != nil {
		return model.Outcome{}, err
	}
	if err := tx.Commit(); err != nil {
		return model.Outcome{}, err
	}

	return outcome, nil
}

func apply(ctx context.Context, tx *sqlx.Tx, req model.Request, ids [4]string) (model.Outcome, error) {
	cmd := req.Command
	if cmd.AmountMinor <= 0 || cmd.SourceAccountID == cmd.DestinationAccountID ||
		(cmd.Type != model.Transfer && cmd.Type != model.Opening) {
		return model.Outcome{Code: "invalid_command"}, nil
	}

	accounts, err := repository.Accounts(ctx, tx, req.TenantID, cmd)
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
	if code := decline(cmd, source, destination); code != "" {
		return model.Outcome{Code: code}, nil
	}

	return record(ctx, tx, req, ids, source, destination)
}

func record(
	ctx context.Context, tx *sqlx.Tx, req model.Request, ids [4]string, source, destination model.Account,
) (model.Outcome, error) {
	now := time.Now().UTC().Truncate(time.Microsecond)
	outcome := model.Outcome{
		TransactionID: ids[1],
		CommittedAt:   &now,
		AccountVersions: map[string]int64{
			source.ID: source.Sequence + 1, destination.ID: destination.Sequence + 1,
		},
	}

	if err := repository.InsertTransaction(ctx, tx, req, outcome); err != nil {
		return model.Outcome{}, err
	}
	if err := repository.InsertPosting(
		ctx,
		tx,
		ids[2],
		ids[1],
		req.TenantID,
		source,
		-req.Command.AmountMinor,
	); err != nil {
		return model.Outcome{}, err
	}
	if err := repository.InsertPosting(
		ctx,
		tx,
		ids[3],
		ids[1],
		req.TenantID,
		destination,
		req.Command.AmountMinor,
	); err != nil {
		return model.Outcome{}, err
	}

	return outcome, nil
}

func decline(cmd model.Command, source, destination model.Account) string {
	switch {
	case source.Asset != cmd.Asset || destination.Asset != cmd.Asset:
		return "asset_mismatch"
	case destination.Counterparty || source.Counterparty != (cmd.Type == model.Opening):
		return "invalid_account"
	case cmd.Type == model.Opening && destination.Sequence != 0:
		return "account_already_opened"
	case !source.Counterparty && source.Balance < cmd.AmountMinor:
		return "insufficient_funds"
	case source.Balance < math.MinInt64+cmd.AmountMinor || destination.Balance > math.MaxInt64-cmd.AmountMinor ||
		source.Sequence == math.MaxInt64 || destination.Sequence == math.MaxInt64:
		return "numeric_overflow"
	default:
		return ""
	}
}
