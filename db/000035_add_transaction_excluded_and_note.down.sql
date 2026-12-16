ALTER TABLE transactions
    DROP COLUMN IF EXISTS note,
    DROP COLUMN IF EXISTS excluded;
