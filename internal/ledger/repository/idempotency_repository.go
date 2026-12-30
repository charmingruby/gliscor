package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"

	"github.com/charmingruby/erebor/store/postgrex"

	"github.com/charmingruby/gliscor/internal/ledger/model"
)

type IdempotencyRepository struct {
	statements *postgrex.Statements
}

const (
	claimKey    = "claimKey"
	readOutcome = "readOutcome"
	finishKey   = "finishKey"
)

var idempotencyQueries = map[string]string{
	claimKey: `INSERT INTO idempotency
		(id, tenant_id, client_id, idempotency_key, request_hash, outcome_type, outcome_payload)
		VALUES ($1, $2, $3, $4, $5, 'declined', '{}')
		ON CONFLICT (tenant_id, client_id, idempotency_key) DO NOTHING
		RETURNING true`,
	readOutcome: `SELECT request_hash, outcome_payload FROM idempotency
		WHERE tenant_id=$1 AND client_id=$2 AND idempotency_key=$3`,
	finishKey: `UPDATE idempotency SET outcome_type=$2, outcome_payload=$3 WHERE id=$1`,
}

func NewIdempotencyRepository(db postgrex.Querier) (*IdempotencyRepository, error) {
	statements, err := postgrex.Prepare(db, idempotencyQueries)
	if err != nil {
		return nil, err
	}
	return &IdempotencyRepository{statements: statements}, nil
}

func (r *IdempotencyRepository) Claim(
	ctx context.Context,
	tenantID, clientID, key, id string,
	hash []byte,
) (bool, error) {
	claimed, err := postgrex.ExecReturning[bool](
		ctx, r.statements, claimKey, id, tenantID, clientID, key, hash,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	return claimed, err
}

type storedOutcome struct {
	Hash    []byte `db:"request_hash"`
	Payload []byte `db:"outcome_payload"`
}

type Replay struct {
	Outcome model.Outcome
	Hash    []byte
}

func (r *IdempotencyRepository) Replay(ctx context.Context, tenantID, clientID, key string) (*Replay, error) {
	row, err := postgrex.One[storedOutcome](ctx, r.statements, readOutcome, tenantID, clientID, key)
	if err != nil || row == nil {
		return nil, err
	}

	var payload model.Outcome
	if err := json.Unmarshal(row.Payload, &payload); err != nil {
		return nil, err
	}

	return &Replay{Hash: row.Hash, Outcome: payload}, nil
}

func (r *IdempotencyRepository) Finish(ctx context.Context, id string, outcome model.Outcome) error {
	payload, err := json.Marshal(outcome)
	if err != nil {
		return err
	}

	kind := "posted"
	if outcome.Code != "" {
		kind = "declined"
	}

	return postgrex.Exec(ctx, r.statements, finishKey, id, kind, string(payload))
}
