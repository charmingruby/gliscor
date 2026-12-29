package repository

import (
	"context"
	"database/sql/driver"
	"errors"
	"io"
	"net"
	"strings"

	"github.com/charmingruby/erebor/store/postgrex"
	"github.com/jmoiron/sqlx"
)

type sqlStateError interface {
	error
	SQLState() string
}

var ErrCommitUncertain = errors.New("posting commit could not be confirmed")

type TransactionManager struct {
	db *sqlx.DB
}

func NewTransactionManager(db *sqlx.DB) *TransactionManager {
	return &TransactionManager{db: db}
}

func (m *TransactionManager) Transact(ctx context.Context, fn func(*PostingRepository) error) error {
	readyToCommit := false
	err := postgrex.RunInTx(ctx, m.db, func(tx *sqlx.Tx) error {
		// Erebor opens with default isolation. Set it before the first query.
		if _, err := tx.ExecContext(ctx, "SET TRANSACTION ISOLATION LEVEL SERIALIZABLE"); err != nil {
			return err
		}

		repo, err := NewPostingRepository(tx)
		if err != nil {
			return err
		}

		if err := fn(repo); err != nil {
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

func IsSerializationFailure(err error) bool {
	state, ok := errors.AsType[sqlStateError](err)
	return ok && state.SQLState() == "40001"
}

func IsUnavailable(err error) bool {
	state, ok := errors.AsType[sqlStateError](err)
	_, networkError := errors.AsType[net.Error](err)
	return networkError || errors.Is(err, io.EOF) || errors.Is(err, ErrCommitUncertain) ||
		errors.Is(err, context.DeadlineExceeded) ||
		(ok && (IsSerializationFailure(err) || state.SQLState() == "57P01" ||
			strings.HasPrefix(state.SQLState(), "08"))) ||
		errors.Is(err, driver.ErrBadConn)
}
