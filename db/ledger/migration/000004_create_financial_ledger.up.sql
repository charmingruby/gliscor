CREATE TABLE accounts (
    id varchar PRIMARY KEY,
    tenant_id varchar NOT NULL,
    asset varchar NOT NULL,
    opening_counterparty boolean NOT NULL DEFAULT false,
    posted_balance_minor bigint NOT NULL DEFAULT 0,
    available_balance_minor bigint NOT NULL DEFAULT 0,
    last_seq bigint NOT NULL DEFAULT 0 CHECK (last_seq >= 0),
    UNIQUE (tenant_id, id, asset),
    CHECK (posted_balance_minor = available_balance_minor),
    CHECK (opening_counterparty OR posted_balance_minor >= 0)
);

CREATE UNIQUE INDEX accounts_opening_counterparty_idx
    ON accounts (tenant_id, asset) WHERE opening_counterparty;

CREATE TABLE transactions (
    id varchar PRIMARY KEY,
    tenant_id varchar NOT NULL,
    type varchar NOT NULL CHECK (type IN ('transfer', 'opening')),
    business_reference varchar,
    committed_at timestamptz NOT NULL,
    original_transaction_id varchar,
    UNIQUE (tenant_id, id),
    FOREIGN KEY (tenant_id, original_transaction_id) REFERENCES transactions (tenant_id, id)
);

CREATE TABLE posting (
    id varchar PRIMARY KEY,
    tenant_id varchar NOT NULL,
    account_id varchar NOT NULL,
    account_seq bigint NOT NULL CHECK (account_seq > 0),
    transaction_id varchar NOT NULL,
    asset varchar NOT NULL,
    amount_minor bigint NOT NULL CHECK (amount_minor <> 0),
    UNIQUE (tenant_id, account_id, account_seq),
    FOREIGN KEY (tenant_id, account_id, asset) REFERENCES accounts (tenant_id, id, asset),
    FOREIGN KEY (tenant_id, transaction_id) REFERENCES transactions (tenant_id, id)
);

CREATE INDEX posting_transaction_idx ON posting (tenant_id, transaction_id);

CREATE TABLE idempotency (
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
