CREATE TABLE IF NOT EXISTS custom_categories (
    id          uuid        PRIMARY KEY DEFAULT uuidv7(),
    user_id     uuid        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    name        text        NOT NULL,
    parent      text        NOT NULL,
    keywords    text[]      NOT NULL DEFAULT '{}',
    created_at  timestamptz NOT NULL DEFAULT now(),
    updated_at  timestamptz NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX IF NOT EXISTS custom_categories_user_id_name_idx ON custom_categories (user_id, lower(name));

ALTER TABLE transactions
    ADD COLUMN IF NOT EXISTS custom_category_id uuid REFERENCES custom_categories (id) ON DELETE SET NULL,
    ADD COLUMN IF NOT EXISTS custom_category_manual boolean NOT NULL DEFAULT false;

CREATE INDEX IF NOT EXISTS transactions_custom_category_id_idx ON transactions (custom_category_id) WHERE custom_category_id IS NOT NULL;

ALTER TABLE budgets
    ADD COLUMN IF NOT EXISTS custom_category_id uuid REFERENCES custom_categories (id) ON DELETE CASCADE;

ALTER TABLE budgets
    DROP CONSTRAINT IF EXISTS budgets_user_id_category_period_currency_key;

CREATE UNIQUE INDEX IF NOT EXISTS budgets_user_id_category_custom_category_id_period_currency_idx
    ON budgets (user_id, category, custom_category_id, period, currency) NULLS NOT DISTINCT;
