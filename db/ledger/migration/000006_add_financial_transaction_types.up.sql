ALTER TABLE transactions
    DROP CONSTRAINT transactions_type_check,
    ADD CONSTRAINT transactions_type_check CHECK (type IN ('transfer', 'opening', 'adjustment', 'reversal')),
    ADD CONSTRAINT transactions_reversal_original_check CHECK (type <> 'reversal' OR original_transaction_id IS NOT NULL);

CREATE INDEX transactions_reversal_original_idx ON transactions (tenant_id, original_transaction_id)
    WHERE type = 'reversal';
