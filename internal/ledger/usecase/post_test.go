package usecase_test

import (
	"context"
	"crypto/sha256"
	"sync"
	"testing"

	"github.com/charmingruby/erebor/store/postgrex"
	"github.com/stretchr/testify/require"

	"github.com/charmingruby/gliscor/internal/ledger/model"
	"github.com/charmingruby/gliscor/internal/ledger/repository"
	"github.com/charmingruby/gliscor/internal/ledger/usecase"
	"github.com/charmingruby/gliscor/internal/shared/customerr"
)

func TestPosting(t *testing.T) {
	db := postgrex.ConnectContainer(t, "lab_test", "db/ledger/migration")
	ctx := t.Context()
	_, err := db.ExecContext(ctx, `INSERT INTO accounts (id,tenant_id,asset,opening_counterparty)
		VALUES ('opening','tenant','BRL',true), ('source','tenant','BRL',false),
		('destination','tenant','BRL',false)`)
	require.NoError(t, err)

	uc := usecase.New(repository.NewTransactionManager(db))
	req := model.Request{TenantID: "tenant", ClientID: "client", Key: "open",
		Command: model.Command{Type: model.Opening, SourceAccountID: "opening",
			DestinationAccountID: "source", Asset: "BRL", AmountMinor: 100}}
	opened, err := uc.Post(ctx, req)
	require.NoError(t, err)
	require.NotEmpty(t, opened.TransactionID)

	// The previously stored key uses the same canonical field names and order.
	canonical := `{"type":"opening","source_account_id":"opening","destination_account_id":"source","asset":"BRL","amount_minor":100}`
	expectedHash := sha256.Sum256([]byte(canonical))
	var storedHash []byte
	require.NoError(
		t,
		db.GetContext(ctx, &storedHash, "SELECT request_hash FROM idempotency WHERE idempotency_key='open'"),
	)
	require.Equal(t, expectedHash[:], storedHash)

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
		replay, err := uc.Post(ctx, result.request)
		require.Equal(t, result.outcome, replay)

		if replay.Code == "" {
			require.NoError(t, result.err)
			require.NoError(t, err)
			successes++
		} else {
			require.True(t, customerr.IsType(result.err, customerr.TypeValidation))
			require.EqualError(t, err, "insufficient_funds")
			require.Equal(t, "insufficient_funds", replay.Code)
			declines++
		}

		result.request.Command.AmountMinor--
		_, err = uc.Post(ctx, result.request)
		require.True(t, customerr.IsType(err, customerr.TypeConflict))
	}
	require.Equal(t, 1, successes)
	require.Equal(t, 1, declines)

	_, err = db.ExecContext(ctx, "ALTER TABLE posting ADD CONSTRAINT reject_credit CHECK (amount_minor <> 10)")
	require.NoError(t, err)
	t.Cleanup(func() {
		_, err := db.ExecContext(context.Background(), "ALTER TABLE posting DROP CONSTRAINT reject_credit")
		require.NoError(t, err)
	})
	req.Key = "rollback"
	req.Command.AmountMinor = 10
	_, err = uc.Post(ctx, req)
	require.Error(t, err)

	var claims int
	require.NoError(t, db.GetContext(ctx, &claims, "SELECT count(*) FROM idempotency WHERE idempotency_key='rollback'"))
	require.Zero(t, claims)

	var entries int
	require.NoError(t, db.GetContext(ctx, &entries, "SELECT count(*) FROM posting WHERE tenant_id='tenant'"))
	require.Equal(t, 4, entries)

	var balances []int64
	require.NoError(t, db.SelectContext(
		ctx, &balances, "SELECT available_balance_minor FROM accounts WHERE tenant_id='tenant' ORDER BY id",
	))
	require.Equal(t, []int64{80, -100, 20}, balances)

	var unbalanced int
	require.NoError(t, db.GetContext(ctx, &unbalanced, `
		SELECT count(*) FROM (
			SELECT transaction_id FROM posting GROUP BY transaction_id HAVING count(*) <> 2 OR sum(amount_minor) <> 0
		) AS invalid_transfers`))
	require.Zero(t, unbalanced)
}

func TestConcurrentReplayUsesOnePosting(t *testing.T) {
	db := postgrex.ConnectContainer(t, "lab_test", "db/ledger/migration")
	ctx := t.Context()
	_, err := db.ExecContext(ctx, `INSERT INTO accounts (id,tenant_id,asset,opening_counterparty)
 VALUES ('opening','tenant','BRL',true), ('source','tenant','BRL',false)`)
	require.NoError(t, err)

	uc := usecase.New(repository.NewTransactionManager(db))
	req := model.Request{TenantID: "tenant", ClientID: "client", Key: "open",
		Command: model.Command{Type: model.Opening, SourceAccountID: "opening",
			DestinationAccountID: "source", Asset: "BRL", AmountMinor: 100}}
	var outcomes [2]model.Outcome
	var errs [2]error
	start := make(chan struct{})
	var workers sync.WaitGroup
	for index := range outcomes {
		workers.Go(func() {
			<-start
			outcomes[index], errs[index] = uc.Post(ctx, req)
		})
	}
	close(start)
	workers.Wait()

	require.NoError(t, errs[0])
	require.NoError(t, errs[1])
	require.NotEmpty(t, outcomes[0].TransactionID)
	require.Equal(t, outcomes[0], outcomes[1])

	var entries int
	require.NoError(t, db.GetContext(ctx, &entries, "SELECT count(*) FROM posting WHERE tenant_id='tenant'"))
	require.Equal(t, 2, entries)
}
