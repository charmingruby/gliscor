package repository

import (
	"context"
	"encoding/json"

	"github.com/charmingruby/erebor/store/postgrex"

	"github.com/charmingruby/gliscor/internal/ledger/model"
)

type PostingRepository struct {
	statements *postgrex.Statements
}

const (
	createAccount     = "createAccount"
	claimKey          = "claimKey"
	readOutcome       = "readOutcome"
	finishKey         = "finishKey"
	lockAccounts      = "lockAccounts"
	insertTransaction = "insertTransaction"
	insertPosting     = "insertPosting"
	updateBalance     = "updateBalance"
)

func NewPostingRepository(db postgrex.Querier) (*PostingRepository, error) {
	stmts, err := postgrex.Prepare(db, map[string]string{
		createAccount: `INSERT INTO accounts (id, tenant_id, asset, opening_counterparty)
 VALUES ($1,$2,$3,$4) ON CONFLICT (id) DO NOTHING`,
		claimKey: `WITH claim AS (INSERT INTO idempotency
		(id, tenant_id, client_id, idempotency_key, request_hash, outcome_type, outcome_payload)
		VALUES ($1, $2, $3, $4, $5, 'declined', '{}')
		ON CONFLICT (tenant_id, client_id, idempotency_key) DO NOTHING RETURNING 1) SELECT EXISTS (SELECT FROM claim)`,
		readOutcome: `SELECT request_hash, outcome_payload FROM idempotency
		WHERE tenant_id=$1 AND client_id=$2 AND idempotency_key=$3`,
		finishKey: `UPDATE idempotency SET outcome_type=$2, outcome_payload=$3 WHERE id=$1`,
		lockAccounts: `SELECT id, asset, available_balance_minor, last_seq, opening_counterparty
		FROM accounts WHERE tenant_id=$1 AND (id=$2 OR id=$3)
		ORDER BY id FOR UPDATE`,
		insertTransaction: `INSERT INTO transactions (id, tenant_id, type, business_reference, committed_at)
		VALUES ($1,$2,$3,NULLIF($4,''),$5)`,
		insertPosting: `INSERT INTO posting
		(id,tenant_id,account_id,account_seq,transaction_id,asset,amount_minor)
		VALUES ($1,$2,$3,$4,$5,$6,$7)`,
		updateBalance: `UPDATE accounts
		SET posted_balance_minor=$2, available_balance_minor=$2, last_seq=$3 WHERE id=$1`,
	})
	if err != nil {
		return nil, err
	}
	return &PostingRepository{statements: stmts}, nil
}

func (r *PostingRepository) Claim(ctx context.Context, req model.Request, id string, hash []byte) (bool, error) {
	return postgrex.ExecReturning[bool](ctx, r.statements, claimKey, id, req.TenantID, req.ClientID, req.Key, hash)
}

type storedOutcome struct {
	Hash    []byte `db:"request_hash"`
	Payload []byte `db:"outcome_payload"`
}

type Replay struct {
	Outcome model.Outcome
	Hash    []byte
}

func (r *PostingRepository) Replay(ctx context.Context, req model.Request) (*Replay, error) {
	row, err := postgrex.One[storedOutcome](ctx, r.statements, readOutcome, req.TenantID, req.ClientID, req.Key)
	if err != nil || row == nil {
		return nil, err
	}

	var payload model.Outcome
	if err := json.Unmarshal(row.Payload, &payload); err != nil {
		return nil, err
	}

	return &Replay{Hash: row.Hash, Outcome: payload}, nil
}

func (r *PostingRepository) Finish(ctx context.Context, id string, outcome model.Outcome) error {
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

func (r *PostingRepository) LockAccounts(
	ctx context.Context,
	tenant string,
	cmd model.Command,
) ([]model.Account, error) {
	return postgrex.Many[model.Account](
		ctx,
		r.statements,
		lockAccounts,
		tenant,
		cmd.SourceAccountID,
		cmd.DestinationAccountID,
	)
}

func (r *PostingRepository) insertTransaction(ctx context.Context, req model.Request, outcome model.Outcome) error {
	return postgrex.Exec(ctx, r.statements, insertTransaction, outcome.TransactionID, req.TenantID, req.Command.Type,
		req.Command.BusinessReference, outcome.CommittedAt)
}

func (r *PostingRepository) insertPosting(
	ctx context.Context, postingID, transactionID, tenant string, account model.Account, delta int64,
) error {
	if err := postgrex.Exec(ctx, r.statements, insertPosting, postingID, tenant, account.ID,
		account.Sequence+1, transactionID, account.Asset, delta); err != nil {
		return err
	}

	return postgrex.Exec(ctx, r.statements, updateBalance, account.ID, account.Balance+delta, account.Sequence+1)
}

func (r *PostingRepository) Record(
	ctx context.Context, req model.Request, outcome model.Outcome, source, destination model.Account,
	debitID, creditID string,
) error {
	if err := r.insertTransaction(ctx, req, outcome); err != nil {
		return err
	}
	if err := r.insertPosting(
		ctx,
		debitID,
		outcome.TransactionID,
		req.TenantID,
		source,
		-req.Command.AmountMinor,
	); err != nil {
		return err
	}
	return r.insertPosting(ctx, creditID, outcome.TransactionID, req.TenantID, destination, req.Command.AmountMinor)
}

func (r *PostingRepository) CreateAccount(ctx context.Context, tenant string, account model.Account) error {
	return postgrex.Exec(ctx, r.statements, createAccount, account.ID, tenant, account.Asset, account.Counterparty)
}
