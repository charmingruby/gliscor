package repository

import (
	"context"

	"github.com/charmingruby/erebor/store/postgrex"

	"github.com/charmingruby/gliscor/internal/backoffice/model"
)

const (
	findTransaction  = "findTransaction"
	listTransactions = "listTransactions"
)

var transactionQueries = map[string]string{
	findTransaction: `SELECT t.id, t.tenant_id, t.type, t.business_reference, t.committed_at, t.original_transaction_id,
		(SELECT COALESCE(jsonb_agg(jsonb_build_object(
			'id', p.id, 'account_id', p.account_id, 'account_seq', p.account_seq,
			'asset', p.asset, 'amount_minor', p.amount_minor
		) ORDER BY p.account_id, p.account_seq), '[]'::jsonb)
		FROM posting p WHERE p.tenant_id = t.tenant_id AND p.transaction_id = t.id) AS postings
		FROM transactions t WHERE t.tenant_id = $1 AND t.id = $2`,
	listTransactions: `SELECT t.id, t.tenant_id, t.type, t.business_reference, t.committed_at, t.original_transaction_id
		FROM transactions t
		WHERE t.tenant_id = $1
			AND t.committed_at >= COALESCE($4::timestamptz, '-infinity')
			AND t.committed_at < COALESCE($5::timestamptz, 'infinity')
			AND (t.committed_at, t.id) < (CASE WHEN $6 = '' THEN 'infinity'::timestamptz ELSE (
				SELECT committed_at FROM transactions WHERE tenant_id = $1 AND id = $6
			) END, $6)
			AND ($3 = '' OR t.type = $3)
			AND ($2 = '' OR EXISTS (
				SELECT 1 FROM posting p
				WHERE p.tenant_id = $1 AND p.transaction_id = t.id AND p.account_id = $2
			))
		ORDER BY t.committed_at DESC, t.id DESC
		LIMIT $7`,
}

type TransactionRepository struct {
	stmts *postgrex.Statements
}

func NewTransactionRepository(db postgrex.Querier) (*TransactionRepository, error) {
	stmts, err := postgrex.Prepare(db, transactionQueries)
	if err != nil {
		return nil, err
	}

	return &TransactionRepository{stmts: stmts}, nil
}

func (r *TransactionRepository) Find(ctx context.Context, tenantID, transactionID string) (*model.Transaction, error) {
	return postgrex.One[model.Transaction](ctx, r.stmts, findTransaction, tenantID, transactionID)
}

func (r *TransactionRepository) List(ctx context.Context, filter model.TransactionFilter) ([]model.Transaction, error) {
	return postgrex.Many[model.Transaction](ctx, r.stmts, listTransactions,
		filter.TenantID, filter.AccountID, filter.Type, filter.From, filter.To, filter.Cursor, filter.Limit+1)
}
