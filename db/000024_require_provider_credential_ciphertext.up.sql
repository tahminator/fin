ALTER TABLE user_provider_credentials
    ALTER COLUMN client_id_ciphertext SET NOT NULL,
    ALTER COLUMN secret_ciphertext SET NOT NULL;
