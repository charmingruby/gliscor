package model

import "time"

type Posting struct {
	CommittedAt   time.Time `bson:"committed_at"   json:"committed_at,omitempty"`
	ID            string    `bson:"_id"            json:"id"`
	TenantID      string    `bson:"tenant_id"      json:"tenant_id"`
	TransactionID string    `bson:"transaction_id" json:"transaction_id"`
	AccountID     string    `bson:"account_id"     json:"account_id"`
	Asset         string    `bson:"asset"          json:"asset"`
	Sequence      int64     `bson:"account_seq"    json:"account_seq"`
	AmountMinor   int64     `bson:"amount_minor"   json:"amount_minor"`
}

type StagedPosting struct {
	Posting Posting `bson:"posting"`
}
