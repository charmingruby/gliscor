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
		(SELECT COALESCE(jsonb_agg(to_jsonb(p) ORDER BY p.account_id, p.account_seq), '[]'::jsonb)
		 FROM (
			SELECT id, account_id, account_seq, asset, amount_minor
			FROM posting WHERE tenant_id = t.tenant_id AND transaction_id = t.id
		 ) p) AS postings
		FROM transactions t WHERE t.tenant_id = $1 AND t.id = $2`,
	listTransactions: `SELECT t.id, t.tenant_id, t.type, t.business_reference, t.committed_at, t.original_transaction_id
		FROM transactions t
		WHERE t.tenant_id = $1
			AND ($2 = '' OR EXISTS (
				SELECT 1 FROM posting p
				WHERE p.tenant_id = t.tenant_id AND p.transaction_id = t.id AND p.account_id = $2
			))
			AND ($3 = '' OR t.type = $3)
			AND ($4::timestamptz IS NULL OR t.committed_at >= $4)
			AND ($5::timestamptz IS NULL OR t.committed_at < $5)
			AND ($6 = '' OR (t.committed_at, t.id) < (
				SELECT c.committed_at, c.id FROM transactions c WHERE c.tenant_id = $1 AND c.id = $6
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
