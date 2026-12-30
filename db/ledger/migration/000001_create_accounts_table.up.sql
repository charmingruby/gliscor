CREATE TABLE accounts (
    id varchar PRIMARY KEY,
    tenant_id varchar NOT NULL,
    asset varchar NOT NULL,
    opening_counterparty boolean NOT NULL DEFAULT false,
    posted_balance_minor bigint NOT NULL DEFAULT 0,
    available_balance_minor bigint NOT NULL DEFAULT 0,
    daily_debit_limit_minor bigint CHECK (daily_debit_limit_minor >= 0),
    last_seq bigint NOT NULL DEFAULT 0 CHECK (last_seq >= 0),
    UNIQUE (tenant_id, id, asset),
    CHECK (posted_balance_minor = available_balance_minor),
    CHECK (opening_counterparty OR posted_balance_minor >= 0)
);

CREATE UNIQUE INDEX accounts_opening_counterparty_idx
    ON accounts (tenant_id, asset) WHERE opening_counterparty;

-- Local lab fixtures.
INSERT INTO accounts (id, tenant_id, asset, opening_counterparty, posted_balance_minor, available_balance_minor)
VALUES ('demo-opening', 'demo', 'BRL', true, -10000, -10000),
       ('demo-alice', 'demo', 'BRL', false, 10000, 10000),
       ('demo-bob', 'demo', 'BRL', false, 0, 0);
