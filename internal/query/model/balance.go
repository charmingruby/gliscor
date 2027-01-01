package model

import "time"

type Balance struct {
	AsOf                  time.Time `bson:"as_of"                   json:"as_of"`
	Asset                 string    `bson:"asset"                   json:"asset"`
	PostedBalanceMinor    int64     `bson:"posted_balance_minor"    json:"posted_balance_minor"`
	AvailableBalanceMinor int64     `bson:"available_balance_minor" json:"available_balance_minor"`
	AppliedSeq            int64     `bson:"applied_seq"             json:"applied_seq"`
	FreshnessMS           int64     `bson:"-"                       json:"freshness_ms"`
}
