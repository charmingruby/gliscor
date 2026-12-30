package usecase

import (
	"context"

	"github.com/charmingruby/gliscor/internal/backoffice/model"
	"github.com/charmingruby/gliscor/internal/shared/customerr"
)

type GetAccountOutput struct {
	Account *model.Account `json:"account"`
	Replica *model.Replica `json:"replica"`
}

func (u *Usecase) GetAccount(ctx context.Context, tenantID, accountID string) (*GetAccountOutput, error) {
	replica, err := u.CheckReplica(ctx)
	if err != nil {
		return nil, err
	}

	account, err := u.accounts.Find(ctx, tenantID, accountID)
	if err != nil {
		return nil, replicaNotReady(err)
	}

	if account == nil {
		return nil, customerr.NotFound("account not found")
	}

	return &GetAccountOutput{Account: account, Replica: replica}, nil
}
