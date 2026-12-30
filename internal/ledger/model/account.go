package model

type Account struct {
	DailyDebitLimitMinor *int64 `db:"daily_debit_limit_minor"`
	ID                   string `db:"id"`
	Asset                string `db:"asset"`
	Balance              int64  `db:"available_balance_minor"`
	Sequence             int64  `db:"last_seq"`
	Counterparty         bool   `db:"opening_counterparty"`
}
