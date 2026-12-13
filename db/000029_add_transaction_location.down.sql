DROP INDEX transactions_user_located_idx;

ALTER TABLE transactions
    DROP COLUMN country,
    DROP COLUMN region,
    DROP COLUMN city,
    DROP COLUMN address,
    DROP COLUMN longitude,
    DROP COLUMN latitude;
