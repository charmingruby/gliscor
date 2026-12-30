package endpoint

import (
	"errors"
	"net/http"

	"github.com/charmingruby/erebor/httpx"
	"github.com/go-chi/chi/v5"

	"github.com/charmingruby/gliscor/internal/backoffice/usecase"
	"github.com/charmingruby/gliscor/internal/shared/customerr"
)

type Endpoint struct {
	uc *usecase.Usecase
}

func New(router chi.Router, uc *usecase.Usecase) {
	endpoint := &Endpoint{uc: uc}

	router.Route("/backoffice", func(router chi.Router) {
		router.Use(requireTenant)
		router.Get("/transactions", endpoint.ListTransactionsV1)
		router.Get("/transactions/{transaction_id}", endpoint.GetTransactionV1)
		router.Get("/accounts/{account_id}", endpoint.GetAccountV1)
	})
	router.Get("/readyz", endpoint.Readiness)
}

func (e *Endpoint) Readiness(w http.ResponseWriter, r *http.Request) {
	if _, err := e.uc.CheckReplica(r.Context()); err != nil {
		customerr.HandleHTTPErr(w, r, err)
		return
	}

	w.WriteHeader(http.StatusOK)
}

func requireTenant(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Tenant-ID") == "" {
			httpx.WriteBadRequest(w, r, errors.New("X-Tenant-ID is required"))
			return
		}

		next.ServeHTTP(w, r)
	})
}
