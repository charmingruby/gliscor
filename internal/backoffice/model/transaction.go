package model

import (
	"encoding/json"
	"time"
)

type Transaction struct {
	ID                    string          `db:"id"                      json:"id"`
	TenantID              string          `db:"tenant_id"               json:"tenant_id"`
	Type                  string          `db:"type"                    json:"type"`
	BusinessReference     *string         `db:"business_reference"      json:"business_reference,omitempty"`
	CommittedAt           time.Time       `db:"committed_at"            json:"committed_at"`
	OriginalTransactionID *string         `db:"original_transaction_id" json:"original_transaction_id,omitempty"`
	Postings              json.RawMessage `db:"postings"                json:"postings,omitempty"`
}

type TransactionFilter struct {
	TenantID  string
	AccountID string
	Type      string
	From      *time.Time
	To        *time.Time
	CursorAt  *time.Time
	CursorID  string
	Limit     int
}
