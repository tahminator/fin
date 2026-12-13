ALTER TABLE user_provider_credentials
    ADD COLUMN client_id_ciphertext text,
    ADD COLUMN secret_ciphertext    text,
    ALTER COLUMN client_id DROP NOT NULL,
    ALTER COLUMN secret DROP NOT NULL;
