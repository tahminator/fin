ALTER TABLE transactions
    ADD COLUMN IF NOT EXISTS latitude    double precision,
    ADD COLUMN IF NOT EXISTS longitude   double precision,
    ADD COLUMN IF NOT EXISTS address     text,
    ADD COLUMN IF NOT EXISTS city        text,
    ADD COLUMN IF NOT EXISTS region      text,
    ADD COLUMN IF NOT EXISTS postal_code text,
    ADD COLUMN IF NOT EXISTS country     text;

ALTER TABLE transactions
    ADD COLUMN IF NOT EXISTS place_key text GENERATED ALWAYS AS (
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
