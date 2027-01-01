DELETE FROM posting
WHERE tenant_id = 'demo' AND id IN ('demo-opening-alice-debit', 'demo-opening-alice-credit');

DELETE FROM transactions WHERE tenant_id = 'demo' AND id = 'demo-opening-alice';

DELETE FROM accounts WHERE tenant_id = 'demo' AND id IN ('demo-opening', 'demo-alice', 'demo-bob');
