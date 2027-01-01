package cdc_v1

import "time"

const (
	Transactions = "ledger.public.transactions"
	Postings     = "ledger.public.posting"
)

type Change[T any] struct {
	After     T      `json:"after"`
	Operation string `json:"op"`
}

type Transaction struct {
	CommittedAt time.Time `json:"committed_at"`
	ID          string    `json:"id"`
	TenantID    string    `json:"tenant_id"`
}

type Posting struct {
	ID            string `json:"id"`
	TenantID      string `json:"tenant_id"`
	TransactionID string `json:"transaction_id"`
	AccountID     string `json:"account_id"`
	Asset         string `json:"asset"`
	Sequence      int64  `json:"account_seq"`
	AmountMinor   int64  `json:"amount_minor"`
}
