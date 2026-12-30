package endpoint

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/charmingruby/erebor/httpx"

	"github.com/charmingruby/gliscor/internal/backoffice/model"
	"github.com/charmingruby/gliscor/internal/shared/customerr"
)

type ListTransactionsV1Request struct {
	AccountID string
	Type      string
	From      string
	To        string
	Cursor    string
	Limit     string
}

type ListTransactionsV1Response struct {
	NextCursor   string              `json:"next_cursor,omitempty"`
	Transactions []model.Transaction `json:"transactions"`
}

func (e *Endpoint) ListTransactionsV1(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	request := ListTransactionsV1Request{
		AccountID: query.Get("account_id"),
		Type:      query.Get("type"),
		From:      query.Get("from"),
		To:        query.Get("to"),
		Cursor:    query.Get("cursor"),
		Limit:     query.Get("limit"),
	}

	filter, err := request.filter(r.Header.Get("X-Tenant-ID"))
	if err != nil {
		httpx.WriteBadRequest(w, r, err)
		return
	}

	limit := filter.Limit
	filter.Limit++
	transactions, err := e.uc.ListTransactions(r.Context(), filter)
	if err != nil {
		customerr.HandleHTTPErr(w, r, err)
		return
	}

	response := ListTransactionsV1Response{Transactions: transactions}
	if len(transactions) > limit {
		last := transactions[limit-1]
		response.Transactions = transactions[:limit]
		response.NextCursor = last.CommittedAt.UTC().Format(time.RFC3339Nano) + "/" + last.ID
	}

	httpx.WriteOKResponse(w, response)
}

func (r ListTransactionsV1Request) filter(tenantID string) (model.TransactionFilter, error) {
	filter := model.TransactionFilter{
		TenantID:  tenantID,
		AccountID: r.AccountID,
		Type:      r.Type,
		Limit:     25,
	}
	if r.Limit != "" {
		limit, err := strconv.Atoi(r.Limit)
		if err != nil || limit < 1 || limit > 100 {
			return filter, errors.New("limit must be between 1 and 100")
		}

		filter.Limit = limit
	}

	if r.From != "" {
		from, err := time.Parse(time.RFC3339, r.From)
		if err != nil {
			return filter, errors.New("from must be an RFC3339 timestamp")
		}

		filter.From = &from
	}

	if r.To != "" {
		to, err := time.Parse(time.RFC3339, r.To)
		if err != nil {
			return filter, errors.New("to must be an RFC3339 timestamp")
		}

		filter.To = &to
	}

	if r.Cursor != "" {
		timestamp, id, _ := strings.Cut(r.Cursor, "/")
		at, err := time.Parse(time.RFC3339Nano, timestamp)
		if err != nil || id == "" {
			return filter, errors.New("invalid cursor")
		}

		filter.CursorAt, filter.CursorID = &at, id
	}

	return filter, nil
}
