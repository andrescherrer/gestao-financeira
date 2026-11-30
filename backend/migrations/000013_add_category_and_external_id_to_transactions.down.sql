DROP INDEX IF EXISTS idx_transactions_user_account_external_id;
DROP INDEX IF EXISTS idx_transactions_category_id;

ALTER TABLE transactions
    DROP CONSTRAINT IF EXISTS fk_transactions_category_id;

ALTER TABLE transactions
    DROP COLUMN IF EXISTS external_id,
    DROP COLUMN IF EXISTS category_id;
