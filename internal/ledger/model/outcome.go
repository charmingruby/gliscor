package model

import "time"

type Outcome struct {
	CommittedAt     *time.Time       `json:"committed_at,omitempty"`
	AccountVersions map[string]int64 `json:"account_versions,omitempty"`
	TransactionID   string           `json:"transaction_id,omitempty"`
	Code            string           `json:"code,omitempty"`
}
