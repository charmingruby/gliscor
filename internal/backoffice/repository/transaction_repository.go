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
	findTransaction: `SELECT id, tenant_id, type, business_reference, committed_at, original_transaction_id,
		(SELECT COALESCE(jsonb_agg(to_jsonb(p) - ARRAY['tenant_id', 'transaction_id']
			ORDER BY p.account_id, p.account_seq), '[]')
		 FROM posting p WHERE tenant_id = $1 AND transaction_id = $2) AS postings
		FROM transactions WHERE tenant_id = $1 AND id = $2`,
	listTransactions: `SELECT id, tenant_id, type, business_reference, committed_at, original_transaction_id
		FROM transactions
		WHERE tenant_id = $1
			AND committed_at >= COALESCE($2::timestamptz, '-infinity')
			AND committed_at < COALESCE($3::timestamptz, 'infinity')
			AND (committed_at, id) < (COALESCE($4::timestamptz, 'infinity'), $5)
			AND ($6 = '' OR type = $6)
			AND ($7 = '' OR id IN (SELECT transaction_id FROM posting WHERE tenant_id = $1 AND account_id = $7))
		ORDER BY committed_at DESC, id DESC
		LIMIT $8`,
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
	return postgrex.Many[model.Transaction](
		ctx, r.stmts, listTransactions,
		filter.TenantID, filter.From, filter.To, filter.CursorAt,
		filter.CursorID, filter.Type, filter.AccountID, filter.Limit,
	)
}
