package endpoint

import (
	"errors"
	"net/http"

	"github.com/charmingruby/erebor/httpx"
	"github.com/go-chi/chi/v5"

	"github.com/charmingruby/gliscor/internal/query/usecase"
)

type Endpoint struct {
	uc *usecase.Usecase
}

func New(router chi.Router, uc *usecase.Usecase) {
	endpoint := &Endpoint{uc: uc}

	router.Route("/accounts/{account_id}", func(router chi.Router) {
		router.Use(requireTenant)
		router.Get("/balance", endpoint.GetBalanceV1)
		router.Get("/statement", endpoint.GetStatementV1)
	})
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
