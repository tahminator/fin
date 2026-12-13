ALTER TABLE user_provider_credentials
    ADD COLUMN client_id text,
    ADD COLUMN secret    text;
