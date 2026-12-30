# REEFlection.ai

[![CI](https://github.com/Kieran2k15/reeflection/actions/workflows/ci.yml/badge.svg)](https://github.com/Kieran2k15/reeflection/actions/workflows/ci.yml)

An online dive log for recreational scuba divers. Currently supports Garmin (FIT) and Shearwater (UDDF) logs. Upload files to see each dive's profile, safety stop, ascent rates and deco, stats across all your dives, and an AI reflection on each dive.

Live at **https://reeflection.ai** (API at https://api.reeflection.ai). The sign-in page has a read-only demo account.

Go API on AWS (EC2, RDS Postgres, S3), React + TypeScript frontend on CloudFront.

The code is published to be read, not reused: it isn't open source (see [LICENSE](LICENSE)).

## Layout

```
api/
  cmd/server/          main.go: reads config, connects to the database, starts the HTTPS server
                       sentry.go: error reporting
  internal/
    auth/              sign-in and sessions
      auth.go            Auth management, top level package
      user.go            User struct
      google.go          Google OAuth login
      demo.go            read-only demo sign-in
      access.go          whose data a request reads
    cors/              lets the frontends call the API
    db/                Postgres connection, schema.sql
    users/             users and their login methods (users, identities tables)
    places/            nearest town for GPS coordinates (GeoNames list built into the binary)
    dive/              dive features, including log upload endpoint
      handler.go         the routes, the stores the endpoints use, and shared limits
      upload.go          POST /dive/dives/upload: dive computer files
      dives.go           list, get, change and delete dives
      new_dive.go        dives entered by hand or read from a logbook page
      config.go          GET /dive/config (Google Maps key for the frontend)
      detect.go          works out a file's format (FIT or UDDF)
      parse.go           parses raw dive files (parse_fit.go: Garmin, parse_uddf.go: Shearwater)
      analysis.go        safety stop, ascent and descent rates, deco highlights
      events.go          moments the dive computer logged (alerts, deco start and end)
      summary.go         totals and records across all dives, for the stats page
      trips.go           trips (groups of dives) endpoints
      names.go           site and location name checks
      postgres*.go       saves and loads dives, samples, highlights, events, summary, trips
      s3store.go         original files in S3
      reprocess.go       re-parses stored files with the latest parser
      reflection.go      AI reflection endpoints
      reflection_prompt.md   instructions for LLM for reflections
      reflection_prompt.go   turns a dive into the text Claude reads
      claude.go          calls the Anthropic API (ClaudeClient)

deploy/
  rktube.service       systemd service that runs the API on the server

web/                   web frontend(s)
  dive/                dive frontend (React + TypeScript + Vite)
    src/App.tsx          sign-in check, top bar, and routes
    src/api.ts           API wrapper
    src/dives/           the Dives list and a dive's page: table, chart, notes, settings, reflection
    src/dive-details/    a dive's details (weather, gear, gas...) and the form pieces for them
    src/dive-site/       maps and the position picker
    src/add-dives/       Upload dives: files, typed in by hand, logbook page scans
    src/trips/           trips, their pages, covers and the trip picker
    src/photos/          photo grids, upload, the viewer, the Photos page
    src/summary/         the Summary and Stats pages
    src/sign-in/         the sign-in page and its sample dive
    src/shared/          used everywhere: dialogs, inline editing, formatting, the user menu
    src/test/            test setup and fixtures
    src/assets/          Assets
    public/              Resources
    src/styles.css       CSS Styles
    vite.config.ts       dev server on :5173

scripts/
  deploy.sh                        deploys the API, then the dive frontend
  deploy_api.sh                    build, upload, restart on the server, smoke test
  check_main.sh                    deploys only run on an up-to-date, clean main (DEPLOY_ANYWAY=1 skips it)
  smoke_test.sh                    checks production: API health, sign-in, CORS, frontend
  run_local.sh                     run the API and the dive frontend locally
  server_shell.sh                  open a shell on the server through SSM
  cert_update.sh                   store the Cloudflare origin certificate in Parameter Store
  google_auth_secrets_update.sh    store the Google client secret in Parameter Store
  anthropic_key_update.sh          store the Anthropic API key in Parameter Store
  setup.sh                         one-time AWS setup: buckets, IAM role, firewall, server, IP, database, server user
  setup_frontend.sh                one-time AWS setup for frontend
  deploy_frontend.sh               build and deploy frontend
  reprocess.sh                     re-read uploaded files with the current parser
  build_places.sh                  builds the GeoNames town list for api/internal/places
  sentry_dsn_update.sh             store the API's Sentry DSN in Parameter Store
  sentry_auth_token_update.sh      store the Sentry token used to upload source maps

.github/workflows/ci.yml           CI process config
```

## Endpoints

```
GET    /healthz                       health check

GET    /auth/google/login             sign in with Google
GET    /auth/google/callback          Google redirects back here after sign-in
GET    /auth/me                       current user (401 if not signed in)
POST   /auth/logout                   sign out
POST   /auth/demo                     read-only session for the demo account
GET    /dive/config                   settings for the frontend
GET    /dive/dives                    lists stored dives (?trip=<id> for one trip's dives)
GET    /dive/dives/latest             most recent dive
GET    /dive/dives/:id                one dive, with its samples
GET    /dive/dives/:id/reflection     saved AI reflection for a particular dive
GET    /dive/summary                  totals and records across all dives
GET    /dive/trips                    lists trips
GET    /dive/trips/:id                one trip
POST   /dive/trips                    create a trip
PATCH  /dive/trips/:id                modify a trip
DELETE /dive/trips/:id                delete a trip
POST   /dive/dives/upload             upload dive log files
PATCH  /dive/dives/:id                edit a dive (site name, notes, exclude from stats, trip)
DELETE /dive/dives/:id                delete a dive
POST   /dive/dives/delete             delete several dives
PATCH  /dive/dives                    edit several dives at once
POST   /dive/dives/reprocess          re-parse all stored files with the latest parser
POST   /dive/dives/:id/reflection     creates a Reflection for a particular dive
```

Admins (`ADMIN_USER_IDS`) can add `?user=<id>` to work on another user's dives.

## Dev machine setup (macOS)

1. Install tools

    ```bash
    brew install go awscli node
    brew install --cask session-manager-plugin
    ```

2. AWS CLI account configuration

    ```bash
    aws configure sso
    #   SSO session name:      rktube
    #   SSO start URL:         <AWS access portal URL>
    #   SSO region:            us-west-2
    #   Default client region: us-west-2
    #   Profile name:          rktube
    ```

3. zshrc updates

    ```bash
    echo 'export AWS_PROFILE=rktube' >> ~/.zshrc && source ~/.zshrc
    ```

4. AWS login

    ```bash
    aws sso login
    aws sts get-caller-identity
    ```

5. Clone repo

    ```bash
    git clone git@github.com:Kieran2k15/reeflection.git
    ```

6. Local Postgres Database

    ```bash
    brew install postgresql@17
    echo 'export PATH="$(brew --prefix postgresql@17)/bin:$PATH"' >> ~/.zshrc && source ~/.zshrc
    brew services start postgresql@17
    createdb rktube         # for running the server locally
    createdb rktube_test    # for tests
    ```

## Production overview

```
Domain + DNS   Cloudflare (reeflection.ai)
API            api.reeflection.ai -> Cloudflare proxy -> EC2 t4g.micro, us-west-2 (Go, systemd)
API TLS        Cloudflare edge certificate, Cloudflare origin certificate on the server
Database       RDS Postgres, private, only reachable from the server
Frontend       reeflection.ai -> CloudFront -> private S3 bucket (rktube-web-dive-*)
Frontend TLS   ACM certificate (us-east-1)
Storage        S3: rktube-artifacts-* (server binary)
                   rktube-dive-* (uploaded dive logs)
                   rktube-dive-dev-* (uploads from local runs)
Secrets        SSM Parameter Store, /rktube/*
Sign-in        Google OAuth, signed session cookie
Maps           Google Maps JavaScript API, key restricted to the site addresses
AI             Claude API for dive reflections
Errors         Sentry (API and frontend, with source maps)
CI             GitHub Actions
Server access  SSM (no SSH, only port 443 open)
```

## Production setup from scratch

The deploy scripts read every secret below from Parameter Store and stop if one is missing, so store them all before deploying.

1. `./scripts/setup.sh`
2. Cloudflare: `api` A record to the printed IP (proxied)
3. `./scripts/cert_update.sh cert.pem key.pem` (Cloudflare origin certificate)
4. `./scripts/google_auth_secrets_update.sh`
5. `./scripts/anthropic_key_update.sh`
6. The Google Maps key

    ```bash
    read -r -s -p "Google Maps key: " KEY; echo
    aws ssm put-parameter --name /rktube/google/google_maps_javascript_api_key --type SecureString --overwrite --value "$KEY"
    unset KEY
    ```

7. `./scripts/sentry_dsn_update.sh` (the API's Sentry DSN)
8. `./scripts/sentry_auth_token_update.sh` (uploads the frontend's source maps)
9. `./scripts/deploy_api.sh`
10. `./scripts/setup_frontend.sh`, add the 2 CNAMEs it prints in Cloudflare (DNS only)
11. `./scripts/deploy_frontend.sh`

## Usage

```bash
./scripts/setup.sh                          # one time: bucket, IAM role, firewall, server, IP, database
./scripts/cert_update.sh cert.pem key.pem   # one time (mostly): store/replace the TLS certificate
./scripts/anthropic_key_update.sh           # store/replace the Anthropic API key
./scripts/deploy.sh                         # deploy the API, then the dive frontend (each asks y/N)
./scripts/deploy_api.sh                     # API only: build, upload, restart, smoke test
./scripts/smoke_test.sh                     # Runs checks against production
./scripts/setup_frontend.sh                 # one time: configures hosting for https://reeflection.ai
./scripts/deploy_frontend.sh                # build web/dive and deploy it
```

Run locally with Google sign-in, dive APIs and the frontend (http://localhost:5173).
Uses the local Postgres database and the dev bucket, never the production one. AI reflections are off locally.

```bash
./scripts/run_local.sh              # API and frontend, opens the browser
./scripts/run_local.sh --api        # API only
./scripts/run_local.sh --fresh      # start with no dives (empties the local dive tables and the dev bucket)
ADMIN_USER_IDS=<your local user ID> ./scripts/run_local.sh   # act as an admin (?user=)
```

Run locally without sign-in (only /healthz):

```bash
cd api && go run ./cmd/server
```

Run tests (database tests are skipped if TEST_DATABASE_URL isn't set). CI runs the same checks on every push and PR:

```bash
cd api && TEST_DATABASE_URL=postgres:///rktube_test go test ./...
```

Open a shell on the server through SSM

```bash
./scripts/server_shell.sh
```

## Data credits

Geo tagging for GPS coordinates come from [GeoNames](https://www.geonames.org), licensed under [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/).