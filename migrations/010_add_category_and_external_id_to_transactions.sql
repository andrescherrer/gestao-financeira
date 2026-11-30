-- Migration: Add category_id and external_id to transactions
-- Description: Links transactions to categories and supports OFX FITID deduplication

ALTER TABLE transactions
    ADD COLUMN IF NOT EXISTS category_id UUID NULL,
    ADD COLUMN IF NOT EXISTS external_id VARCHAR(255) NULL;

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint WHERE conname = 'fk_transactions_category_id'
    ) THEN
        ALTER TABLE transactions
            ADD CONSTRAINT fk_transactions_category_id
            FOREIGN KEY (category_id) REFERENCES categories(id) ON DELETE SET NULL;
    END IF;
END $$;

CREATE INDEX IF NOT EXISTS idx_transactions_category_id ON transactions(category_id);

CREATE UNIQUE INDEX IF NOT EXISTS idx_transactions_user_account_external_id
    ON transactions(user_id, account_id, external_id)
    WHERE external_id IS NOT NULL AND deleted_at IS NULL;

COMMENT ON COLUMN transactions.category_id IS 'Optional foreign key to categories table';
COMMENT ON COLUMN transactions.external_id IS 'External identifier (e.g. OFX FITID) for import deduplication';
