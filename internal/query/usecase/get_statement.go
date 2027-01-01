package usecase

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"time"

	"github.com/charmingruby/gliscor/internal/query/model"
	"github.com/charmingruby/gliscor/internal/shared/customerr"
)

type GetStatementInput struct {
	From      *time.Time
	To        *time.Time
	TenantID  string
	AccountID string
	Cursor    string
	Limit     int
}

type GetStatementOutput struct {
	NextCursor string
	Postings   []model.Posting
}

type statementCursor struct {
	From      *time.Time `json:"from,omitempty"`
	To        *time.Time `json:"to,omitempty"`
	TenantID  string     `json:"tenant_id"`
	AccountID string     `json:"account_id"`
	UpperSeq  int64      `json:"upper_seq"`
	BeforeSeq int64      `json:"before_seq"`
}

var errInvalidStatementCursor = customerr.New(customerr.TypeBadRequest, "invalid statement cursor", nil)

func (u *Usecase) GetStatement(ctx context.Context, input GetStatementInput) (GetStatementOutput, error) {
	if input.From != nil && input.To != nil && !input.From.Before(*input.To) {
		return GetStatementOutput{}, customerr.New(customerr.TypeBadRequest, "from must be before to", nil)
	}

	page, err := statementPage(input)
	if err != nil {
		return GetStatementOutput{}, err
	}

	postings, err := u.postingRepo.ListByAccount(ctx, model.StatementFilter{
		TenantID: input.TenantID, AccountID: input.AccountID,
		From: input.From, To: input.To, BeforeSeq: page.BeforeSeq, Limit: input.Limit + 1,
	})
	if err != nil {
		return GetStatementOutput{}, customerr.Internal("list projected postings", err)
	}

	if len(postings) <= input.Limit {
		return GetStatementOutput{Postings: postings}, nil
	}

	postings = postings[:input.Limit]
	if page.UpperSeq == 0 {
		page.UpperSeq = postings[0].Sequence
	}

	page.BeforeSeq = postings[len(postings)-1].Sequence
	data, err := json.Marshal(page)
	if err != nil {
		return GetStatementOutput{}, customerr.Internal("encode statement cursor", err)
	}

	return GetStatementOutput{Postings: postings, NextCursor: base64.RawURLEncoding.EncodeToString(data)}, nil
}

func statementPage(input GetStatementInput) (statementCursor, error) {
	if input.Cursor == "" {
		return statementCursor{
			TenantID: input.TenantID, AccountID: input.AccountID,
			From: input.From, To: input.To,
		}, nil
	}

	data, err := base64.RawURLEncoding.DecodeString(input.Cursor)
	if err != nil {
		return statementCursor{}, errInvalidStatementCursor
	}

	var page statementCursor
	if err := json.Unmarshal(data, &page); err != nil {
		return statementCursor{}, errInvalidStatementCursor
	}

	if page.TenantID != input.TenantID || page.AccountID != input.AccountID ||
		!sameStatementDate(page.From, input.From) || !sameStatementDate(page.To, input.To) ||
		page.BeforeSeq <= 0 || page.BeforeSeq > page.UpperSeq {
		return statementCursor{}, errInvalidStatementCursor
	}

	return page, nil
}

func sameStatementDate(a, b *time.Time) bool {
	if a == nil || b == nil {
		return a == b
	}

	return a.Equal(*b)
}
