UPDATE transactions
SET category = provider_category
WHERE category_override IS NOT NULL;

ALTER TABLE transactions
    DROP COLUMN category_override,
    DROP COLUMN provider_category;
