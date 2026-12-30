package repository

import (
	"context"

	"github.com/charmingruby/erebor/store/postgrex"

	"github.com/charmingruby/gliscor/internal/backoffice/model"
)

const readFreshReplica = "readFreshReplica"

var replicaQueries = map[string]string{
	readFreshReplica: `SELECT pg_last_wal_replay_lsn()::text AS replay_lsn, 'caught_up' AS freshness
		FROM pg_stat_wal_receiver
		WHERE pg_is_in_recovery()
			AND pg_get_wal_replay_pause_state() = 'not paused'
			AND status = 'streaming'
			AND last_msg_receipt_time >= clock_timestamp() - interval '45 seconds'
			AND pg_last_wal_replay_lsn() >= GREATEST(latest_end_lsn, flushed_lsn)`,
}

type ReplicaRepository struct {
	stmts *postgrex.Statements
}

func NewReplicaRepository(db postgrex.Querier) (*ReplicaRepository, error) {
	stmts, err := postgrex.Prepare(db, replicaQueries)
	if err != nil {
		return nil, err
	}

	return &ReplicaRepository{stmts: stmts}, nil
}

func (r *ReplicaRepository) Fresh(ctx context.Context) (*model.Replica, error) {
	return postgrex.One[model.Replica](ctx, r.stmts, readFreshReplica)
}
