package usecase

import (
	"context"
	"fmt"
	"time"

	"github.com/charmingruby/gliscor/internal/projector/model"
)

func (u *Usecase) RecordPosting(ctx context.Context, posting model.Posting) error {
	u.mu.Lock()
	defer u.mu.Unlock()

	err := u.projectionRepo.Transact(ctx, func(ctx context.Context) error {
		return u.projectionRepo.StagePosting(ctx, posting, time.Now().UTC())
	})
	if err != nil {
		return fmt.Errorf("record posting: %w", err)
	}

	return u.ProcessPendingTransactions(ctx)
}
