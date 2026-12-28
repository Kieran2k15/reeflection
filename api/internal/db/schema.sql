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

CREATE TABLE IF NOT EXISTS pictures (
    id          uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id     uuid        REFERENCES users (id) ON DELETE CASCADE,
    created_at  timestamptz NOT NULL DEFAULT now()
);

-- The built-in drawings
INSERT INTO pictures (id) VALUES
    ('039e5b01-1480-8294-d62a-3f7bfc411aff'),
    ('10639508-8e7c-680a-178b-1b1a174f7719'),
    ('13bf7d24-faec-10eb-2fc9-52ac23869735'),
    ('16111976-bb11-694f-d8b8-41cc6455b7f3'),
    ('199d920c-2f80-90ce-2c1f-874293b86159'),
    ('19bc3c90-be31-9e37-edc7-ed6173450566'),
    ('1a87f34f-97bd-3fd7-1ff0-8f24be454401'),
    ('1aab0841-00b4-b6ab-00e9-52b3c624e39c'),
    ('1d73611c-8a9e-3321-9c0f-127255008a99'),
    ('2ad0e255-e87c-6708-e94c-bc5f6e36f5df'),
    ('2ffcd02a-1b6c-c67e-70db-8a0c67e8a896'),
    ('33caae43-9f3a-c29b-9b97-48c39028e57c'),
    ('34200b3f-9dd5-7124-ca6c-625fac4020dd'),
    ('40212df6-7e88-779e-02ec-14df691558fc'),
    ('44eb8e9b-ae99-87f1-9f31-c616050e0460'),
    ('48377550-08d6-ebca-175c-7dcd04f99eba'),
    ('4a381d48-cde2-9179-906c-219faa9473a4'),
    ('4ca2b6d5-5a58-dbd2-4231-a98d58139c4f'),
    ('4eee46e9-36a6-5e49-4fb4-4c69ea8b27f8'),
    ('54728db0-3f81-1f54-ec32-531b49fb9696'),
    ('54970267-6564-08b0-9799-7a24e9a82f7f'),
    ('5a39065d-3c53-235b-3e3e-207486b638ae'),
    ('66ce16de-1708-38b1-adb7-a65d9bce04fa'),
    ('6e94025f-9e34-7957-61a5-376d372066e3'),
    ('76236c57-6b46-62d5-3089-15998c519323'),
    ('795c64dd-2f13-d0f1-37ff-0d0106af088d'),
    ('7d476cb2-6fdd-a1d3-d009-94079d4cd5c9'),
    ('814b476c-32e6-7ca2-15b1-0aa0c884ec9a'),
    ('871f90f8-8111-8272-d3a0-ed837c2811da'),
    ('89420a82-570f-3088-f135-ed8bd1ec939e'),
    ('9359f180-603f-a139-259a-a9fe7d6b2089'),
    ('96876f17-01e4-47c5-ccef-f619e32b6590'),
    ('98b1e1b0-e201-d072-726e-ff2012e672bf'),
    ('ab2ed760-4cd8-56a7-59f7-f3dcab62ee5a'),
    ('b16b694f-d8c4-00de-57f7-8fc87b3f1b2e'),
    ('b74fcbe0-cad3-9308-382a-28265a29ca91'),
    ('d0251f01-cc72-e4cd-df6b-a70fa1feaecc'),
    ('d9d2202f-3ce6-c922-08bb-20b8f430b458'),
    ('da26e91d-7be0-f7bb-b7c1-f06f8f5acd24'),
    ('ddcca629-5713-83da-cbdc-2fe3c17ab05b'),
    ('e42398c9-ada4-0260-dc90-a9fb1da3590a'),
    ('e6987855-e77a-8f98-0e3c-9c430d7c019e'),
    ('e718d1ff-8cff-30cf-5c64-87d2f00eabd0'),
    ('efe47f3e-c0a3-450e-a118-8ed276ae35fa'),
    ('efedfcdf-48d5-2fb8-86f2-30f0660456b4'),
    ('f0c8081b-9d6a-a680-ea27-69a67a8043c2'),
    ('f302605e-24ef-eb02-954a-a6f59ed3865d'),
    ('f3fad2b9-1603-5e72-6efb-bb3b1502b2c1'),
    ('f894cd5a-f6f0-4245-7fff-db81d3c5b5fc'),
    ('fbc1c9e8-727c-d5a6-5f10-dd97f493e68d')
