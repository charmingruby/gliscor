CREATE INDEX transactions_tenant_committed_at_idx ON transactions (tenant_id, committed_at DESC, id DESC);
