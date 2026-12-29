package model

import (
	"math"
	"time"
)

const (
	Transfer = "transfer"
	Opening  = "opening"
)

type Command struct {
	Type                 string
	SourceAccountID      string
	DestinationAccountID string
	Asset                string
	BusinessReference    string
	AmountMinor          int64
}

type Request struct {
	TenantID string
	ClientID string
	Key      string
	Command  Command
}

type Outcome struct {
	TransactionID   string
	CommittedAt     *time.Time
	AccountVersions map[string]int64
	Code            string
}

type Account struct {
	ID           string
	Asset        string
	Balance      int64
	Sequence     int64
	Counterparty bool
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
