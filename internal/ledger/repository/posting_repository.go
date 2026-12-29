package repository

import (
	"context"
	"encoding/json"
	"time"

	"github.com/charmingruby/erebor/store/postgrex"

	"github.com/charmingruby/gliscor/internal/ledger/model"
)

type PostingRepository struct {
	statements *postgrex.Statements
}

const (
	claimKey          = "claimKey"
	readOutcome       = "readOutcome"
	finishKey         = "finishKey"
	lockAccounts      = "lockAccounts"
	insertTransaction = "insertTransaction"
	insertPosting     = "insertPosting"
	updateBalance     = "updateBalance"
	verifyJournal     = "verifyJournal"
)

func NewPostingRepository(db postgrex.Querier) (*PostingRepository, error) {
	stmts, err := postgrex.Prepare(db, map[string]string{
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
		verifyJournal: `
		WITH account_totals AS (
		    SELECT account_id, sum(amount_minor) AS balance, count(*) AS sequence,
		           max(account_seq) AS max_sequence
		    FROM posting GROUP BY account_id
		), transaction_totals AS (
		    SELECT transaction_id, asset, sum(amount_minor) AS balance, count(*) AS entries
		    FROM posting GROUP BY transaction_id, asset
		)
		SELECT EXISTS (
		    SELECT 1 FROM accounts a LEFT JOIN account_totals p ON p.account_id=a.id
		    WHERE a.posted_balance_minor <> coalesce(p.balance,0)
		       OR a.available_balance_minor <> coalesce(p.balance,0)
		       OR a.last_seq <> coalesce(p.sequence,0)
		       OR a.last_seq <> coalesce(p.max_sequence,0)
		) OR EXISTS (
		    SELECT 1 FROM transactions t
		    LEFT JOIN transaction_totals p ON p.transaction_id=t.id
		    GROUP BY t.id
		    HAVING count(p.asset) <> 1 OR bool_or(p.balance <> 0 OR p.entries < 2)
		) AS mismatch`,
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

type outcomePayload struct {
	TransactionID   string           `json:"transaction_id,omitempty"`
	CommittedAt     *time.Time       `json:"committed_at,omitempty"`
	AccountVersions map[string]int64 `json:"account_versions,omitempty"`
	Code            string           `json:"code,omitempty"`
}

func (r *PostingRepository) Replay(ctx context.Context, req model.Request) (*Replay, error) {
	row, err := postgrex.One[storedOutcome](ctx, r.statements, readOutcome, req.TenantID, req.ClientID, req.Key)
	if err != nil || row == nil {
		return nil, err
	}

	var payload outcomePayload
	if err := json.Unmarshal(row.Payload, &payload); err != nil {
		return nil, err
	}

	return &Replay{Hash: row.Hash, Outcome: model.Outcome(payload)}, nil
}

func (r *PostingRepository) Finish(ctx context.Context, id string, outcome model.Outcome) error {
	payload, err := json.Marshal(outcomePayload(outcome))
	if err != nil {
		return err
	}

	kind := "posted"
	if outcome.Code != "" {
		kind = "declined"
	}

	return postgrex.Exec(ctx, r.statements, finishKey, id, kind, string(payload))
}

type accountRow struct {
	ID           string `db:"id"`
	Asset        string `db:"asset"`
	Balance      int64  `db:"available_balance_minor"`
	Sequence     int64  `db:"last_seq"`
	Counterparty bool   `db:"opening_counterparty"`
}

func (r *PostingRepository) LockAccounts(
	ctx context.Context,
	tenant string,
	cmd model.Command,
) ([]model.Account, error) {
	rows, err := postgrex.Many[accountRow](
		ctx,
		r.statements,
		lockAccounts,
		tenant,
		cmd.SourceAccountID,
		cmd.DestinationAccountID,
	)
	if err != nil {
		return nil, err
	}

	accounts := make([]model.Account, 0, len(rows))
	for _, row := range rows {
		accounts = append(accounts, model.Account(row))
	}
	return accounts, nil
}

func (r *PostingRepository) InsertTransaction(ctx context.Context, req model.Request, outcome model.Outcome) error {
	return postgrex.Exec(ctx, r.statements, insertTransaction, outcome.TransactionID, req.TenantID, req.Command.Type,
		req.Command.BusinessReference, outcome.CommittedAt)
}

func (r *PostingRepository) InsertPosting(
	ctx context.Context, postingID, transactionID, tenant string, account model.Account, delta int64,
) error {
	if err := postgrex.Exec(ctx, r.statements, insertPosting, postingID, tenant, account.ID,
		account.Sequence+1, transactionID, account.Asset, delta); err != nil {
		return err
	}

	return postgrex.Exec(ctx, r.statements, updateBalance, account.ID, account.Balance+delta, account.Sequence+1)
}
