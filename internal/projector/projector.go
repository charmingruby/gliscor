package projector

import (
	"context"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/charmingruby/gliscor/internal/projector/listener/on_posting_v1"
	"github.com/charmingruby/gliscor/internal/projector/listener/on_transaction_v1"
	"github.com/charmingruby/gliscor/internal/projector/repository"
	"github.com/charmingruby/gliscor/internal/projector/usecase"
)

type Listeners struct {
	Transactions *on_transaction_v1.Listener
	Postings     *on_posting_v1.Listener
}

func New(ctx context.Context, db *mongo.Database) (*Listeners, error) {
	projectionRepo := repository.NewProjectionRepository(db)
	setupCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	err := projectionRepo.Prepare(setupCtx)
	cancel()
	if err != nil {
		return nil, fmt.Errorf("prepare MongoDB projections: %w", err)
	}

	uc := usecase.New(projectionRepo)
	if err := uc.ProcessPendingTransactions(ctx); err != nil {
		return nil, fmt.Errorf("resume pending transactions: %w", err)
	}

	return &Listeners{Transactions: on_transaction_v1.New(uc), Postings: on_posting_v1.New(uc)}, nil
}
