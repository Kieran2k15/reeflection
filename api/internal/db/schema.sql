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
    id                        uuid             PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id                   uuid             NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    file_key                  text             NOT NULL,                                        -- S3 key of the original file
    file_dive_index           int              NOT NULL,                                        -- which dive in that file, from 0
    filename                  text             NOT NULL DEFAULT '',
    format                    text             NOT NULL,                                        -- "fit" or "uddf"
    start_time_utc            timestamptz,                                                      -- UTC start, optinal, some logs don't have it
    utc_offset_seconds        int,                                                              -- local time minus UTC, NULL if not known
    start_time_local          timestamp        NOT NULL,                                        -- the dive computer's local clock time
    duration_seconds          int              NOT NULL,
    max_depth_m               double precision NOT NULL,
    min_temp_c                double precision,                                                 -- NULL if the file has no temperatures
    start_latitude            double precision,                                                 -- GPS fix where the dive started, NULL if not known
    start_longitude           double precision,
    end_latitude              double precision,                                                 -- GPS fix where the dive ended, NULL if not known
    end_longitude             double precision,
    site_name                 text,                                                             -- from the file or the user, ex. "Palancar Reef"
    location                  text,                                                             -- from the file, the GPS lookup or the user, ex. "Quintana Roo, Mexico"
    water_type                text,                                                             -- the dive computer's setting: fresh, salt, en13319 or custom
    water_density             double precision,                                                 -- kg/m³, the number behind the water setting
    surface_interval_seconds  int,                                                              -- since the previous dive, from the dive computer
    dive_notes                text,                                                             -- the diver's own notes
    analysis_version          int,                                                              -- versioning for the analysis processing, to keep track of what needs to be re-run
    exclude_from_stats        boolean          NOT NULL DEFAULT false,                          -- set by the user to leave the dive out of the summary stats
    deleted_at                timestamptz,
    created_at                timestamptz      NOT NULL DEFAULT now(),
    
    UNIQUE (user_id, file_key, file_dive_index)
);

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
    kind            text                NOT NULL CHECK (kind IN ('safety_stop', 'ascent', 'descent', 'deco')),
    level           text                NOT NULL CHECK (level IN ('ok', 'minor', 'warn', 'critical')),
    start_s         int                 NOT NULL,
    end_s           int                 NOT NULL,
    start_depth_m   double precision    NOT NULL,
    end_depth_m     double precision    NOT NULL,
    max_rate_m_min  double precision,                                       -- ascent / descent only
    PRIMARY KEY (dive_id, kind, start_s)
);

-- Moments the dive computer logged itself (ex. its safety stop countdown starting).
-- The kinds must match events.go. Adding one needs a temporary DROP and ADD of the constraint for existing databases
CREATE TABLE IF NOT EXISTS dive_events (
    dive_id     uuid        NOT NULL REFERENCES dives (id) ON DELETE CASCADE,
    seconds     int         NOT NULL,
    kind        text        NOT NULL CONSTRAINT dive_events_kind_check CHECK (kind IN (
        'safety_stop_started', 'safety_stop_paused', 'safety_stop_resumed', 'safety_stop_complete',
        'approaching_ndl', 'ndl_reached', 'approaching_first_deco_stop', 'deco_ceiling_broken', 'deco_stop_cleared', 'deco_complete',
        'ascent_critical',
        'po2_warning', 'po2_critical_high', 'po2_critical_low', 'cns_warning', 'cns_critical', 'otu_warning', 'otu_critical',
        'gas_switch_prompted', 'time_alarm', 'depth_alarm',
        'setpoint_auto_low', 'setpoint_auto_high', 'setpoint_manual_low', 'setpoint_manual_high', 'setpoint_auto_switch_ignored',
        'switched_to_open_circuit', 'switched_to_closed_circuit', 'diluent_po2_low'
    )),
    PRIMARY KEY (dive_id, seconds, kind)
);

CREATE TABLE IF NOT EXISTS dive_reflections (
    dive_id     uuid        PRIMARY KEY REFERENCES dives (id) ON DELETE CASCADE,
    text        text        NOT NULL,
    model       text        NOT NULL,
    created_at  timestamptz NOT NULL DEFAULT now()
);

-- A group of dives
CREATE TABLE IF NOT EXISTS trips (
    id          uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id     uuid        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    name        text        NOT NULL,
    cover       text,
    created_at  timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS trips_user ON trips (user_id);

-- A dive's trip ID and assigned flag
ALTER TABLE dives ADD COLUMN IF NOT EXISTS trip_id uuid REFERENCES trips (id) ON DELETE SET NULL;
ALTER TABLE dives ADD COLUMN IF NOT EXISTS trip_assigned boolean NOT NULL DEFAULT false;

CREATE INDEX IF NOT EXISTS dives_trip ON dives (trip_id);

-- Fast list of dives
CREATE INDEX IF NOT EXISTS dives_user_start ON dives (user_id, start_time_local DESC);
