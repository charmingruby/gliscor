package endpoint

import (
	"net/http"

	"github.com/charmingruby/erebor/httpx"

	"github.com/charmingruby/gliscor/internal/ledger/model"
	"github.com/charmingruby/gliscor/internal/ledger/usecase"
	"github.com/charmingruby/gliscor/internal/shared/customerr"
)

type PostTransactionV1Request struct {
	OriginalTransactionID string `json:"original_transaction_id,omitempty" validate:"required_if=Type reversal,excluded_unless=Type reversal,max=128"`
	Type                  string `json:"type"                              validate:"required,oneof=transfer adjustment reversal"`
	SourceAccountID       string `json:"source_account_id"                 validate:"required_unless=Type reversal,excluded_if=Type reversal,max=128"`
	DestinationAccountID  string `json:"destination_account_id"            validate:"required_unless=Type reversal,excluded_if=Type reversal,max=128"`
	Asset                 string `json:"asset"                             validate:"required_unless=Type reversal,excluded_if=Type reversal,max=16"`
	BusinessReference     string `json:"business_reference,omitempty"      validate:"max=128"`
	AmountMinor           int64  `json:"amount_minor"                      validate:"gt=0"`
}

func (e *Endpoint) PostTransactionV1(w http.ResponseWriter, r *http.Request) {
	body, err := httpx.ParseRequest[PostTransactionV1Request](w, r)
	if err != nil {
		return
	}

	outcome, err := e.uc.PostTransaction(r.Context(), usecase.PostTransactionInput{
		TenantID:       r.Header.Get("X-Tenant-ID"),
		ClientID:       r.Header.Get("X-Client-ID"),
		IdempotencyKey: r.Header.Get("Idempotency-Key"),
		Command: model.Command{
			Type:                  model.CommandType(body.Type),
			OriginalTransactionID: body.OriginalTransactionID,
			SourceAccountID:       body.SourceAccountID,
			DestinationAccountID:  body.DestinationAccountID,
			Asset:                 body.Asset,
			BusinessReference:     body.BusinessReference,
			AmountMinor:           body.AmountMinor,
		},
	})
	if err != nil {
		customerr.HandleHTTPErr(w, r, err)
		return
	}

	httpx.WriteCreatedResponse(w, outcome)
}
