package model

type Posting struct {
	AccountID   string `db:"account_id"`
	Asset       string `db:"asset"`
	AmountMinor int64  `db:"amount_minor"`
}
