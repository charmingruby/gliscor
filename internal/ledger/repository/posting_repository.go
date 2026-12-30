package repository

import (
	"context"
	"time"

	"github.com/charmingruby/erebor/store/postgrex"

	"github.com/charmingruby/gliscor/internal/ledger/model"
)

type PostingRepository struct {
	statements *postgrex.Statements
}

const (
	insertPosting            = "insertPosting"
	originalTransferPostings = "originalTransferPostings"
	sumReversedAmount        = "sumReversedAmount"
	checkDailyDebitLimit     = "checkDailyDebitLimit"
)

var postingQueries = map[string]string{
	insertPosting: `INSERT INTO posting
		(id,tenant_id,account_id,account_seq,transaction_id,asset,amount_minor)
		VALUES ($1,$2,$3,$4,$5,$6,$7)`,
	originalTransferPostings: `SELECT p.account_id, p.asset, p.amount_minor
		FROM posting p
		JOIN transactions t ON t.tenant_id = p.tenant_id AND t.id = p.transaction_id
		WHERE p.tenant_id = $1 AND p.transaction_id = $2 AND t.type = 'transfer'
		ORDER BY p.amount_minor`,
	sumReversedAmount: `SELECT COALESCE(SUM(p.amount_minor), 0)::bigint AS amount_minor
		FROM transactions t
		JOIN posting p ON p.tenant_id = t.tenant_id AND p.transaction_id = t.id
		WHERE t.tenant_id = $1 AND t.original_transaction_id = $2 AND t.type = 'reversal'
			AND p.amount_minor > 0`,
	checkDailyDebitLimit: `SELECT COALESCE(SUM(-p.amount_minor::numeric), 0) + $5::bigint > $6::bigint AS exceeded
		FROM transactions t
		JOIN posting p ON p.tenant_id = t.tenant_id AND p.transaction_id = t.id
		WHERE t.tenant_id = $1 AND p.account_id = $2 AND t.type = 'transfer'
			AND t.committed_at >= $3 AND t.committed_at < $4 AND p.amount_minor < 0`,
}

func NewPostingRepository(db postgrex.Querier) (*PostingRepository, error) {
	statements, err := postgrex.Prepare(db, postingQueries)
	if err != nil {
		return nil, err
	}
	return &PostingRepository{statements: statements}, nil
}

func (r *PostingRepository) Create(
	ctx context.Context,
	id, transactionID, tenant string,
	account model.Account,
	delta int64,
) error {
	return postgrex.Exec(
		ctx,
		r.statements,
		insertPosting,
		id,
		tenant,
		account.ID,
		account.Sequence+1,
		transactionID,
		account.Asset,
		delta,
	)
}

func (r *PostingRepository) OriginalTransfer(
	ctx context.Context,
	tenantID, transactionID string,
) ([]model.Posting, error) {
	return postgrex.Many[model.Posting](ctx, r.statements, originalTransferPostings, tenantID, transactionID)
}

func (r *PostingRepository) ReversedAmount(ctx context.Context, tenantID, transactionID string) (int64, error) {
	type reversedTotal struct {
		AmountMinor int64 `db:"amount_minor"`
	}

	total, err := postgrex.One[reversedTotal](ctx, r.statements, sumReversedAmount, tenantID, transactionID)
	if err != nil {
		return 0, err
	}
	return total.AmountMinor, nil
}

func (r *PostingRepository) ExceedsDailyDebitLimit(
	ctx context.Context,
	tenantID, accountID string,
	day time.Time,
	amount, limit int64,
) (bool, error) {
	type debitLimitStatus struct {
		Exceeded bool `db:"exceeded"`
	}

	status, err := postgrex.One[debitLimitStatus](
		ctx, r.statements, checkDailyDebitLimit, tenantID, accountID, day, day.AddDate(0, 0, 1), amount, limit,
	)
	if err != nil {
		return false, err
	}
	return status.Exceeded, nil
}
