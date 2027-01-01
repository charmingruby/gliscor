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

	filter, err := parseStatementQuery(r.URL.Query(), r.Header.Get("X-Tenant-ID"), accountID)
	if err != nil {
		httpx.WriteBadRequest(w, r, err)
		return
	}

	postings, nextCursor, err := e.uc.GetStatement(r.Context(), filter)
	if err != nil {
		customerr.HandleHTTPErr(w, r, err)
		return
	}

	httpx.WriteOKResponse(w, GetStatementV1Response{Postings: postings, NextCursor: nextCursor})
}

func parseStatementQuery(query url.Values, tenantID, accountID string) (model.StatementFilter, error) {
	filter := model.StatementFilter{TenantID: tenantID, AccountID: accountID, Limit: 25}
	if query.Has("limit") {
		limit, err := strconv.Atoi(query.Get("limit"))
		if err != nil || limit < 1 || limit > 100 {
			return filter, errors.New("limit must be between 1 and 100")
		}

		filter.Limit = limit
	}

	var err error
	filter.From, err = parseStatementDate(query.Get("from"))
	if err != nil {
		return filter, fmt.Errorf("invalid from: %w", err)
	}
	filter.To, err = parseStatementDate(query.Get("to"))
	if err != nil {
		return filter, fmt.Errorf("invalid to: %w", err)
	}

	if cursor := query.Get("cursor"); cursor != "" {
		err = filter.Resume(cursor)
	}

	return filter, err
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
