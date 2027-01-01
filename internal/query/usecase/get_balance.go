package usecase

import (
	"context"
	"errors"
	"time"

	"github.com/charmingruby/gliscor/internal/query/model"
	"github.com/charmingruby/gliscor/internal/shared/customerr"
)

const (
	projectionWait = 500 * time.Millisecond
	balancePoll    = 50 * time.Millisecond
)

func (u *Usecase) GetBalance(ctx context.Context, tenantID, accountID string, minSeq int64) (*model.Balance, error) {
	readCtx := ctx
	if minSeq > 0 {
		var cancel context.CancelFunc
		readCtx, cancel = context.WithTimeoutCause(ctx, projectionWait, errProjectionNotReady)
		defer cancel()
	}

	ticker := time.NewTicker(balancePoll)
	defer ticker.Stop()

	for {
		balance, err := u.balanceRepo.FindByAccount(readCtx, tenantID, accountID)
		if err != nil {
			if errors.Is(context.Cause(readCtx), errProjectionNotReady) {
				return nil, errProjectionNotReady
			}

			return nil, customerr.Internal("find projected balance", err)
		}

		if balance != nil && balance.AppliedSeq >= minSeq {
			balance.FreshnessMS = max(0, time.Since(balance.AsOf).Milliseconds())
			return balance, nil
		}
		if minSeq == 0 {
			return nil, customerr.NotFound("projected balance not found")
		}

		select {
		case <-readCtx.Done():
			return nil, context.Cause(readCtx)
		case <-ticker.C:
		}
	}
}

var errProjectionNotReady = customerr.New(
	customerr.TypeUnavailable, "projection not ready", nil,
).WithCode("projection_not_ready")
