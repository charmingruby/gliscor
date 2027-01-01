package model

import "time"

type Posting struct {
	CommittedAt   time.Time `bson:"committed_at"   json:"committed_at"`
	ID            string    `bson:"_id"            json:"id"`
	TransactionID string    `bson:"transaction_id" json:"transaction_id"`
	Asset         string    `bson:"asset"          json:"asset"`
	Sequence      int64     `bson:"account_seq"    json:"account_seq"`
	AmountMinor   int64     `bson:"amount_minor"   json:"amount_minor"`
}

type StatementFilter struct {
	From      *time.Time
	To        *time.Time
	TenantID  string
	AccountID string
	UpperSeq  int64
	BeforeSeq int64
	Limit     int
}
