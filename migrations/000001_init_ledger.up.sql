-- MockLedger v3.2.1 – initial schema.
-- Source of truth for the DDL design: docs/architecture/ledger-schema.md

CREATE SCHEMA ledger;
CREATE SCHEMA pay;
CREATE SCHEMA messaging;
CREATE SCHEMA chain;
CREATE SCHEMA ops;

-- Business ids are UUID version 7, generated in Go and supplied on insert.
-- is_uuid_v7 rejects any other version.
CREATE FUNCTION ledger.is_uuid_v7(p_id uuid) RETURNS boolean
LANGUAGE sql
IMMUTABLE
PARALLEL SAFE
AS $$
  SELECT substr(p_id::text, 15, 1) = '7'
     AND substr(p_id::text, 20, 1) IN ('8', '9', 'a', 'b')
$$;

-- ---------------------------------------------------------------------------
-- 1. Asset registry
-- ---------------------------------------------------------------------------

CREATE TABLE ledger.assets (
    asset_id         UUID     NOT NULL,
    asset_type       TEXT     NOT NULL,
    chain_id         BIGINT,
    contract_address TEXT,
    currency_code    TEXT,
    symbol           TEXT     NOT NULL,
    decimals         SMALLINT NOT NULL,
    is_active        BOOLEAN  NOT NULL DEFAULT true,
    PRIMARY KEY (asset_id),
    CONSTRAINT chk_assets_asset_id_v7 CHECK (ledger.is_uuid_v7(asset_id)),
    CONSTRAINT chk_asset_type_fields CHECK (
        (asset_type = 'ERC20'    AND chain_id IS NOT NULL AND contract_address IS NOT NULL AND contract_address = lower(contract_address) AND currency_code IS NULL) OR
        (asset_type = 'NATIVE'   AND chain_id IS NOT NULL AND contract_address IS NULL     AND currency_code IS NULL) OR
        (asset_type = 'FIAT_SIM' AND chain_id IS NULL     AND contract_address IS NULL     AND currency_code IS NOT NULL)
    )
);

CREATE UNIQUE INDEX uq_erc20_asset
    ON ledger.assets (chain_id, lower(contract_address))
    WHERE asset_type = 'ERC20';

CREATE UNIQUE INDEX uq_native_asset
    ON ledger.assets (chain_id)
    WHERE asset_type = 'NATIVE';

CREATE UNIQUE INDEX uq_fiat_asset
    ON ledger.assets (currency_code)
    WHERE asset_type = 'FIAT_SIM';

-- ---------------------------------------------------------------------------
-- 2. Chart of accounts, merchants, API keys
-- ---------------------------------------------------------------------------

CREATE TABLE ledger.merchants (
    id              UUID    NOT NULL,
    default_fee_bps INT     NOT NULL,
    payout_frozen   BOOLEAN NOT NULL DEFAULT false,
    PRIMARY KEY (id),
    CONSTRAINT chk_merchants_id_v7 CHECK (ledger.is_uuid_v7(id))
);

CREATE TABLE ledger.ledger_accounts (
    id               UUID NOT NULL,
    asset_id         UUID NOT NULL REFERENCES ledger.assets (asset_id),
    account_code     TEXT NOT NULL,
    account_class    TEXT NOT NULL,
    projection_class TEXT NOT NULL,
    merchant_id      UUID REFERENCES ledger.merchants (id),
    PRIMARY KEY (id),
    -- id is already the primary key. The pair exists so journal lines can reference
    -- (ledger_account_id, asset_id) and cannot name a different asset.
    CONSTRAINT uq_ledger_accounts_id_asset UNIQUE (id, asset_id),
    CONSTRAINT chk_ledger_accounts_id_v7 CHECK (ledger.is_uuid_v7(id)),
    CONSTRAINT chk_ledger_accounts_class CHECK (account_class IN ('ASSET', 'LIABILITY', 'EQUITY', 'REVENUE', 'EXPENSE')),
    CONSTRAINT chk_ledger_accounts_projection CHECK (projection_class IN ('SPENDABLE', 'REPORTING'))
);

CREATE UNIQUE INDEX uq_ledger_accounts_platform
    ON ledger.ledger_accounts (account_code, asset_id)
    WHERE merchant_id IS NULL;

CREATE UNIQUE INDEX uq_ledger_accounts_merchant
    ON ledger.ledger_accounts (merchant_id, account_code, asset_id)
    WHERE merchant_id IS NOT NULL;

