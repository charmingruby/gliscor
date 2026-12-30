package model

import (
	"errors"
	"math"
)

type CommandType string

const (
	Transfer   CommandType = "transfer"
	Opening    CommandType = "opening"
	Adjustment CommandType = "adjustment"
	Reversal   CommandType = "reversal"
)

type Command struct {
	Type                  CommandType `json:"type"`
	SourceAccountID       string      `json:"source_account_id"`
	DestinationAccountID  string      `json:"destination_account_id"`
	Asset                 string      `json:"asset"`
	BusinessReference     string      `json:"business_reference,omitempty"`
	OriginalTransactionID string      `json:"original_transaction_id,omitempty"`
	AmountMinor           int64       `json:"amount_minor"`
}

var (
	ErrInvalidCommand       = errors.New("invalid_command")
	ErrAssetMismatch        = errors.New("asset_mismatch")
	ErrInvalidAccount       = errors.New("invalid_account")
	ErrAccountAlreadyOpened = errors.New("account_already_opened")
	ErrInsufficientFunds    = errors.New("insufficient_funds")
	ErrNumericOverflow      = errors.New("numeric_overflow")
)

func (t CommandType) Valid() bool {
	return t == Transfer || t == Opening || t == Adjustment || t == Reversal
}

func (cmd Command) DeclineCode(source, destination Account) string {
	if err := cmd.validateAccounts(source, destination); err != nil {
		return err.Error()
	}
	if err := cmd.validateBalances(source, destination); err != nil {
		return err.Error()
	}

	return ""
}

func (cmd Command) validateAccounts(source, destination Account) error {
	switch {
	case cmd.AmountMinor <= 0 || !cmd.Type.Valid():
		return ErrInvalidCommand
	case source.Asset != cmd.Asset || destination.Asset != cmd.Asset:
		return ErrAssetMismatch
	}

	switch cmd.Type {
	case Opening:
		if !source.Counterparty || destination.Counterparty {
			return ErrInvalidAccount
		}
		if destination.Sequence != 0 {
			return ErrAccountAlreadyOpened
		}
	case Adjustment:
		if source.Counterparty == destination.Counterparty {
			return ErrInvalidAccount
		}
	case Transfer, Reversal:
		if source.Counterparty || destination.Counterparty {
			return ErrInvalidAccount
		}
	}

	return nil
}

func (cmd Command) validateBalances(source, destination Account) error {
	switch {
	case !source.Counterparty && source.Balance < cmd.AmountMinor:
		return ErrInsufficientFunds
	case source.Balance < math.MinInt64+cmd.AmountMinor || destination.Balance > math.MaxInt64-cmd.AmountMinor ||
		source.Sequence == math.MaxInt64 || destination.Sequence == math.MaxInt64:
		return ErrNumericOverflow
	default:
		return nil
	}
}
