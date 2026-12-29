package endpoint

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/charmingruby/erebor/httpx"
	"github.com/go-chi/chi/v5"

	"github.com/charmingruby/gliscor/internal/ledger/model"
	"github.com/charmingruby/gliscor/internal/ledger/usecase"
)

type transferRequest struct {
	Type                 string `json:"type"                   validate:"required,oneof=transfer"`
	SourceAccountID      string `json:"source_account_id"      validate:"required,max=128"`
	DestinationAccountID string `json:"destination_account_id" validate:"required,max=128"`
	Asset                string `json:"asset"                  validate:"required,max=16"`
	BusinessReference    string `json:"business_reference"     validate:"max=128"`
	AmountMinor          int64  `json:"amount_minor"           validate:"gt=0"`
}

func Register(router chi.Router, uc *usecase.Usecase) {
	router.Post("/transactions", func(w http.ResponseWriter, r *http.Request) {
		req := model.Request{
			TenantID: strings.TrimSpace(r.Header.Get("X-Tenant-ID")),
			ClientID: strings.TrimSpace(r.Header.Get("X-Client-ID")),
			Key:      strings.TrimSpace(r.Header.Get("Idempotency-Key")),
		}

		if !validHeader(req.TenantID) || !validHeader(req.ClientID) || !validHeader(req.Key) {
			writeCode(w, http.StatusBadRequest, "invalid_context_headers")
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
			writeCode(w, http.StatusBadRequest, "invalid_command")
			return
		}

		outcome, err := uc.Post(r.Context(), req)
		switch {
		case errors.Is(err, usecase.ErrKeyConflict):
			writeCode(w, http.StatusConflict, "idempotency_key_conflict")
		case err != nil:
			writeCode(w, http.StatusServiceUnavailable, "posting_unavailable")
		case outcome.Code != "":
			writeCode(w, http.StatusUnprocessableEntity, outcome.Code)
		default:
			httpx.WriteCreatedResponse(w, outcome)
		}
	})
}

func validHeader(value string) bool {
	return value != "" && len(value) <= 128
}

func writeCode(w http.ResponseWriter, status int, code string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"code": code})
}
