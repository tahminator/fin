DELETE FROM user_provider_credentials
WHERE client_id IS NULL
   OR secret IS NULL;

ALTER TABLE user_provider_credentials
    ALTER COLUMN client_id SET NOT NULL,
    ALTER COLUMN secret SET NOT NULL,
    DROP COLUMN client_id_ciphertext,
    DROP COLUMN secret_ciphertext;
