package model

import "time"

type Balance struct {
	AsOf                  time.Time  `bson:"as_of,omitempty"         json:"as_of,omitempty"`
	GapSince              *time.Time `bson:"gap_since,omitempty"     json:"gap_since,omitempty"`
	TenantID              string     `bson:"tenant_id"               json:"tenant_id"`
	AccountID             string     `bson:"account_id"              json:"account_id"`
	Asset                 string     `bson:"asset"                   json:"asset"`
	PostedBalanceMinor    int64      `bson:"posted_balance_minor"    json:"posted_balance_minor"`
	AvailableBalanceMinor int64      `bson:"available_balance_minor" json:"available_balance_minor"`
	AppliedSeq            int64      `bson:"applied_seq"             json:"applied_seq"`
	ObservedSeq           int64      `bson:"observed_seq"            json:"observed_seq"`
}