CREATE TABLE ledger.merchant_api_keys (
    id           UUID        NOT NULL,
    merchant_id  UUID        NOT NULL REFERENCES ledger.merchants (id),
    name         TEXT        NOT NULL,
    key_prefix   TEXT        NOT NULL,
    key_hash     BYTEA       NOT NULL,
    last_used_at TIMESTAMPTZ,
    revoked_at   TIMESTAMPTZ,
    PRIMARY KEY (id),
    CONSTRAINT uq_merchant_api_keys_key_hash UNIQUE (key_hash),
    CONSTRAINT chk_merchant_api_keys_id_v7 CHECK (ledger.is_uuid_v7(id))
);

-- ---------------------------------------------------------------------------
-- 3. Ledger transactions and journal entries
-- ---------------------------------------------------------------------------

CREATE TABLE ledger.ledger_transactions (
    id                     UUID        NOT NULL,
    tx_type                TEXT        NOT NULL,
    reference_type         TEXT,
    reference_id           UUID,
    effective_block_number BIGINT,
    status                 TEXT        NOT NULL DEFAULT 'DRAFT',
    created_at             TIMESTAMPTZ NOT NULL DEFAULT now(),
    posted_at              TIMESTAMPTZ,
    PRIMARY KEY (id),
    CONSTRAINT chk_ledger_transactions_id_v7 CHECK (ledger.is_uuid_v7(id)),
    CONSTRAINT chk_ledger_transactions_reference_id_v7 CHECK (reference_id IS NULL OR ledger.is_uuid_v7(reference_id)),
    CONSTRAINT chk_ledger_transactions_status CHECK (status IN ('DRAFT', 'POSTED')),
    CONSTRAINT chk_ledger_transactions_posted_at CHECK (
        (status = 'DRAFT' AND posted_at IS NULL) OR (status = 'POSTED' AND posted_at IS NOT NULL)
    )
);

CREATE TABLE ledger.journal_entries (
    id                    BIGINT        GENERATED ALWAYS AS IDENTITY,
    ledger_transaction_id UUID          NOT NULL REFERENCES ledger.ledger_transactions (id),
    ledger_account_id     UUID          NOT NULL REFERENCES ledger.ledger_accounts (id),
    asset_id              UUID          NOT NULL REFERENCES ledger.assets (asset_id),
    direction             TEXT          NOT NULL,
    amount                NUMERIC(78,0) NOT NULL,
    tx_xid                xid8          NOT NULL DEFAULT pg_current_xact_id(),
    PRIMARY KEY (id),
    CONSTRAINT fk_journal_entries_account_asset
        FOREIGN KEY (ledger_account_id, asset_id)
        REFERENCES ledger.ledger_accounts (id, asset_id),
    CONSTRAINT chk_journal_entries_direction CHECK (direction IN ('DEBIT', 'CREDIT')),
    CONSTRAINT chk_journal_entries_amount CHECK (amount >= 0)
);

-- Index names cannot be schema-qualified; they live in the schema of their table (ledger).
CREATE INDEX idx_journal_entries_xid_id ON ledger.journal_entries (tx_xid, id);
CREATE INDEX idx_journal_entries_ledger_transaction_id ON ledger.journal_entries (ledger_transaction_id);
CREATE INDEX idx_journal_entries_ledger_account_id ON ledger.journal_entries (ledger_account_id);

-- ---------------------------------------------------------------------------
-- 5. Balances
-- ---------------------------------------------------------------------------

CREATE TABLE ledger.account_balances (
    ledger_account_id UUID          NOT NULL REFERENCES ledger.ledger_accounts (id),
    balance           NUMERIC(78,0) NOT NULL DEFAULT 0,
    updated_at        TIMESTAMPTZ   NOT NULL DEFAULT now(),
    PRIMARY KEY (ledger_account_id),
    CONSTRAINT chk_account_balances_balance CHECK (balance >= 0)
);

CREATE TABLE ledger.projection_watermarks (
    id                   SMALLINT NOT NULL DEFAULT 1,
    watermark_xid        xid8     NOT NULL,
    watermark_journal_id BIGINT   NOT NULL,
    PRIMARY KEY (id),
    CONSTRAINT chk_projection_watermarks_single_row CHECK (id = 1)
);

INSERT INTO ledger.projection_watermarks (id, watermark_xid, watermark_journal_id)
VALUES (1, '0'::xid8, 0);

-- ---------------------------------------------------------------------------
-- Triggers. They fire for every role, including the table owner.
-- ---------------------------------------------------------------------------

