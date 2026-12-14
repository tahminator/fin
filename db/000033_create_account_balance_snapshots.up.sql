CREATE TABLE IF NOT EXISTS account_balance_snapshots (
    account_id       uuid           NOT NULL REFERENCES accounts (id) ON DELETE CASCADE,
    user_id          uuid           NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    day              date           NOT NULL,
    current_balance  numeric(19, 4) NOT NULL,
    created_at       timestamptz    NOT NULL DEFAULT now(),
    updated_at       timestamptz    NOT NULL DEFAULT now(),
    PRIMARY KEY (account_id, day)
);

CREATE INDEX IF NOT EXISTS account_balance_snapshots_user_id_day_idx ON account_balance_snapshots (user_id, day);

INSERT INTO account_balance_snapshots (account_id, user_id, day, current_balance)
SELECT a.id, a.user_id, current_date, a.current_balance
FROM accounts AS a
WHERE a.current_balance IS NOT NULL
ON CONFLICT (account_id, day) DO NOTHING;
