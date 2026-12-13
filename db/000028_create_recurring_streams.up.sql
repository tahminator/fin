CREATE TABLE recurring_streams (
    id                        uuid           PRIMARY KEY DEFAULT uuidv7(),
    user_id                   uuid           NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    account_id                uuid           NOT NULL REFERENCES accounts (id) ON DELETE CASCADE,
    external_id               text,
    origin                    text           NOT NULL,
    direction                 text           NOT NULL,
    name                      text           NOT NULL,
    merchant_key              text           NOT NULL,
    frequency                 text           NOT NULL,
    last_amount               numeric(19, 4) NOT NULL,
    average_amount            numeric(19, 4) NOT NULL,
    currency                  text,
    first_on                  date           NOT NULL,
    last_on                   date           NOT NULL,
    next_on                   date,
    status                    text           NOT NULL,
    active                    boolean        NOT NULL,
    category                  text,
    category_detailed         text,
    transaction_external_ids  text[]         NOT NULL DEFAULT '{}',
    dismissed                 boolean        NOT NULL DEFAULT false,
    created_at                timestamptz    NOT NULL DEFAULT now(),
    updated_at                timestamptz    NOT NULL DEFAULT now(),
    UNIQUE (account_id, external_id)
);

CREATE UNIQUE INDEX recurring_streams_user_merchant_idx ON recurring_streams (account_id, merchant_key) WHERE origin = 'user';
CREATE INDEX recurring_streams_user_id_idx ON recurring_streams (user_id);