CREATE FUNCTION ledger.ledger_accounts_open_balance() RETURNS trigger
LANGUAGE plpgsql AS $$
BEGIN
    INSERT INTO ledger.account_balances (ledger_account_id, balance)
    VALUES (NEW.id, 0);
    RETURN NULL;
END $$;

CREATE TRIGGER trg_ledger_accounts_open_balance
    AFTER INSERT ON ledger.ledger_accounts
    FOR EACH ROW EXECUTE FUNCTION ledger.ledger_accounts_open_balance();

CREATE FUNCTION ledger.journal_entries_before_insert() RETURNS trigger
LANGUAGE plpgsql AS $$
DECLARE
    v_status TEXT;
BEGIN
    -- The reporting watermark orders by tx_xid. A supplied value is ignored.
    NEW.tx_xid := pg_current_xact_id();

    SELECT status INTO v_status
    FROM ledger.ledger_transactions
    WHERE id = NEW.ledger_transaction_id
    FOR UPDATE;

    IF v_status IS DISTINCT FROM 'DRAFT' THEN
        RAISE EXCEPTION 'ledger transaction % is not DRAFT', NEW.ledger_transaction_id;
    END IF;
    RETURN NEW;
END $$;

CREATE TRIGGER trg_journal_entries_before_insert
    BEFORE INSERT ON ledger.journal_entries
    FOR EACH ROW EXECUTE FUNCTION ledger.journal_entries_before_insert();

CREATE FUNCTION ledger.journal_entries_append_only() RETURNS trigger
LANGUAGE plpgsql AS $$
BEGIN
    RAISE EXCEPTION 'ledger.journal_entries is append-only (% rejected)', TG_OP;
END $$;

CREATE TRIGGER trg_journal_entries_append_only
    BEFORE UPDATE OR DELETE ON ledger.journal_entries
    FOR EACH ROW EXECUTE FUNCTION ledger.journal_entries_append_only();

CREATE TRIGGER trg_journal_entries_no_truncate
    BEFORE TRUNCATE ON ledger.journal_entries
    FOR EACH STATEMENT EXECUTE FUNCTION ledger.journal_entries_append_only();

CREATE FUNCTION ledger.ledger_transactions_no_delete() RETURNS trigger
LANGUAGE plpgsql AS $$
BEGIN
    RAISE EXCEPTION 'ledger.ledger_transactions rows cannot be removed (% rejected)', TG_OP;
END $$;

CREATE TRIGGER trg_ledger_transactions_no_delete
    BEFORE DELETE ON ledger.ledger_transactions
    FOR EACH ROW EXECUTE FUNCTION ledger.ledger_transactions_no_delete();

CREATE TRIGGER trg_ledger_transactions_no_truncate
    BEFORE TRUNCATE ON ledger.ledger_transactions
    FOR EACH STATEMENT EXECUTE FUNCTION ledger.ledger_transactions_no_delete();

-- POSTED is reached only by ledger.post_ledger_transaction. An insert that arrives
-- already sealed would have no journal lines and would skip the balance update.
CREATE FUNCTION ledger.ledger_transactions_insert_draft() RETURNS trigger
LANGUAGE plpgsql AS $$
BEGIN
    IF NEW.status IS DISTINCT FROM 'DRAFT' THEN
        RAISE EXCEPTION 'ledger transaction % must be inserted as DRAFT', NEW.id;
    END IF;
    RETURN NEW;
END $$;

CREATE TRIGGER trg_ledger_transactions_insert_draft
    BEFORE INSERT ON ledger.ledger_transactions
    FOR EACH ROW EXECUTE FUNCTION ledger.ledger_transactions_insert_draft();

-- ledger.sealing_tx is set only by ledger.post_ledger_transaction, so a direct
-- UPDATE ... SET status = 'POSTED' is rejected even for the table owner.
CREATE FUNCTION ledger.ledger_transactions_seal_only() RETURNS trigger
LANGUAGE plpgsql AS $$
BEGIN
    IF NOT (
        OLD.status = 'DRAFT' AND NEW.status = 'POSTED'
        AND NEW.posted_at IS NOT NULL
        AND NEW.id                     IS NOT DISTINCT FROM OLD.id
        AND NEW.tx_type                IS NOT DISTINCT FROM OLD.tx_type
        AND NEW.reference_type         IS NOT DISTINCT FROM OLD.reference_type
        AND NEW.reference_id           IS NOT DISTINCT FROM OLD.reference_id
        AND NEW.effective_block_number IS NOT DISTINCT FROM OLD.effective_block_number
        AND NEW.created_at             IS NOT DISTINCT FROM OLD.created_at
    ) THEN
        RAISE EXCEPTION 'only DRAFT -> POSTED sealing is allowed on ledger transaction %', OLD.id;
    END IF;

    IF current_setting('ledger.sealing_tx', true) IS DISTINCT FROM OLD.id::text THEN
        RAISE EXCEPTION 'ledger transaction % can only be sealed by ledger.post_ledger_transaction', OLD.id;
    END IF;
    RETURN NEW;
