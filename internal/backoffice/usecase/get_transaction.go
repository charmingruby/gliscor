package usecase

import (
	"context"

	"github.com/charmingruby/gliscor/internal/backoffice/model"
	"github.com/charmingruby/gliscor/internal/shared/customerr"
)

func (u *Usecase) GetTransaction(ctx context.Context, tenantID, transactionID string) (*model.Transaction, error) {
	transaction, err := u.transactionRepo.Find(ctx, tenantID, transactionID)
	if err != nil {
		return nil, customerr.Internal("get transaction", err)
	}

	if transaction == nil {
		return nil, customerr.NotFound("transaction not found")
	}

	return transaction, nil
}
