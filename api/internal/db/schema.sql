-- rktube database schema.

-- One row per person. id is the rktube user ID
CREATE TABLE IF NOT EXISTS users (
    id          uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    email       text        NOT NULL DEFAULT '',
    name        text        NOT NULL DEFAULT '',
    created_at  timestamptz NOT NULL DEFAULT now()
);

-- The read-only demo account
INSERT INTO users (id, name) VALUES ('00000000-0000-0000-5afe-00000000dec0', 'Barry Cuda')
ON CONFLICT (id) DO UPDATE SET name = EXCLUDED.name;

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
    id                  uuid             PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id             uuid             NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    file_key            text             NOT NULL,                                              -- S3 key of the original file
    file_dive_index     int              NOT NULL,                                              -- which dive in that file, from 0
    filename            text             NOT NULL DEFAULT '',
    format              text             NOT NULL,                                              -- "fit" or "uddf"
    start_time_utc      timestamptz,                                                            -- UTC start, optinal, some logs don't have it
    utc_offset_seconds  int,                                                                    -- local time minus UTC, NULL if not known
    start_time_local    timestamp        NOT NULL,                                              -- the dive computer's local clock time
    duration_seconds    int              NOT NULL,
    max_depth_m         double precision NOT NULL,
    min_temp_c          double precision,                                                       -- NULL if the file has no temperatures
    start_latitude      double precision,                                                       -- GPS fix where the dive started, NULL if not known
    start_longitude     double precision,
    deleted_at          timestamptz,
    created_at          timestamptz      NOT NULL DEFAULT now(),
    
    UNIQUE (user_id, file_key, file_dive_index)
);

-- latitude/longitude were renamed to start_latitude/start_longitude
-- TODO can remove this later
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM information_schema.columns
               WHERE table_name = 'dives' AND column_name = 'latitude') THEN
        ALTER TABLE dives RENAME COLUMN latitude TO start_latitude;
        ALTER TABLE dives RENAME COLUMN longitude TO start_longitude;
    END IF;
END $$;

ALTER TABLE dives ADD COLUMN IF NOT EXISTS end_latitude double precision;
ALTER TABLE dives ADD COLUMN IF NOT EXISTS end_longitude double precision;

CREATE TABLE IF NOT EXISTS samples (
    dive_id         uuid                NOT NULL REFERENCES dives (id) ON DELETE CASCADE,
    seconds         int                 NOT NULL,
    depth_m         double precision    NOT NULL,
    temp_c          double precision,
    ppo2_bar        double precision,
    ndl_seconds     int,

    PRIMARY KEY (dive_id, seconds)
);

CREATE TABLE IF NOT EXISTS sample_tank_pressures (
    dive_id      uuid               NOT NULL,
    seconds      int                NOT NULL,
    ref          text               NOT NULL,
    pressure_bar double precision   NOT NULL,

    PRIMARY KEY (dive_id, seconds, ref),
    FOREIGN KEY (dive_id, seconds) REFERENCES samples (dive_id, seconds) ON DELETE CASCADE
);

-- Windows of interest in the dive profile (ex. safety stop)
CREATE TABLE IF NOT EXISTS dive_highlights (
    dive_id         uuid                NOT NULL REFERENCES dives (id) ON DELETE CASCADE,
    kind            text                NOT NULL CHECK (kind IN ('safety_stop', 'ascent', 'descent')),
    level           text                NOT NULL CHECK (level IN ('ok', 'minor', 'warn', 'critical')),
    start_s         int                 NOT NULL,
    end_s           int                 NOT NULL,
    start_depth_m   double precision    NOT NULL,
    end_depth_m     double precision    NOT NULL,
    max_rate_m_min  double precision,                                       -- ascent / descent only
    PRIMARY KEY (dive_id, kind, start_s)
);

-- Adds 'minor' to the level check on databases created before it existed. TODO can remove this later
ALTER TABLE dive_highlights DROP CONSTRAINT IF EXISTS dive_highlights_level_check;
ALTER TABLE dive_highlights ADD CONSTRAINT dive_highlights_level_check CHECK (level IN ('ok', 'minor', 'warn', 'critical'));

-- Versioning for the analysis processing, to keep track of what needs to be re-run
ALTER TABLE dives ADD COLUMN IF NOT EXISTS analysis_version int;

CREATE TABLE IF NOT EXISTS dive_reflections (
    dive_id     uuid        PRIMARY KEY REFERENCES dives (id) ON DELETE CASCADE,
    text        text        NOT NULL,
    model       text        NOT NULL,
    created_at  timestamptz NOT NULL DEFAULT now()
);

-- Fast list of dives
CREATE INDEX IF NOT EXISTS dives_user_start ON dives (user_id, start_time_local DESC);
