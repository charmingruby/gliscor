package model

import "time"

const (
	Transfer = "transfer"
	Opening  = "opening"
)

type Command struct {
	Type                 string `json:"type"`
	SourceAccountID      string `json:"source_account_id"`
	DestinationAccountID string `json:"destination_account_id"`
	Asset                string `json:"asset"`
	BusinessReference    string `json:"business_reference,omitempty"`
	AmountMinor          int64  `json:"amount_minor"`
}

type Request struct {
	TenantID string
	ClientID string
	Key      string
	Command  Command
}

type Outcome struct {
	TransactionID   string           `json:"transaction_id,omitempty"`
	CommittedAt     *time.Time       `json:"committed_at,omitempty"`
	AccountVersions map[string]int64 `json:"account_versions,omitempty"`
	Code            string           `json:"code,omitempty"`
}

type Account struct {
	ID           string `db:"id"`
	Asset        string `db:"asset"`
	Balance      int64  `db:"available_balance_minor"`
	Sequence     int64  `db:"last_seq"`
	Counterparty bool   `db:"opening_counterparty"`
}
