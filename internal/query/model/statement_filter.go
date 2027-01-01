package model

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"time"
)

type StatementFilter struct {
	From      *time.Time `json:"from,omitempty"`
	To        *time.Time `json:"to,omitempty"`
	TenantID  string     `json:"tenant_id"`
	AccountID string     `json:"account_id"`
	UpperSeq  int64      `json:"upper_seq"`
	BeforeSeq int64      `json:"before_seq"`
	Limit     int        `json:"-"`
}

var ErrInvalidStatementCursor = errors.New("invalid statement cursor")

func (f *StatementFilter) Resume(cursor string) error {
	data, err := base64.RawURLEncoding.DecodeString(cursor)
	if err != nil {
		return ErrInvalidStatementCursor
	}

	var page StatementFilter
	if err := json.Unmarshal(data, &page); err != nil {
		return ErrInvalidStatementCursor
	}

	if page.TenantID != f.TenantID || page.AccountID != f.AccountID ||
		!sameStatementDate(page.From, f.From) || !sameStatementDate(page.To, f.To) ||
		page.BeforeSeq <= 0 || page.BeforeSeq > page.UpperSeq {
		return ErrInvalidStatementCursor
	}

	f.UpperSeq, f.BeforeSeq = page.UpperSeq, page.BeforeSeq
	return nil
}

func sameStatementDate(a, b *time.Time) bool {
	if a == nil || b == nil {
		return a == b
	}

	return a.Equal(*b)
}
