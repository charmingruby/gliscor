package endpoint

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/charmingruby/erebor/httpx"

	"github.com/charmingruby/gliscor/internal/query/model"
	"github.com/charmingruby/gliscor/internal/query/usecase"
	"github.com/charmingruby/gliscor/internal/shared/customerr"
)

type GetStatementV1Response struct {
	NextCursor string          `json:"next_cursor,omitempty"`
	Postings   []model.Posting `json:"postings"`
}

func (e *Endpoint) GetStatementV1(w http.ResponseWriter, r *http.Request) {
	accountID, err := httpx.GetPathParam(r, "account_id")
	if err != nil {
		httpx.WriteBadRequest(w, r, err)
		return
	}

	input, err := parseStatementQuery(r.URL.Query())
	if err != nil {
		httpx.WriteBadRequest(w, r, err)
		return
	}

	input.TenantID, input.AccountID = r.Header.Get("X-Tenant-ID"), accountID
	output, err := e.uc.GetStatement(r.Context(), input)
	if customerr.IsType(err, customerr.TypeBadRequest) {
		httpx.WriteBadRequest(w, r, err)
		return
	}
	if err != nil {
		customerr.HandleHTTPErr(w, r, err)
		return
	}

	httpx.WriteOKResponse(w, GetStatementV1Response{Postings: output.Postings, NextCursor: output.NextCursor})
}

func parseStatementQuery(query url.Values) (usecase.GetStatementInput, error) {
	input := usecase.GetStatementInput{Cursor: query.Get("cursor"), Limit: 25}
	if query.Has("limit") {
		limit, err := strconv.Atoi(query.Get("limit"))
		if err != nil || limit < 1 || limit > 100 {
			return input, errors.New("limit must be between 1 and 100")
		}

		input.Limit = limit
	}

	var err error
	input.From, err = parseStatementDate(query.Get("from"))
	if err != nil {
		return input, fmt.Errorf("invalid from: %w", err)
	}
	input.To, err = parseStatementDate(query.Get("to"))
	if err != nil {
		return input, fmt.Errorf("invalid to: %w", err)
	}

	return input, nil
}

func parseStatementDate(raw string) (*time.Time, error) {
	if raw == "" {
		return nil, nil
	}

	date, err := time.Parse(time.RFC3339, raw)
	if err != nil {
		return nil, err
	}

	return &date, nil
}
