ALTER TABLE transactions
    ADD COLUMN provider_category text,
    ADD COLUMN category_override text;

UPDATE transactions
SET provider_category = category;