ON CONFLICT (id) DO NOTHING;

-- A group of dives
CREATE TABLE IF NOT EXISTS trips (
    id          uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id     uuid        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    name        text        NOT NULL,
    cover_id    uuid        REFERENCES pictures (id) ON DELETE SET NULL,
    created_at  timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS trips_user ON trips (user_id);

CREATE TABLE IF NOT EXISTS dives (
    id                        uuid             PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id                   uuid             NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    file_key                  text,                                                             -- S3 key of the original file (or logbook photo), NULL if entered by hand
    file_dive_index           int,                                                              -- which dive in that file, from 0. NULL if entered by hand
    filename                  text             NOT NULL DEFAULT '',
    format                    text             NOT NULL,                                        -- "fit", "uddf", "manual" or "logbook"
    start_time_utc            timestamptz,                                                      -- UTC start, optinal, some logs don't have it
    utc_offset_seconds        int,                                                              -- local time minus UTC, NULL if not known
    dive_date                 date             NOT NULL,                                        -- local, as the dive computer or diver logged it
    dive_time                 time,                                                             -- local clock time, NULL if not logged
    duration_seconds          int              NOT NULL,
    max_depth_m               double precision NOT NULL,
    min_temp_c                double precision,                                                 -- NULL if the file has no temperatures
    start_latitude            double precision,                                                 -- GPS fix where the dive started, NULL if not known
    start_longitude           double precision,
    end_latitude              double precision,                                                 -- GPS fix where the dive ended, NULL if not known
    end_longitude             double precision,
    manual_latitude           double precision,                                                 -- where the diver says it was, NULL if they haven't said
    manual_longitude          double precision,
    site_name                 text,                                                             -- from the file or the user, ex. "Palancar Reef"
    location                  text,                                                             -- typed by the user, ex. "Quintana Roo, Mexico". Wins over location_manual and location_file
    location_manual           text,                                                             -- the area around the diver's position, NULL if none
    location_file             text,                                                             -- from the file: its own text, or the area around its GPS
    water_type                text,                                                             -- the dive computer's setting: fresh, salt, en13319 or custom
    water_density             double precision,                                                 -- kg/m³, the number behind the water setting
    surface_interval_seconds  int,                                                              -- since the previous dive, from the dive computer
    dive_notes                text,                                                             -- the diver's own notes

    -- Dive details (details.go), all optional, metric
    computer                  text,                                                             -- ex. "Suunto Zoop Novo"
    boat                      text,                                                             -- ex. "Spectre"
    dive_center               text,
    entry                     text             CHECK (entry IN ('boat', 'shore', 'other')),
    weather                   text             CHECK (weather IN ('sunny', 'partly_cloudy', 'cloudy', 'rainy', 'windy', 'foggy')),
    body_of_water             text             CHECK (body_of_water IN ('ocean', 'lake', 'quarry', 'river', 'other')),
    air_temp_c                double precision,
    surface_temp_c            double precision,                                                 -- water at the surface
    visibility                text             CHECK (visibility IN ('high', 'average', 'low')),
    visibility_m              double precision,                                                 -- an estimate
    waves                     text             CHECK (waves IN ('none', 'small', 'medium', 'large')),
    current                   text             CHECK (current IN ('none', 'light', 'medium', 'strong')),
    surge                     text             CHECK (surge IN ('none', 'light', 'medium', 'strong')),
    suit                      text             CHECK (suit IN ('3mm', '5mm', '7mm', 'shorty', 'semi_dry', 'dry_suit', 'rash_guard', 'none')),
    hood                      boolean,
    gloves                    boolean,
    boots                     boolean,
    vest                      boolean,                                                          -- under the suit, ex. sharkskin
    weight_kg                 double precision,                                                 -- lead carried
    weighting                 text             CHECK (weighting IN ('too_light', 'good', 'too_heavy')),
    cylinder_material         text             CHECK (cylinder_material IN ('steel', 'aluminium', 'other')),
    cylinder_size             double precision,                                                 -- in cylinder_size_unit
    cylinder_size_unit        text             CHECK (cylinder_size_unit IN ('l', 'cuft')),
    gas                       text             CHECK (gas IN ('air', 'nitrox', 'trimix', 'rebreather')),
    oxygen_percent            double precision,                                                 -- nitrogen is the rest
    helium_percent            double precision,
    start_pressure_bar        double precision,
    end_pressure_bar          double precision,
    dive_types                text[]           NOT NULL DEFAULT '{}'                            -- ex. {wreck,night}
        CHECK (dive_types <@ ARRAY['reef', 'wall', 'wreck', 'cave', 'cavern', 'mine', 'ice', 'kelp', 'muck', 'blue_water', 'altitude', 'pool', 'drift', 'night', 'deep', 'deco', 'technical', 'sidemount', 'training', 'photo', 'scientific', 'search_recovery', 'spearfishing']::text[]),

    analysis_version          int,                                                              -- versioning for the analysis processing, to keep track of what needs to be re-run
    exclude_from_stats        boolean          NOT NULL DEFAULT false,                          -- set by the user to leave the dive out of the summary stats
    trip_id                   uuid             REFERENCES trips (id) ON DELETE SET NULL,        -- the trip it's in, NULL if none
    trip_assigned             boolean          NOT NULL DEFAULT false,                          -- the user has put it in a trip (or out of one)
    deleted_at                timestamptz,
    created_at                timestamptz      NOT NULL DEFAULT now(),
    
    UNIQUE (user_id, file_key, file_dive_index)
);

CREATE INDEX IF NOT EXISTS dives_trip ON dives (trip_id);

-- Fast list of dives
CREATE INDEX IF NOT EXISTS dives_user_date ON dives (user_id, dive_date DESC, dive_time DESC NULLS LAST);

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

ALTER TABLE pictures ADD COLUMN IF NOT EXISTS dive_id uuid REFERENCES dives (id) ON DELETE SET NULL;
ALTER TABLE pictures ADD COLUMN IF NOT EXISTS trip_id uuid REFERENCES trips (id) ON DELETE SET NULL;
ALTER TABLE pictures ADD COLUMN IF NOT EXISTS taken_at timestamp;
ALTER TABLE pictures ADD COLUMN IF NOT EXISTS width integer;  -- of the saved full-size copy (at most 2048), so pages can make room before it loads
ALTER TABLE pictures ADD COLUMN IF NOT EXISTS height integer;

ALTER TABLE pictures DROP CONSTRAINT IF EXISTS pictures_dive_or_trip;
ALTER TABLE pictures ADD CONSTRAINT pictures_dive_or_trip CHECK (dive_id IS NULL OR trip_id IS NULL);

CREATE INDEX IF NOT EXISTS pictures_user_taken ON pictures (user_id, taken_at DESC NULLS LAST, created_at DESC, id);
CREATE INDEX IF NOT EXISTS pictures_dive ON pictures (dive_id);
CREATE INDEX IF NOT EXISTS pictures_trip ON pictures (trip_id);

ALTER TABLE pictures ADD COLUMN IF NOT EXISTS original_sha256 text;
CREATE UNIQUE INDEX IF NOT EXISTS pictures_user_original ON pictures (user_id, original_sha256) WHERE original_sha256 IS NOT NULL;
