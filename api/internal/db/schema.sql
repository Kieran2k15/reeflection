-- rktube database schema.

-- One row per person. id is the rktube user ID
CREATE TABLE IF NOT EXISTS users (
    id          uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    email       text        NOT NULL DEFAULT '',
    name        text        NOT NULL DEFAULT '',
    created_at  timestamptz NOT NULL DEFAULT now()
);

-- Many-to-one mapping from identies to user, in order to support more
-- login methods in the future
CREATE TABLE IF NOT EXISTS identities (
    provider     text        NOT NULL,     -- ex "google"
    provider_id  text        NOT NULL,     -- the provider's ID for this person
    user_id      uuid        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    created_at   timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (provider, provider_id)
);

-- Fast lookup of all login methods for a user
CREATE INDEX IF NOT EXISTS identities_user_id ON identities (user_id);
