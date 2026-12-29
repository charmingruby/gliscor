package endpoint

import (
	"net/http"
	"strings"

	"github.com/charmingruby/erebor/httpx"

	"github.com/charmingruby/gliscor/internal/ledger/model"
	"github.com/charmingruby/gliscor/internal/shared/customerr"
)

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

	body, err := httpx.ParseRequest[model.Command](w, r)
	if err != nil {
		return
	}

	req.Command = *body
	req.Command.SourceAccountID = strings.TrimSpace(req.Command.SourceAccountID)
	req.Command.DestinationAccountID = strings.TrimSpace(req.Command.DestinationAccountID)
	req.Command.Asset = strings.ToUpper(strings.TrimSpace(req.Command.Asset))
	req.Command.BusinessReference = strings.TrimSpace(req.Command.BusinessReference)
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

	httpx.WriteCreatedResponse(w, outcome)
}

func validHeader(value string) bool {
	return value != "" && len(value) <= 128
}
