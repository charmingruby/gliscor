package endpoint

import (
	"net/http"
	"strings"
	"time"

	"github.com/charmingruby/erebor/httpx"

	"github.com/charmingruby/gliscor/internal/ledger/model"
	"github.com/charmingruby/gliscor/internal/shared/customerr"
)

type transferRequest struct {
	Type                 string `json:"type"                   validate:"required,oneof=transfer"`
	SourceAccountID      string `json:"source_account_id"      validate:"required,max=128"`
	DestinationAccountID string `json:"destination_account_id" validate:"required,max=128"`
	Asset                string `json:"asset"                  validate:"required,max=16"`
	BusinessReference    string `json:"business_reference"     validate:"max=128"`
	AmountMinor          int64  `json:"amount_minor"           validate:"gt=0"`
}

func (e *Endpoint) PostTransactionV1(w http.ResponseWriter, r *http.Request) {
	req := model.Request{
		TenantID: strings.TrimSpace(r.Header.Get("X-Tenant-ID")),
		ClientID: strings.TrimSpace(r.Header.Get("X-Client-ID")),
		Key:      strings.TrimSpace(r.Header.Get("Idempotency-Key")),
	}

	if !validHeader(req.TenantID) || !validHeader(req.ClientID) || !validHeader(req.Key) {
		customerr.HandleHTTPErr(
			w,
			r,
			customerr.New(customerr.TypeBadRequest, "invalid_context_headers", nil).WithCode("invalid_context_headers"),
		)
		return
	}

	body, err := httpx.ParseRequest[transferRequest](w, r)
	if err != nil {
		return
	}

	req.Command = model.Command{
		Type:                 body.Type,
		SourceAccountID:      strings.TrimSpace(body.SourceAccountID),
		DestinationAccountID: strings.TrimSpace(body.DestinationAccountID),
		Asset:                strings.ToUpper(strings.TrimSpace(body.Asset)),
		AmountMinor:          body.AmountMinor,
		BusinessReference:    strings.TrimSpace(body.BusinessReference),
	}
	if req.Command.SourceAccountID == "" || req.Command.DestinationAccountID == "" || req.Command.Asset == "" {
		customerr.HandleHTTPErr(
			w,
			r,
			customerr.New(customerr.TypeBadRequest, "invalid_command", nil).WithCode("invalid_command"),
		)
		return
	}

	outcome, err := e.uc.Post(r.Context(), req)
	if err != nil {
		customerr.HandleHTTPErr(w, r, err)
		return
	}

	httpx.WriteCreatedResponse(w, transferResponse{
		TransactionID: outcome.TransactionID, CommittedAt: outcome.CommittedAt,
		AccountVersions: outcome.AccountVersions,
	})
}

func validHeader(value string) bool {
	return value != "" && len(value) <= 128
}

type transferResponse struct {
	CommittedAt     *time.Time       `json:"committed_at"`
	AccountVersions map[string]int64 `json:"account_versions"`
	TransactionID   string           `json:"transaction_id"`
}
