CREATE TABLE budgets (
    id          uuid           PRIMARY KEY DEFAULT uuidv7(),
    user_id     uuid           NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    category    text,
    period      text           NOT NULL,
    amount      numeric(19, 4) NOT NULL,
    currency    text           NOT NULL,
    created_at  timestamptz    NOT NULL DEFAULT now(),
    updated_at  timestamptz    NOT NULL DEFAULT now(),
    UNIQUE NULLS NOT DISTINCT (user_id, category, period, currency)
);
