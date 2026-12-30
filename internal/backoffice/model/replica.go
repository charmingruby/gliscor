package model

type Replica struct {
	ReplayLSN string `db:"replay_lsn" json:"replay_lsn"`
	Freshness string `db:"freshness"  json:"freshness"`
}
