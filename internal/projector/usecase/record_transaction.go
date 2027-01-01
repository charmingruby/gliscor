package usecase

import (
	"context"
	"fmt"
	"time"

	"github.com/charmingruby/gliscor/internal/projector/model"
)

func (u *Usecase) RecordTransaction(ctx context.Context, header model.Header) error {
	u.mu.Lock()
	defer u.mu.Unlock()

	if err := u.projectionRepo.StageTransactionHeader(ctx, header, time.Now().UTC()); err != nil {
		return fmt.Errorf("record transaction header: %w", err)
	}

	return u.ProcessPendingTransactions(ctx)
}
