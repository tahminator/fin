ALTER TABLE user_provider_credentials
    ALTER COLUMN client_id_ciphertext DROP NOT NULL,
    ALTER COLUMN secret_ciphertext DROP NOT NULL;
