package endpoint

import (
	"github.com/go-chi/chi/v5"

	"github.com/charmingruby/gliscor/internal/ledger/usecase"
)

type Endpoint struct {
	uc *usecase.Usecase
}

func New(router chi.Router, uc *usecase.Usecase) {
	endpoint := &Endpoint{uc: uc}
	router.Post("/transactions", endpoint.PostTransactionV1)
}
