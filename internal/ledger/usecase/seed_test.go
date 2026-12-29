package usecase_test

import (
	"testing"

	"github.com/charmingruby/erebor/store/postgrex"
	"github.com/stretchr/testify/require"

	"github.com/charmingruby/gliscor/internal/ledger/repository"
	"github.com/charmingruby/gliscor/internal/ledger/usecase"
)

func TestSeedReusesOpeningBalance(t *testing.T) {
	db := postgrex.ConnectContainer(t, "lab_test", "db/ledger/migration")
	ctx := t.Context()
	uc := usecase.New(repository.NewTransactionManager(db))

	first, err := uc.Seed(ctx, "fixture")
	require.NoError(t, err)
	require.NotEmpty(t, first.TransactionID)

	replay, err := uc.Seed(ctx, "fixture")
	require.NoError(t, err)
	require.Equal(t, first, replay)

	var balances []int64
	err = db.SelectContext(ctx, &balances, "SELECT available_balance_minor FROM accounts ORDER BY id")
	require.NoError(t, err)
	require.Equal(t, []int64{10000, 0, -10000}, balances)

	var postings int
	require.NoError(t, db.GetContext(ctx, &postings, "SELECT count(*) FROM posting"))
	require.Equal(t, 2, postings)
}
