ALTER TABLE transactions
    DROP COLUMN IF EXISTS place_key,
    DROP COLUMN IF EXISTS country,
    DROP COLUMN IF EXISTS postal_code,
    DROP COLUMN IF EXISTS region,
    DROP COLUMN IF EXISTS city,
    DROP COLUMN IF EXISTS address,
    DROP COLUMN IF EXISTS longitude,
    DROP COLUMN IF EXISTS latitude;
