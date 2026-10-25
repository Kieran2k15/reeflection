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

CREATE TABLE IF NOT EXISTS dives (
    id                uuid             PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id           uuid             NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    file_key          text             NOT NULL,     -- S3 key of the original file
    file_dive_index   int              NOT NULL,     -- which dive in that file, from 0
    filename          text             NOT NULL DEFAULT '',
    format            text             NOT NULL,     -- "fit" or "uddf"
    start_time        timestamptz      NOT NULL,
    duration_seconds  int              NOT NULL,
    max_depth_m       double precision NOT NULL,
    min_temp_c        double precision,              -- NULL if the file has no temperatures
    samples           jsonb            NOT NULL,     -- [{"t": 0, "depth_m": 0, "temp_c": 28}, ...]
    created_at        timestamptz      NOT NULL DEFAULT now(),
    
    UNIQUE (user_id, file_key, file_dive_index)
);

-- Fast list of dives
CREATE INDEX IF NOT EXISTS dives_user_start ON dives (user_id, start_time DESC);
