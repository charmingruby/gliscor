CREATE TABLE transactions (
    id varchar PRIMARY KEY,
    tenant_id varchar NOT NULL,
    type varchar NOT NULL CHECK (type IN ('transfer', 'opening', 'adjustment', 'reversal')),
    business_reference varchar,
    committed_at timestamptz NOT NULL,
    original_transaction_id varchar,
    CONSTRAINT transactions_reversal_original_check CHECK (type <> 'reversal' OR original_transaction_id IS NOT NULL),
    UNIQUE (tenant_id, id),
    FOREIGN KEY (tenant_id, original_transaction_id) REFERENCES transactions (tenant_id, id)
);

CREATE INDEX transactions_reversal_original_idx ON transactions (tenant_id, original_transaction_id)
    WHERE type = 'reversal';

CREATE INDEX transactions_tenant_committed_at_idx ON transactions (tenant_id, committed_at DESC, id DESC);
