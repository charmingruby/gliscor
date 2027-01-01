INSERT INTO accounts (id, tenant_id, asset, opening_counterparty, posted_balance_minor, available_balance_minor, last_seq)
VALUES ('demo-opening', 'demo', 'BRL', true, -10000, -10000, 1),
       ('demo-alice', 'demo', 'BRL', false, 10000, 10000, 1),
       ('demo-bob', 'demo', 'BRL', false, 0, 0, 0);

INSERT INTO transactions (id, tenant_id, type, committed_at)
VALUES ('demo-opening-alice', 'demo', 'opening', now());

INSERT INTO posting (id, tenant_id, account_id, account_seq, transaction_id, asset, amount_minor)
VALUES ('demo-opening-alice-debit', 'demo', 'demo-opening', 1, 'demo-opening-alice', 'BRL', -10000),
       ('demo-opening-alice-credit', 'demo', 'demo-alice', 1, 'demo-opening-alice', 'BRL', 10000);
