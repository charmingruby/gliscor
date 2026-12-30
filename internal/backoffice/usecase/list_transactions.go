package usecase

import (
	"context"

	"github.com/charmingruby/gliscor/internal/backoffice/model"
	"github.com/charmingruby/gliscor/internal/shared/customerr"
)

type ListTransactionsOutput struct {
	NextCursor   string              `json:"next_cursor,omitempty"`
	Transactions []model.Transaction `json:"transactions"`
}

func (u *Usecase) ListTransactions(
	ctx context.Context,
	filter model.TransactionFilter,
) (*ListTransactionsOutput, error) {
	transactions, err := u.transactionRepo.List(ctx, filter)
	if err != nil {
		return nil, customerr.Internal("list transactions", err)
	}

	output := &ListTransactionsOutput{Transactions: transactions}
	if len(transactions) > filter.Limit {
		output.Transactions = transactions[:filter.Limit]
		output.NextCursor = output.Transactions[filter.Limit-1].ID
	}

	return output, nil
}
