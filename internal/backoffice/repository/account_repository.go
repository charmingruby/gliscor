package repository

import (
	"context"

	"github.com/charmingruby/erebor/store/postgrex"

	"github.com/charmingruby/gliscor/internal/backoffice/model"
)

const findAccount = "findAccount"

var accountQueries = map[string]string{
	findAccount: `SELECT id, tenant_id, asset, posted_balance_minor, available_balance_minor, last_seq
		FROM accounts WHERE tenant_id = $1 AND id = $2`,
}

type AccountRepository struct {
	stmts *postgrex.Statements
}

func NewAccountRepository(db postgrex.Querier) (*AccountRepository, error) {
	stmts, err := postgrex.Prepare(db, accountQueries)
	if err != nil {
		return nil, err
	}

	return &AccountRepository{stmts: stmts}, nil
}

func (r *AccountRepository) Find(ctx context.Context, tenantID, accountID string) (*model.Account, error) {
	return postgrex.One[model.Account](ctx, r.stmts, findAccount, tenantID, accountID)
}
