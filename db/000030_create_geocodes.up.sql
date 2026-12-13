CREATE TABLE IF NOT EXISTS geocodes (
    place_key     text             PRIMARY KEY,
    latitude      double precision,
    longitude     double precision,
    looked_up_at  timestamptz      NOT NULL DEFAULT now()
);
