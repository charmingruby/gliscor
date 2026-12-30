package usecase

import (
	"context"

	"github.com/charmingruby/gliscor/internal/backoffice/model"
	"github.com/charmingruby/gliscor/internal/shared/customerr"
)

func (u *Usecase) GetAccount(ctx context.Context, tenantID, accountID string) (*model.Account, error) {
	account, err := u.accountRepo.Find(ctx, tenantID, accountID)
	if err != nil {
		return nil, customerr.Internal("get account", err)
	}

	if account == nil {
		return nil, customerr.NotFound("account not found")
	}

	return account, nil
}
