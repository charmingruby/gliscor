package repository

import (
	"context"

	"github.com/charmingruby/erebor/store/postgrex"

	"github.com/charmingruby/gliscor/internal/ledger/model"
)

type PostingRepository struct {
	statements *postgrex.Statements
}

const (
	insertPosting = "insertPosting"
)

var postingQueries = map[string]string{
	insertPosting: `INSERT INTO posting
		(id,tenant_id,account_id,account_seq,transaction_id,asset,amount_minor)
		VALUES ($1,$2,$3,$4,$5,$6,$7)`,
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
