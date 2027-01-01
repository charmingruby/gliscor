package on_transaction_v1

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

func (l *Listener) Handle(ctx context.Context, header cdc.Transaction) error {
	return l.uc.RecordTransaction(ctx, model.Header(header))
}
