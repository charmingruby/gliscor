package repository

import (
	"context"
	"errors"
)

var ErrJournalMismatch = errors.New("ledger journal does not reconcile")

func (r *Repository) Verify(ctx context.Context) error {
	var mismatch bool
	err := r.db.GetContext(ctx, &mismatch, `
		WITH account_totals AS (
		    SELECT account_id, sum(amount_minor) AS balance, count(*) AS sequence,
		           max(account_seq) AS max_sequence
		    FROM posting GROUP BY account_id
		), transaction_totals AS (
		    SELECT transaction_id, asset, sum(amount_minor) AS balance, count(*) AS entries
		    FROM posting GROUP BY transaction_id, asset
		)
		SELECT EXISTS (
		    SELECT 1 FROM accounts a LEFT JOIN account_totals p ON p.account_id=a.id
		    WHERE a.posted_balance_minor <> coalesce(p.balance,0)
		       OR a.available_balance_minor <> coalesce(p.balance,0)
		       OR a.last_seq <> coalesce(p.sequence,0)
		       OR a.last_seq <> coalesce(p.max_sequence,0)
		) OR EXISTS (
		    SELECT 1 FROM transactions t
		    LEFT JOIN transaction_totals p ON p.transaction_id=t.id
		    GROUP BY t.id
		    HAVING count(p.asset) <> 1 OR bool_or(p.balance <> 0 OR p.entries < 2)
		)`)
	if err != nil {
		return err
	}
	if mismatch {
		return ErrJournalMismatch
	}

	return nil
}
