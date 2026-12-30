package backoffice

import (
	"github.com/charmingruby/erebor/store/postgrex"
	"github.com/go-chi/chi/v5"

	"github.com/charmingruby/gliscor/internal/backoffice/http/endpoint"
	"github.com/charmingruby/gliscor/internal/backoffice/repository"
	"github.com/charmingruby/gliscor/internal/backoffice/usecase"
)

func New(router chi.Router, db postgrex.Querier) error {
	replicas, err := repository.NewReplicaRepository(db)
	if err != nil {
		return err
	}

	accounts, err := repository.NewAccountRepository(db)
	if err != nil {
		return err
	}

	transactions, err := repository.NewTransactionRepository(db)
	if err != nil {
		return err
	}

	endpoint.New(router, usecase.New(replicas, accounts, transactions))
	return nil
}
