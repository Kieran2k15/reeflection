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
    created_at          timestamptz      NOT NULL DEFAULT now(),
    
    UNIQUE (user_id, file_key, file_dive_index)
);

-- Removes legacy column for sample data
ALTER TABLE dives DROP COLUMN IF EXISTS samples;

-- Adds delete_at column to the table
-- This is necessary because there is potentially a one-to-many relationship from files in S3 to dives in the db
-- Once this is set, re-processing the dive at a later point (like uploading it again) doesn't re-add a previously
-- deleted dive
ALTER TABLE dives ADD COLUMN IF NOT EXISTS deleted_at timestamptz;

-- One time migration for log start times
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name = 'dives' AND column_name = 'start_time') THEN
        ALTER TABLE dives ADD COLUMN start_time_utc timestamptz, ADD COLUMN utc_offset_seconds int, ADD COLUMN start_time_local timestamp;
        UPDATE dives SET start_time_local = start_time AT TIME ZONE 'UTC',
                         start_time_utc   = CASE WHEN format = 'fit' THEN start_time END;
        ALTER TABLE dives ALTER COLUMN start_time_local SET NOT NULL;
        ALTER TABLE dives DROP COLUMN start_time;
    END IF;
END $$;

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

-- Fast list of dives
CREATE INDEX IF NOT EXISTS dives_user_start ON dives (user_id, start_time_local DESC);
