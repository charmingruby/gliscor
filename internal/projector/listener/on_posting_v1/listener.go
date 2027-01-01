package on_posting_v1

import (
	"context"

	cdc "github.com/charmingruby/gliscor/internal/projector/event/cdc_v1"
	"github.com/charmingruby/gliscor/internal/projector/model"
	"github.com/charmingruby/gliscor/internal/projector/usecase"
)

type Listener struct {
	uc *usecase.Usecase
}

func New(uc *usecase.Usecase) *Listener {
	return &Listener{uc: uc}
}

func (l *Listener) Handle(ctx context.Context, posting cdc.Posting) error {
	return l.uc.RecordPosting(ctx, model.Posting{
		ID: posting.ID, TenantID: posting.TenantID, TransactionID: posting.TransactionID,
		AccountID: posting.AccountID, Asset: posting.Asset,
		Sequence: posting.Sequence, AmountMinor: posting.AmountMinor,
	})
}
