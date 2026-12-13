ALTER TABLE transactions
    ADD COLUMN latitude  double precision,
    ADD COLUMN longitude double precision,
    ADD COLUMN address   text,
    ADD COLUMN city      text,
    ADD COLUMN region    text,
    ADD COLUMN country   text;

CREATE INDEX transactions_user_located_idx ON transactions (user_id, posted_on DESC)
    WHERE latitude IS NOT NULL AND longitude IS NOT NULL;
