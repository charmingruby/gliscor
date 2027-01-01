package endpoint

import (
	"encoding/base64"
	"encoding/json"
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

type statementCursor struct {
	TenantID  string `json:"tenant_id"`
	AccountID string `json:"account_id"`
	From      string `json:"from,omitempty"`
	To        string `json:"to,omitempty"`
	UpperSeq  int64  `json:"upper_seq"`
	BeforeSeq int64  `json:"before_seq"`
}

var errInvalidStatementCursor = errors.New("invalid statement cursor")

func (e *Endpoint) GetStatementV1(w http.ResponseWriter, r *http.Request) {
	accountID, err := httpx.GetPathParam(r, "account_id")
	if err != nil {
		httpx.WriteBadRequest(w, r, err)
		return
	}

	filter, cursor, err := statementPage(r.URL.Query(), r.Header.Get("X-Tenant-ID"), accountID)
	if err != nil {
		httpx.WriteBadRequest(w, r, err)
		return
	}

	output, err := e.uc.GetStatement(r.Context(), filter)
	if err != nil {
		customerr.HandleHTTPErr(w, r, err)
		return
	}

	response := GetStatementV1Response{Postings: output.Postings}
	if output.BeforeSeq != 0 {
		cursor.UpperSeq, cursor.BeforeSeq = output.UpperSeq, output.BeforeSeq
		data, err := json.Marshal(cursor)
		if err != nil {
			customerr.HandleHTTPErr(w, r, customerr.Internal("encode statement cursor", err))
			return
		}

		response.NextCursor = base64.RawURLEncoding.EncodeToString(data)
	}

	httpx.WriteOKResponse(w, response)
}

func statementPage(
	query url.Values,
	tenantID, accountID string,
) (model.StatementFilter, statementCursor, error) {
	filter := model.StatementFilter{TenantID: tenantID, AccountID: accountID, Limit: 25}
	scope := statementCursor{TenantID: tenantID, AccountID: accountID, From: query.Get("from"), To: query.Get("to")}
	if query.Has("limit") {
		limit, err := strconv.Atoi(query.Get("limit"))
		if err != nil || limit < 1 || limit > 100 {
			return filter, scope, errors.New("limit must be between 1 and 100")
		}

		filter.Limit = limit
	}

	var err error
	filter.From, err = statementDate(scope.From)
	if err != nil {
		return filter, scope, fmt.Errorf("invalid from: %w", err)
	}
	filter.To, err = statementDate(scope.To)
	if err != nil {
		return filter, scope, fmt.Errorf("invalid to: %w", err)
	}
	if filter.From != nil && filter.To != nil && !filter.From.Before(*filter.To) {
		return filter, scope, errors.New("from must be before to")
	}

	if raw := query.Get("cursor"); raw != "" {
		cursor, err := readStatementCursor(raw, scope)
		if err != nil {
			return filter, scope, err
		}

		filter.UpperSeq, filter.BeforeSeq = cursor.UpperSeq, cursor.BeforeSeq
	}

	return filter, scope, nil
}

func statementDate(raw string) (*time.Time, error) {
	if raw == "" {
		return nil, nil
	}

	value, err := time.Parse(time.RFC3339, raw)
	if err != nil {
		return nil, err
	}

	millisecond := value.Truncate(time.Millisecond)
	if value.After(millisecond) {
		millisecond = millisecond.Add(time.Millisecond)
	}

	return &millisecond, nil
}

func readStatementCursor(raw string, scope statementCursor) (statementCursor, error) {
	var cursor statementCursor
	data, err := base64.RawURLEncoding.DecodeString(raw)
	if err != nil {
		return cursor, errInvalidStatementCursor
	}
	if err := json.Unmarshal(data, &cursor); err != nil {
		return cursor, errInvalidStatementCursor
	}

	if cursor.TenantID != scope.TenantID || cursor.AccountID != scope.AccountID ||
		cursor.From != scope.From || cursor.To != scope.To ||
		cursor.BeforeSeq <= 0 || cursor.UpperSeq < cursor.BeforeSeq {
		return cursor, errInvalidStatementCursor
	}

	return cursor, nil
}
