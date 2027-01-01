package model

import "time"

type Header struct {
	CommittedAt time.Time `bson:"committed_at" json:"committed_at"`
	ID          string    `bson:"id"           json:"id"`
	TenantID    string    `bson:"tenant_id"    json:"tenant_id"`
}

type PendingTransaction struct {
	FirstSeenAt time.Time                `bson:"first_seen_at"`
	Header      *Header                  `bson:"header"`
	Postings    map[string]StagedPosting `bson:"postings"`
	ID          string                   `bson:"_id"`
	Applied     bool                     `bson:"applied"`
}
