package usecase

import (
	"context"

	"github.com/charmingruby/gliscor/internal/backoffice/model"
	"github.com/charmingruby/gliscor/internal/shared/customerr"
)

type GetTransactionOutput struct {
	Transaction *model.Transaction `json:"transaction"`
	Replica     *model.Replica     `json:"replica"`
}

func (u *Usecase) GetTransaction(ctx context.Context, tenantID, transactionID string) (*GetTransactionOutput, error) {
	replica, err := u.CheckReplica(ctx)
	if err != nil {
		return nil, err
	}

	transaction, err := u.transactions.Find(ctx, tenantID, transactionID)
	if err != nil {
		return nil, replicaNotReady(err)
	}

	if transaction == nil {
		return nil, customerr.NotFound("transaction not found")
	}

	return &GetTransactionOutput{Transaction: transaction, Replica: replica}, nil
}
