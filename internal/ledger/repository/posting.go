package repository

import (
	"context"
	"database/sql"
	"encoding/json"

	"github.com/jmoiron/sqlx"

	"github.com/charmingruby/gliscor/internal/ledger/model"
)

type Repository struct {
	db *sqlx.DB
}

func New(db *sqlx.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Begin(ctx context.Context) (*sqlx.Tx, error) {
	return r.db.BeginTxx(ctx, &sql.TxOptions{Isolation: sql.LevelSerializable})
}

func Claim(ctx context.Context, tx *sqlx.Tx, req model.Request, id string, hash []byte) (bool, error) {
	result, err := tx.ExecContext(ctx, `INSERT INTO idempotency
		(id, tenant_id, client_id, idempotency_key, request_hash, outcome_type, outcome_payload)
		VALUES ($1, $2, $3, $4, $5, 'declined', '{}')
		ON CONFLICT (tenant_id, client_id, idempotency_key) DO NOTHING`,
		id, req.TenantID, req.ClientID, req.Key, hash)
	if err != nil {
		return false, err
	}

	count, err := result.RowsAffected()
	return count == 1, err
}

type StoredOutcome struct {
	Hash    []byte `db:"request_hash"`
	Payload []byte `db:"outcome_payload"`
}

func Replay(ctx context.Context, tx *sqlx.Tx, req model.Request) (StoredOutcome, error) {
	var result StoredOutcome
	err := tx.GetContext(ctx, &result, `SELECT request_hash, outcome_payload FROM idempotency
		WHERE tenant_id=$1 AND client_id=$2 AND idempotency_key=$3`, req.TenantID, req.ClientID, req.Key)
	return result, err
}

func Finish(ctx context.Context, tx *sqlx.Tx, id string, outcome model.Outcome) error {
	payload, err := json.Marshal(outcome)
	if err != nil {
		return err
	}

	kind := "posted"
	if outcome.Code != "" {
		kind = "declined"
	}

	_, err = tx.ExecContext(ctx, `UPDATE idempotency SET outcome_type=$2, outcome_payload=$3 WHERE id=$1`,
		id, kind, string(payload))
	return err
}

func Accounts(ctx context.Context, tx *sqlx.Tx, tenant string, cmd model.Command) ([]model.Account, error) {
	var accounts []model.Account
	err := tx.SelectContext(ctx, &accounts, `SELECT id, asset, available_balance_minor, last_seq, opening_counterparty
		FROM accounts WHERE tenant_id=$1 AND (id=$2 OR id=$3)
		ORDER BY id FOR UPDATE`, tenant, cmd.SourceAccountID, cmd.DestinationAccountID)
	return accounts, err
}

func InsertTransaction(ctx context.Context, tx *sqlx.Tx, req model.Request, outcome model.Outcome) error {
	_, err := tx.ExecContext(ctx, `INSERT INTO transactions (id, tenant_id, type, business_reference, committed_at)
		VALUES ($1,$2,$3,NULLIF($4,''),$5)`, outcome.TransactionID, req.TenantID, req.Command.Type,
		req.Command.BusinessReference, outcome.CommittedAt)
	return err
}

func InsertPosting(
	ctx context.Context,
	tx *sqlx.Tx,
	postingID, transactionID, tenant string,
	account model.Account,
	delta int64,
) error {
	_, err := tx.ExecContext(ctx, `INSERT INTO posting
		(id,tenant_id,account_id,account_seq,transaction_id,asset,amount_minor)
		VALUES ($1,$2,$3,$4,$5,$6,$7)`,
		postingID, tenant, account.ID, account.Sequence+1, transactionID, account.Asset, delta)
	if err != nil {
		return err
	}

	_, err = tx.ExecContext(ctx, `UPDATE accounts
		SET posted_balance_minor=$2, available_balance_minor=$2, last_seq=$3 WHERE id=$1`,
		account.ID, account.Balance+delta, account.Sequence+1)
	return err
}
