package backoffice

import (
	"github.com/charmingruby/erebor/store/postgrex"
	"github.com/go-chi/chi/v5"

	"github.com/charmingruby/gliscor/internal/backoffice/http/endpoint"
	"github.com/charmingruby/gliscor/internal/backoffice/repository"
	"github.com/charmingruby/gliscor/internal/backoffice/usecase"
)

func New(router chi.Router, db postgrex.Querier) error {
	accountRepo, err := repository.NewAccountRepository(db)
	if err != nil {
		return err
	}

	transactionRepo, err := repository.NewTransactionRepository(db)
	if err != nil {
		return err
	}

	endpoint.New(router, usecase.New(accountRepo, transactionRepo))
	return nil
}
