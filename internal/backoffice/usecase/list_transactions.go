package usecase

import (
	"context"

	"github.com/charmingruby/gliscor/internal/backoffice/model"
	"github.com/charmingruby/gliscor/internal/shared/customerr"
)

func (u *Usecase) ListTransactions(
	ctx context.Context,
	filter model.TransactionFilter,
) ([]model.Transaction, error) {
	transactions, err := u.transactionRepo.List(ctx, filter)
	if err != nil {
		return nil, customerr.Internal("list transactions", err)
	}

	return transactions, nil
}
