CREATE TABLE IF NOT EXISTS posting (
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

CREATE INDEX IF NOT EXISTS posting_transaction_idx ON posting (tenant_id, transaction_id);
