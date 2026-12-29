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
