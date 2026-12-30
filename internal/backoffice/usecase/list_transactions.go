package usecase

import (
	"context"

	"github.com/charmingruby/gliscor/internal/backoffice/model"
)

type ListTransactionsOutput struct {
	Replica      *model.Replica      `json:"replica"`
	NextCursor   string              `json:"next_cursor,omitempty"`
	Transactions []model.Transaction `json:"transactions"`
}

func (u *Usecase) ListTransactions(
	ctx context.Context,
	filter model.TransactionFilter,
) (*ListTransactionsOutput, error) {
	replica, err := u.CheckReplica(ctx)
	if err != nil {
		return nil, err
	}

	transactions, err := u.transactions.List(ctx, filter)
	if err != nil {
		return nil, replicaNotReady(err)
	}

	output := &ListTransactionsOutput{Transactions: transactions, Replica: replica}
	if len(transactions) > filter.Limit {
		output.Transactions = transactions[:filter.Limit]
		output.NextCursor = output.Transactions[filter.Limit-1].ID
	}

	return output, nil
}
