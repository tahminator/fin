ALTER TABLE users
    ADD COLUMN IF NOT EXISTS connections_linked integer NOT NULL DEFAULT 0;

ALTER TABLE users
    DROP CONSTRAINT IF EXISTS users_connections_linked_check;

ALTER TABLE users
    ADD CONSTRAINT users_connections_linked_check CHECK (connections_linked >= 0);

UPDATE users AS u
SET connections_linked = GREATEST(
    u.connections_linked,
    (SELECT COUNT(*) FROM connections AS c WHERE c.user_id = u.id)
);
