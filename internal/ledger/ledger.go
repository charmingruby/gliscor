package ledger

import (
	"github.com/go-chi/chi/v5"
	"github.com/jmoiron/sqlx"

	"github.com/charmingruby/gliscor/internal/ledger/http/endpoint"
	"github.com/charmingruby/gliscor/internal/ledger/repository"
	"github.com/charmingruby/gliscor/internal/ledger/usecase"
)

func New(router chi.Router, db *sqlx.DB) {
	endpoint.Register(router, usecase.New(repository.New(db)))
}
