DROP INDEX IF EXISTS budgets_user_id_category_custom_category_id_period_currency_idx;

DELETE FROM budgets
WHERE custom_category_id IS NOT NULL;

ALTER TABLE budgets
    DROP COLUMN IF EXISTS custom_category_id;

ALTER TABLE budgets
    ADD CONSTRAINT budgets_user_id_category_period_currency_key UNIQUE NULLS NOT DISTINCT (user_id, category, period, currency);

ALTER TABLE transactions
    DROP COLUMN IF EXISTS custom_category_manual,
    DROP COLUMN IF EXISTS custom_category_id;

DROP TABLE IF EXISTS custom_categories;
