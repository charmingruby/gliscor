package repository

import (
	"context"

	"github.com/charmingruby/erebor/store/postgrex"

	"github.com/charmingruby/gliscor/internal/ledger/model"
)

type TransactionRepository struct {
	statements *postgrex.Statements
}

const (
	insertTransaction = "insertTransaction"
)

var transactionQueries = map[string]string{
	insertTransaction: `INSERT INTO transactions (id, tenant_id, type, business_reference, committed_at, original_transaction_id)
		VALUES ($1,$2,$3,NULLIF($4,''),$5,NULLIF($6,''))`,
}

func NewTransactionRepository(db postgrex.Querier) (*TransactionRepository, error) {
	statements, err := postgrex.Prepare(db, transactionQueries)
	if err != nil {
		return nil, err
	}
	return &TransactionRepository{statements: statements}, nil
}

func (r *TransactionRepository) Create(
	ctx context.Context,
	tenantID string,
	command model.Command,
	outcome model.Outcome,
) error {
	return postgrex.Exec(ctx, r.statements, insertTransaction, outcome.TransactionID, tenantID, command.Type,
		command.BusinessReference, outcome.CommittedAt, command.OriginalTransactionID)
}
