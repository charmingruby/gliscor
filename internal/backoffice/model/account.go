package model

type Account struct {
	ID                    string `db:"id"                      json:"id"`
	TenantID              string `db:"tenant_id"               json:"tenant_id"`
	Asset                 string `db:"asset"                   json:"asset"`
	PostedBalanceMinor    int64  `db:"posted_balance_minor"    json:"posted_balance_minor"`
	AvailableBalanceMinor int64  `db:"available_balance_minor" json:"available_balance_minor"`
	LastSequence          int64  `db:"last_seq"                json:"last_seq"`
}
