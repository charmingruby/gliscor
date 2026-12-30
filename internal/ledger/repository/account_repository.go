package repository

import (
	"context"

	"github.com/charmingruby/erebor/store/postgrex"

	"github.com/charmingruby/gliscor/internal/ledger/model"
)

type AccountRepository struct {
	statements *postgrex.Statements
}

const (
	lockAccounts  = "lockAccounts"
	updateBalance = "updateBalance"
)

var accountQueries = map[string]string{
	lockAccounts: `SELECT id, asset, available_balance_minor, last_seq, opening_counterparty, daily_debit_limit_minor
		FROM accounts WHERE tenant_id=$1 AND id IN ($2, $3)
		ORDER BY id FOR UPDATE`,
	updateBalance: `UPDATE accounts
		SET posted_balance_minor=$2, available_balance_minor=$2, last_seq=$3 WHERE id=$1`,
}

func NewAccountRepository(db postgrex.Querier) (*AccountRepository, error) {
	statements, err := postgrex.Prepare(db, accountQueries)
	if err != nil {
		return nil, err
	}
	return &AccountRepository{statements: statements}, nil
}

func (r *AccountRepository) Lock(ctx context.Context, tenant string, command model.Command) ([]model.Account, error) {
	return postgrex.Many[model.Account](
		ctx,
		r.statements,
		lockAccounts,
		tenant,
		command.SourceAccountID,
		command.DestinationAccountID,
	)
}

func (r *AccountRepository) UpdateBalance(ctx context.Context, account model.Account, delta int64) error {
	return postgrex.Exec(ctx, r.statements, updateBalance, account.ID, account.Balance+delta, account.Sequence+1)
}
