package usecase_test

import (
	"sync"
	"testing"

	"github.com/charmingruby/erebor/store/postgrex"
	"github.com/stretchr/testify/require"

	"github.com/charmingruby/gliscor/internal/ledger/model"
	"github.com/charmingruby/gliscor/internal/ledger/repository"
	"github.com/charmingruby/gliscor/internal/ledger/usecase"
)

func TestPosting(t *testing.T) {
	db := postgrex.ConnectContainer(t, "lab_test", "db/ledger/migration")
	ctx := t.Context()
	_, err := db.ExecContext(ctx, `INSERT INTO accounts (id,tenant_id,asset,opening_counterparty)
		VALUES ('opening','tenant','BRL',true), ('source','tenant','BRL',false),
		('destination','tenant','BRL',false)`)
	require.NoError(t, err)

	repo := repository.New(db)
	uc := usecase.New(repo)
	req := model.Request{TenantID: "tenant", ClientID: "client", Key: "open",
		Command: model.Command{Type: model.Opening, SourceAccountID: "opening",
			DestinationAccountID: "source", Asset: "BRL", AmountMinor: 100}}
	opened, err := uc.Post(ctx, req)
	require.NoError(t, err)
	require.NotEmpty(t, opened.TransactionID)

	req.Command = model.Command{Type: model.Transfer, SourceAccountID: "source",
		DestinationAccountID: "destination", Asset: "BRL", AmountMinor: 80}
	type result struct {
		err     error
		outcome model.Outcome
		request model.Request
	}
	results := make(chan result, 2)
	start := make(chan struct{})
	var workers sync.WaitGroup
	for _, key := range []string{"first", "second"} {
		req := req
		req.Key = key
		workers.Go(func() {
			<-start
			outcome, err := uc.Post(ctx, req)
			results <- result{request: req, outcome: outcome, err: err}
		})
	}
	close(start)
	workers.Wait()
	close(results)

	successes, declines := 0, 0
	for result := range results {
		require.NoError(t, result.err)
		replay, err := uc.Post(ctx, result.request)
		require.NoError(t, err)
		require.Equal(t, result.outcome, replay)

		if replay.Code == "" {
			successes++
		} else {
			require.Equal(t, "insufficient_funds", replay.Code)
			declines++
		}

		result.request.Command.AmountMinor--
		_, err = uc.Post(ctx, result.request)
		require.ErrorIs(t, err, usecase.ErrKeyConflict)
	}
	require.Equal(t, 1, successes)
	require.Equal(t, 1, declines)
	require.NoError(t, repo.Verify(ctx))

	_, err = db.ExecContext(ctx, "ALTER TABLE posting ADD CONSTRAINT reject_credit CHECK (amount_minor <> 10)")
	require.NoError(t, err)
	req.Key = "rollback"
	req.Command.AmountMinor = 10
	_, err = uc.Post(ctx, req)
	require.Error(t, err)
	require.NoError(t, repo.Verify(ctx))

	var claims int
	require.NoError(t, db.GetContext(ctx, &claims, "SELECT count(*) FROM idempotency WHERE idempotency_key='rollback'"))
	require.Zero(t, claims)

	var entries int
	require.NoError(t, db.GetContext(ctx, &entries, "SELECT count(*) FROM posting"))
	require.Equal(t, 4, entries)

	_, err = db.ExecContext(
		ctx,
		`UPDATE accounts SET posted_balance_minor=21, available_balance_minor=21 WHERE id='source'`,
	)
	require.NoError(t, err)
	require.ErrorIs(t, repo.Verify(ctx), repository.ErrJournalMismatch)
}
