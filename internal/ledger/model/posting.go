package model

import (
	"math"
	"time"
)

const (
	Transfer = "transfer"
	Opening  = "opening"
)

// Keep the JSON field order stable for existing idempotency hashes.
type Command struct {
	Type                 string `json:"type"                         validate:"required,oneof=transfer"`
	SourceAccountID      string `json:"source_account_id"            validate:"required,max=128"`
	DestinationAccountID string `json:"destination_account_id"       validate:"required,max=128"`
	Asset                string `json:"asset"                        validate:"required,max=16"`
	BusinessReference    string `json:"business_reference,omitempty" validate:"max=128"`
	AmountMinor          int64  `json:"amount_minor"                 validate:"gt=0"`
}

type Request struct {
	TenantID string
	ClientID string
	Key      string
	Command  Command
}

type Outcome struct {
	CommittedAt     *time.Time       `json:"committed_at,omitempty"`
	AccountVersions map[string]int64 `json:"account_versions,omitempty"`
	TransactionID   string           `json:"transaction_id,omitempty"`
	Code            string           `json:"code,omitempty"`
}

type Account struct {
	ID           string `db:"id"`
	Asset        string `db:"asset"`
	Balance      int64  `db:"available_balance_minor"`
	Sequence     int64  `db:"last_seq"`
	Counterparty bool   `db:"opening_counterparty"`
}

func (cmd Command) Decline(source, destination Account) string {
	if code := cmd.validateAccounts(source, destination); code != "" {
		return code
	}
	return cmd.validateBalances(source, destination)
}

func (cmd Command) validateAccounts(source, destination Account) string {
	switch {
	case cmd.AmountMinor <= 0 || (cmd.Type != Opening && cmd.Type != Transfer):
		return "invalid_command"
	case source.Asset != cmd.Asset || destination.Asset != cmd.Asset:
		return "asset_mismatch"
	case destination.Counterparty || source.Counterparty != (cmd.Type == Opening):
		return "invalid_account"
	case cmd.Type == Opening && destination.Sequence != 0:
		return "account_already_opened"
	default:
		return ""
	}
}

func (cmd Command) validateBalances(source, destination Account) string {
	switch {
	case !source.Counterparty && source.Balance < cmd.AmountMinor:
		return "insufficient_funds"
	case source.Balance < math.MinInt64+cmd.AmountMinor || destination.Balance > math.MaxInt64-cmd.AmountMinor ||
		source.Sequence == math.MaxInt64 || destination.Sequence == math.MaxInt64:
		return "numeric_overflow"
	default:
		return ""
	}
}
