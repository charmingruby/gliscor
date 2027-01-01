package query

import (
	"context"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/charmingruby/gliscor/internal/query/http/endpoint"
	"github.com/charmingruby/gliscor/internal/query/repository"
	"github.com/charmingruby/gliscor/internal/query/usecase"
)

func New(router chi.Router, db *mongo.Database) {
	balanceRepo := repository.NewBalanceRepository(db)
	postingRepo := repository.NewPostingRepository(db)
	endpoint.New(router, usecase.New(balanceRepo, postingRepo))

	router.Get("/readyz", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()

		if err := db.Client().Ping(ctx, nil); err != nil {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}

		w.WriteHeader(http.StatusOK)
	})
}
