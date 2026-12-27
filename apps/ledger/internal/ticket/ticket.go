package ticket

import (
	"github.com/go-chi/chi/v5"
	"github.com/jmoiron/sqlx"

	"github.com/charmingruby/gliscor/apps/ledger/internal/ticket/client/notifier"
	"github.com/charmingruby/gliscor/apps/ledger/internal/ticket/http/endpoint"
	"github.com/charmingruby/gliscor/apps/ledger/internal/ticket/public"
	"github.com/charmingruby/gliscor/apps/ledger/internal/ticket/repository"
	"github.com/charmingruby/gliscor/apps/ledger/internal/ticket/usecase"
)

func New(r chi.Router, db *sqlx.DB) error {
	ticketRepo, err := repository.NewTicketRepository(db)
	if err != nil {
		return err
	}

	uc := usecase.New(ticketRepo, repository.NewTransactionManager(db), notifier.NewConsole())

	endpoint.New(r, uc)

	return nil
}

func NewTicketReader(db *sqlx.DB) (*public.TicketReader, error) {
	ticketRepo, err := repository.NewTicketRepository(db)
	if err != nil {
		return nil, err
	}

	uc := usecase.New(ticketRepo, repository.NewTransactionManager(db), notifier.NewConsole())

	return public.NewTicketReader(uc), nil
}
