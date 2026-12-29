package usecase

import (
	"context"

	"github.com/charmingruby/gliscor/internal/ledger/model"
	"github.com/charmingruby/gliscor/internal/ledger/repository"
	"github.com/charmingruby/gliscor/internal/shared/customerr"
)

func (u *Usecase) Seed(ctx context.Context, runID string) (model.Outcome, error) {
	tenant := "hurl-" + runID
	opening := tenant + "-opening"
	alice := tenant + "-alice"

	err := u.tx.Transact(ctx, func(repo *repository.PostingRepository) error {
		for _, account := range []model.Account{
			{ID: opening, Asset: "BRL", Counterparty: true},
			{ID: alice, Asset: "BRL"},
			{ID: tenant + "-bob", Asset: "BRL"},
		} {
			if err := repo.CreateAccount(ctx, tenant, account); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return model.Outcome{}, customerr.Internal("provision local accounts", err)
	}

	return u.Post(ctx, model.Request{
		TenantID: tenant, ClientID: "ledger-opening", Key: "seed",
		Command: model.Command{
			Type: model.Opening, SourceAccountID: opening, DestinationAccountID: alice,
			Asset: "BRL", AmountMinor: 10000,
		},
	})
}
