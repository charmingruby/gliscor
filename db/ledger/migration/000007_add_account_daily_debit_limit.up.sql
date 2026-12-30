ALTER TABLE accounts
    ADD COLUMN daily_debit_limit_minor bigint CHECK (daily_debit_limit_minor >= 0);
