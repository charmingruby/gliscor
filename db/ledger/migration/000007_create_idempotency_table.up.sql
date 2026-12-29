CREATE TABLE IF NOT EXISTS idempotency (
    id varchar PRIMARY KEY,
    tenant_id varchar NOT NULL,
    client_id varchar NOT NULL,
    idempotency_key varchar NOT NULL,
    request_hash bytea NOT NULL,
    outcome_type varchar NOT NULL CHECK (outcome_type IN ('posted', 'declined')),
    outcome_payload jsonb NOT NULL,
    outcome_version integer NOT NULL DEFAULT 1,
    created_at timestamptz NOT NULL DEFAULT now(),
    expires_at timestamptz,
    UNIQUE (tenant_id, client_id, idempotency_key)
);
