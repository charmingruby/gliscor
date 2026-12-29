CREATE TABLE IF NOT EXISTS transactions (
    id varchar PRIMARY KEY,
    tenant_id varchar NOT NULL,
    type varchar NOT NULL CHECK (type IN ('transfer', 'opening')),
    business_reference varchar,
    committed_at timestamptz NOT NULL,
    original_transaction_id varchar,
    UNIQUE (tenant_id, id),
    FOREIGN KEY (tenant_id, original_transaction_id) REFERENCES transactions (tenant_id, id)
);
