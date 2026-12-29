package repository

import (
	"context"
	"errors"

	"github.com/charmingruby/erebor/store/postgrex"
)

var ErrJournalMismatch = errors.New("ledger journal does not reconcile")

type journalCheck struct {
	Mismatch bool `db:"mismatch"`
}

func (r *PostingRepository) Verify(ctx context.Context) error {
	result, err := postgrex.One[journalCheck](ctx, r.statements, verifyJournal)
	if err != nil {
		return err
	}
	if result == nil || result.Mismatch {
		return ErrJournalMismatch
	}
	return nil
}
