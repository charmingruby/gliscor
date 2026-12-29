package repository

import (
	"context"
	"database/sql/driver"
	"errors"
	"io"
	"math/rand/v2"
	"net"
	"strings"
	"time"

	"github.com/charmingruby/erebor/store/postgrex"
	"github.com/jmoiron/sqlx"
)

type sqlStateError interface {
	error
	SQLState() string
}

var ErrCommitUncertain = errors.New("posting commit could not be confirmed")

type Transaction struct {
	Accounts     *AccountRepository
	Transactions *TransactionRepository
	Postings     *PostingRepository
	Idempotency  *IdempotencyRepository
}

type TransactionManager struct {
	db *sqlx.DB
}

func NewTransactionManager(db *sqlx.DB) *TransactionManager {
	return &TransactionManager{db: db}
}

// Transact retries serialization failures. Its callback may run more than once.
func (m *TransactionManager) Transact(ctx context.Context, fn func(Transaction) error) error {
	for attempt := 0; ; attempt++ {
		err := m.transact(ctx, fn)
		if !isSerializationFailure(err) || attempt == 3 {
			return err
		}

		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(time.Duration(1+rand.IntN(10<<attempt)) * time.Millisecond):
		}
	}
}

func (m *TransactionManager) transact(ctx context.Context, fn func(Transaction) error) error {
	readyToCommit := false
	err := postgrex.RunInTx(ctx, m.db, func(tx *sqlx.Tx) error {
		// Erebor opens with default isolation. Set it before the first query.
		if _, err := tx.ExecContext(ctx, "SET TRANSACTION ISOLATION LEVEL SERIALIZABLE"); err != nil {
			return err
		}

		accounts, err := NewAccountRepository(tx)
		if err != nil {
			return err
		}
		transactions, err := NewTransactionRepository(tx)
		if err != nil {
			return err
		}
		postings, err := NewPostingRepository(tx)
		if err != nil {
			return err
		}
		idempotency, err := NewIdempotencyRepository(tx)
		if err != nil {
			return err
		}
		if err := fn(
			Transaction{Accounts: accounts, Transactions: transactions, Postings: postings, Idempotency: idempotency},
		); err != nil {
			return err
		}

		readyToCommit = true
		return nil
	})
	if err != nil && readyToCommit {
		if _, ok := errors.AsType[sqlStateError](err); !ok {
			return errors.Join(ErrCommitUncertain, err)
		}
	}
	return err
}

func isSerializationFailure(err error) bool {
	state, ok := errors.AsType[sqlStateError](err)
	return ok && state.SQLState() == "40001"
}

func IsUnavailable(err error) bool {
	state, ok := errors.AsType[sqlStateError](err)
	_, networkError := errors.AsType[net.Error](err)
	return networkError || errors.Is(err, io.EOF) || errors.Is(err, ErrCommitUncertain) ||
		errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) ||
		(ok && (isSerializationFailure(err) || state.SQLState() == "57P01" ||
			strings.HasPrefix(state.SQLState(), "08"))) ||
		errors.Is(err, driver.ErrBadConn)
}
