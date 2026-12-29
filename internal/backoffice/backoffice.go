package backoffice

import (
	"context"
	"net/http"
	"time"

	"github.com/charmingruby/erebor/store/postgrex"
	"github.com/go-chi/chi/v5"

	"github.com/charmingruby/gliscor/internal/backoffice/repository"
)

func RegisterReadiness(router chi.Router, db postgrex.Querier) error {
	repo, err := repository.NewReplicaRepository(db)
	if err != nil {
		return err
	}

	router.Get("/readyz", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()

		replica, err := repo.InRecovery(ctx)
		if err != nil || !replica {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}

		w.WriteHeader(http.StatusOK)
	})
	return nil
}
