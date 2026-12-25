-- Reverts 000001_init_ledger.up.sql in reverse order.

DROP TABLE pay.payouts;
DROP TABLE pay.payments;
DROP TABLE pay.idempotency_keys;

DROP FUNCTION ledger.post_ledger_transaction(UUID);

DROP TRIGGER trg_ledger_transactions_seal_only ON ledger.ledger_transactions;
DROP FUNCTION ledger.ledger_transactions_seal_only();

DROP TRIGGER trg_ledger_transactions_insert_draft ON ledger.ledger_transactions;
DROP FUNCTION ledger.ledger_transactions_insert_draft();

DROP TRIGGER trg_ledger_transactions_no_truncate ON ledger.ledger_transactions;
DROP TRIGGER trg_ledger_transactions_no_delete ON ledger.ledger_transactions;
DROP FUNCTION ledger.ledger_transactions_no_delete();

DROP TRIGGER trg_journal_entries_no_truncate ON ledger.journal_entries;
DROP TRIGGER trg_journal_entries_append_only ON ledger.journal_entries;
DROP FUNCTION ledger.journal_entries_append_only();

DROP TRIGGER trg_journal_entries_before_insert ON ledger.journal_entries;
DROP FUNCTION ledger.journal_entries_before_insert();

DROP TRIGGER trg_ledger_accounts_open_balance ON ledger.ledger_accounts;
DROP FUNCTION ledger.ledger_accounts_open_balance();

DROP TABLE ledger.projection_watermarks;
DROP TABLE ledger.account_balances;
DROP TABLE ledger.journal_entries;
DROP TABLE ledger.ledger_transactions;
DROP TABLE ledger.merchant_api_keys;
DROP TABLE ledger.ledger_accounts;
DROP TABLE ledger.merchants;
DROP TABLE ledger.assets;

DROP FUNCTION ledger.is_uuid_v7(uuid);

DROP SCHEMA ops;
DROP SCHEMA chain;
DROP SCHEMA messaging;
DROP SCHEMA pay;
DROP SCHEMA ledger;
