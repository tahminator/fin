DROP INDEX transactions_place_key_idx;

ALTER TABLE transactions
    DROP COLUMN place_key,
    DROP COLUMN postal_code;
