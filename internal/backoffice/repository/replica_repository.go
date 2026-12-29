package repository

import (
	"context"

	"github.com/charmingruby/erebor/store/postgrex"
)

const readRecovery = "read replica recovery status"

type ReplicaRepository struct {
	stmts *postgrex.Statements
}

var replicaQueries = map[string]string{
	readRecovery: "SELECT pg_is_in_recovery() AS in_recovery",
}

func NewReplicaRepository(db postgrex.Querier) (*ReplicaRepository, error) {
	stmts, err := postgrex.Prepare(db, replicaQueries)
	if err != nil {
		return nil, err
	}

	return &ReplicaRepository{stmts: stmts}, nil
}

type recoveryStatus struct {
	InRecovery bool `db:"in_recovery"`
}

func (r *ReplicaRepository) InRecovery(ctx context.Context) (bool, error) {
	status, err := postgrex.One[recoveryStatus](ctx, r.stmts, readRecovery)
	return status != nil && status.InRecovery, err
}