END $$;

CREATE TRIGGER trg_ledger_transactions_seal_only
    BEFORE UPDATE ON ledger.ledger_transactions
    FOR EACH ROW EXECUTE FUNCTION ledger.ledger_transactions_seal_only();

-- ---------------------------------------------------------------------------
-- 4. post_ledger_transaction
-- ---------------------------------------------------------------------------

CREATE FUNCTION ledger.post_ledger_transaction(p_ledger_transaction_id UUID) RETURNS void
LANGUAGE plpgsql AS $$
DECLARE
    v_status     TEXT;
    v_line_count BIGINT;
    v_asset_id   UUID;
    v_balance    NUMERIC(78,0);
    r            RECORD;
BEGIN
    -- 1. Lock the parent row; it must exist and be DRAFT.
    SELECT status INTO v_status
    FROM ledger.ledger_transactions
    WHERE id = p_ledger_transaction_id
    FOR UPDATE;

    IF NOT FOUND THEN
        RAISE EXCEPTION 'ledger transaction % does not exist', p_ledger_transaction_id;
    END IF;
    IF v_status <> 'DRAFT' THEN
        RAISE EXCEPTION 'ledger transaction % is not DRAFT', p_ledger_transaction_id;
    END IF;

    -- 2. At least two journal lines.
    SELECT count(*) INTO v_line_count
    FROM ledger.journal_entries
    WHERE ledger_transaction_id = p_ledger_transaction_id;

    IF v_line_count < 2 THEN
        RAISE EXCEPTION 'ledger transaction % has % journal lines, at least 2 required',
            p_ledger_transaction_id, v_line_count;
    END IF;

    -- 3. Every line was inserted by this transaction. tx_xid is fixed at insert and
    -- is what the reporting watermark orders by, so sealing a committed DRAFT later
    -- would leave those lines behind the watermark.
    IF EXISTS (
        SELECT 1
        FROM ledger.journal_entries
        WHERE ledger_transaction_id = p_ledger_transaction_id
          AND tx_xid IS DISTINCT FROM pg_current_xact_id()
    ) THEN
        RAISE EXCEPTION 'ledger transaction % has journal lines from another transaction',
            p_ledger_transaction_id;
    END IF;

    -- 4. Debits equal credits for every asset.
    SELECT asset_id INTO v_asset_id
    FROM ledger.journal_entries
    WHERE ledger_transaction_id = p_ledger_transaction_id
    GROUP BY asset_id
    HAVING sum(CASE WHEN direction = 'DEBIT'  THEN amount ELSE 0 END)
        <> sum(CASE WHEN direction = 'CREDIT' THEN amount ELSE 0 END)
    LIMIT 1;

    IF FOUND THEN
        RAISE EXCEPTION 'ledger transaction % is unbalanced for asset %', p_ledger_transaction_id, v_asset_id;
    END IF;

    -- 5. Apply deltas to SPENDABLE balances only, locking rows in ledger_account_id order.
    FOR r IN
        SELECT je.ledger_account_id,
               sum(CASE WHEN (la.account_class IN ('ASSET', 'EXPENSE')) = (je.direction = 'DEBIT')
                        THEN je.amount ELSE -je.amount END) AS delta
        FROM ledger.journal_entries je
        JOIN ledger.ledger_accounts la ON la.id = je.ledger_account_id
        WHERE je.ledger_transaction_id = p_ledger_transaction_id
          AND la.projection_class = 'SPENDABLE'
        GROUP BY je.ledger_account_id
        ORDER BY je.ledger_account_id
    LOOP
        SELECT balance INTO v_balance
        FROM ledger.account_balances
        WHERE ledger_account_id = r.ledger_account_id
        FOR UPDATE;

        IF NOT FOUND THEN
            RAISE EXCEPTION 'ledger account % has no account_balances row', r.ledger_account_id;
        END IF;
        IF v_balance + r.delta < 0 THEN
            RAISE EXCEPTION 'posting ledger transaction % would make balance of ledger account % negative',
                p_ledger_transaction_id, r.ledger_account_id
                USING ERRCODE = 'check_violation';
        END IF;

        UPDATE ledger.account_balances
        SET balance    = balance + r.delta,
            updated_at = now()
        WHERE ledger_account_id = r.ledger_account_id;
    END LOOP;

    -- 6. Seal.
    PERFORM set_config('ledger.sealing_tx', p_ledger_transaction_id::text, true);

    UPDATE ledger.ledger_transactions
    SET status    = 'POSTED',
        posted_at = now()
    WHERE id = p_ledger_transaction_id;

    PERFORM set_config('ledger.sealing_tx', '', true);
