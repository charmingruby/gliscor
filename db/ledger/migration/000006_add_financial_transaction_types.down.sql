DROP INDEX transactions_reversal_original_idx;

ALTER TABLE transactions
    DROP CONSTRAINT transactions_type_check,
    DROP CONSTRAINT transactions_reversal_original_check,
    ADD CONSTRAINT transactions_type_check CHECK (type IN ('transfer', 'opening'));
