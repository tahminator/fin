ALTER TABLE transactions
    ADD COLUMN postal_code text;

ALTER TABLE transactions
    ADD COLUMN place_key text GENERATED ALWAYS AS (
        CASE
            WHEN latitude IS NULL AND city IS NOT NULL THEN lower(
                coalesce(address, '') || '|' ||
                city || '|' ||
                coalesce(region, '') || '|' ||
                coalesce(postal_code, '') || '|' ||
                coalesce(country, '')
            )
        END
    ) STORED;

CREATE INDEX transactions_place_key_idx ON transactions (place_key)
    WHERE place_key IS NOT NULL;
