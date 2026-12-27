CREATE TABLE public.cdc_probe (
    id VARCHAR PRIMARY KEY
);

CREATE PUBLICATION ledger_cdc FOR TABLE public.cdc_probe WITH (publish = 'insert');