END $$;

-- ---------------------------------------------------------------------------
-- 6. pay: idempotency keys, payments, payouts
-- ---------------------------------------------------------------------------

CREATE TABLE pay.idempotency_keys (
    id              UUID        NOT NULL,
    merchant_id     UUID        NOT NULL REFERENCES ledger.merchants (id),
    idempotency_key TEXT        NOT NULL,
    request_hash    BYTEA       NOT NULL,
    resource_type   TEXT        NOT NULL,
    -- Not a foreign key: it points at pay.payments or pay.payouts depending on resource_type.
    resource_id     UUID        NOT NULL,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (id),
    CONSTRAINT uq_idempotency_keys_merchant_key UNIQUE (merchant_id, idempotency_key),
    CONSTRAINT chk_idempotency_keys_id_v7 CHECK (ledger.is_uuid_v7(id)),
    CONSTRAINT chk_idempotency_keys_resource_id_v7 CHECK (ledger.is_uuid_v7(resource_id)),
    CONSTRAINT chk_idempotency_keys_resource_type CHECK (resource_type IN ('payment', 'payout'))
);

CREATE TABLE pay.payments (
    id              UUID          NOT NULL,
    merchant_id     UUID          NOT NULL REFERENCES ledger.merchants (id),
    asset_id        UUID          NOT NULL REFERENCES ledger.assets (asset_id),
    amount          NUMERIC(78,0) NOT NULL,
    fee_bps         INT           NOT NULL,
    fee             NUMERIC(78,0) NOT NULL,
    merchant_amount NUMERIC(78,0) NOT NULL,
    expires_at      TIMESTAMPTZ   NOT NULL,
    status          TEXT          NOT NULL DEFAULT 'pending',
    created_at      TIMESTAMPTZ   NOT NULL DEFAULT now(),
    PRIMARY KEY (id),
    CONSTRAINT chk_payments_id_v7 CHECK (ledger.is_uuid_v7(id)),
    CONSTRAINT chk_payments_status CHECK (status IN ('pending', 'confirming', 'safe_confirmed', 'succeeded')),
    CONSTRAINT chk_payments_non_negative CHECK (amount >= 0 AND fee >= 0 AND merchant_amount >= 0 AND fee_bps >= 0),
    -- div truncates, which equals floor for non-negative operands.
    CONSTRAINT chk_payments_fee CHECK (fee = div(amount * fee_bps, 10000) AND merchant_amount = amount - fee)
);

CREATE TABLE pay.payouts (
    id                  UUID          NOT NULL,
    merchant_id         UUID          NOT NULL REFERENCES ledger.merchants (id),
    asset_id            UUID          NOT NULL REFERENCES ledger.assets (asset_id),
    amount              NUMERIC(78,0) NOT NULL,
    destination_address TEXT          NOT NULL,
    status              TEXT          NOT NULL DEFAULT 'pending',
    created_at          TIMESTAMPTZ   NOT NULL DEFAULT now(),
    PRIMARY KEY (id),
    CONSTRAINT chk_payouts_id_v7 CHECK (ledger.is_uuid_v7(id)),
    CONSTRAINT chk_payouts_status CHECK (status IN ('pending', 'succeeded', 'failed')),
    CONSTRAINT chk_payouts_amount CHECK (amount >= 0),
    CONSTRAINT chk_payouts_destination_lowercase CHECK (destination_address = lower(destination_address))
);

-- TODO(M1): messaging schema
--   [ ] messaging.aggregate_sequences, messaging.outbox_events (UNIQUE aggregate_type, aggregate_id, aggregate_sequence)
--   [ ] messaging.inbox_events
-- TODO(M2): chain schema
--   [ ] chain.siwe_nonces
--   [ ] chain.chain_checkpoints, chain.payout_txs, chain.wallet_nonces
-- TODO(M2): ops schema
--   [ ] ops.users (minimal: id, display_name, system_role) – FK target for repair_proposals;
--       login columns are added in 000002
--   [ ] ops.discrepancies, ops.repair_proposals (CHECK operator_id <> approver_id), ops.repair_proposal_events
