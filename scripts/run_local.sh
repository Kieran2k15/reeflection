#!/usr/bin/env bash

#
# Run the rktube API locally with Google sign-in, on http://localhost:8080,
# and the dive frontend (Vite dev server) on http://localhost:5173
# Uses the local Postgres database (see README)
#
# Usage:
#   scripts/run_local.sh            run the API and the frontend (opens it in your browser),
#                                   dive uploads go to the dev bucket rktube-dive-dev-<account>
#   scripts/run_local.sh --api      run the API only
#   scripts/run_local.sh --no-open  don't open a browser tab automatically
#   scripts/run_local.sh --fresh    start with no dives: drops the local dive tables and empties the dev bucket
#   scripts/run_local.sh -h         show this help
#
# Running locally always uses the dev bucket, not the production one
#

set -euo pipefail

# Prints the Usage section from the top of this file
usage() { sed -n '/^# Usage:/,/^#$/p' "$0" | sed 's/^# \{0,1\}//'; }

# 1 = don't start the frontend (--api)
API_ONLY=0

# 1 = start with no dives (--fresh)
FRESH=0

# 0 = don't open the frontend in a browser tab (--no-open)
OPEN_BROWSER=1

for arg in "$@"; do
  case "$arg" in
    --api) API_ONLY=1 ;;
    --no-open) OPEN_BROWSER=0 ;;
    --fresh) FRESH=1 ;;
    -h|--help) usage; exit 0 ;;
    *) echo "Unknown argument: $arg" >&2; usage >&2; exit 1 ;;
  esac
done

export AWS_DEFAULT_REGION=${AWS_DEFAULT_REGION:-us-west-2}

# Runs from repo root
cd "$(dirname "$0")/.."

step() { printf '\n==> %s\n' "$*"; }

NAME=rktube

# STEP 0 - Check login status, needed to read the Google client secret
step "Checking AWS login status"

# ACCOUNT is the AWS account number, used in bucket names
if ! ACCOUNT=$(aws sts get-caller-identity --query Account --output text 2>/dev/null); then
  echo "Not logged in to AWS. Run: aws sso login" >&2
  exit 1
fi

# STEP 1 - Local Postgres
step "Checking local Postgres"

# pg_isready succeeds if Postgres is accepting connections
if ! pg_isready -q; then
  echo "Postgres isn't running. Run: brew services start postgresql@17" >&2
  exit 1
fi

# Create the local database if it doesn't exist
if ! psql -lqt | cut -d '|' -f 1 | grep -qw "$NAME"; then
  
  step "Creating local database $NAME"
  
  createdb "$NAME"
fi

# STEP 2 - Settings for the server
step "Loading settings"

# Same client ID as the real server, comes from rktube.service
GOOGLE_CLIENT_ID=$(grep '^Environment=GOOGLE_CLIENT_ID=' deploy/rktube.service | cut -d '=' -f 3)

# Fetch Google client secret from Parameter Store
GOOGLE_CLIENT_SECRET=$(aws ssm get-parameter --name "/$NAME/google/client_secret" --with-decryption \
  --query Parameter.Value --output text)

if [[ -z "$GOOGLE_CLIENT_ID" || -z "$GOOGLE_CLIENT_SECRET" ]]; then
  echo "Missing Google client ID or secret." >&2
  exit 1
fi

# Google Maps key for the dive site map, which comes from from Parameter Store
GOOGLE_MAPS_JAVASCRIPT_API_KEY=$(aws ssm get-parameter --name "/$NAME/google/google_maps_javascript_api_key" --with-decryption \
  --query Parameter.Value --output text 2>/dev/null || true)

# Claude key for reflections and logbook scans, from Parameter Store. Optional: without it they're turned off.
# The calls are real ones, billed like the live site's
ANTHROPIC_API_KEY=$(aws ssm get-parameter --name "/$NAME/anthropic/api_key" --with-decryption \
  --query Parameter.Value --output text 2>/dev/null || true)

# Local session key, made on the first run
SESSION_KEY_FILE=.session_key

if [[ ! -s "$SESSION_KEY_FILE" ]]; then

  step "Creating local session key in $SESSION_KEY_FILE"

  # this makes the file readable by current user
  (umask 077 && openssl rand -base64 32 > "$SESSION_KEY_FILE")
fi

SESSION_KEY=$(cat "$SESSION_KEY_FILE")

# Local database
DATABASE_URL="postgres:///$NAME"

# Use the dev bucket made by setup.sh
DIVE_BUCKET="$NAME-dive-dev-$ACCOUNT"

if ! aws s3api head-bucket --bucket "$DIVE_BUCKET" 2>/dev/null; then
  echo "Bucket $DIVE_BUCKET doesn't exist. Run: scripts/setup.sh" >&2
  exit 1
fi

# --fresh: clear the dive data, from both S3 dev bucket and the local db
if [[ $FRESH == 1 ]]; then

  step "Dropping local dive tables and emptying $DIVE_BUCKET"

  # Safety check - ensure we're on the local db
  WHERE_AM_I=$(psql -tA "$NAME" -c "SELECT coalesce(host(inet_server_addr()), 'local socket') || ' ' || current_database()")

  if [[ "$WHERE_AM_I" != "local socket $NAME" ]]; then
    echo "Refusing --fresh: psql is connected to '$WHERE_AM_I', not the local $NAME database." >&2
    echo "Check PGHOST / PGPORT in your shell." >&2
    exit 1
  fi

  # Safety check - using the dev bucket. DIVE_BUCKET is set above but this prevents a mistake in the future
  if [[ "$DIVE_BUCKET" != *-dive-dev-"$ACCOUNT" ]]; then
    echo "Refusing --fresh: $DIVE_BUCKET isn't the dev bucket." >&2
    exit 1
  fi

  # Wipe DB, but keep user info
  psql -q "$NAME" -c "SET client_min_messages TO warning" -c "DROP TABLE IF EXISTS sample_tank_pressures, samples, dives"

  # Deletes every file in the dev bucket
  aws s3 rm "s3://$DIVE_BUCKET" --recursive --quiet
fi

# Local frontends for sign in return, comma separated
FRONTEND_URLS=${FRONTEND_URLS:-http://localhost:5173}

# Configure admin user IDs
# None by default.
# To add an admin user, use this:
# ADMIN_USER_IDS=<your local user ID, from /auth/me> ./scripts/run_local.sh
ADMIN_USER_IDS=${ADMIN_USER_IDS:-}

# Region for the AWS SDK
AWS_REGION=${AWS_REGION:-$AWS_DEFAULT_REGION}

export GOOGLE_CLIENT_ID GOOGLE_CLIENT_SECRET GOOGLE_MAPS_JAVASCRIPT_API_KEY ANTHROPIC_API_KEY SESSION_KEY DATABASE_URL DIVE_BUCKET AWS_REGION FRONTEND_URLS ADMIN_USER_IDS

# STEP 3 - Frontend dev server, in the background (skipped with --api)
if [[ $API_ONLY == 0 ]]; then

  step "Starting frontend on http://localhost:5173"

  # First run only
  [[ -d web/dive/node_modules ]] || (cd web/dive && npm install)

  # Runs vite directly 
  # --open: vite opens the site in your default browser
  VITE_ARGS=()
  [[ $OPEN_BROWSER == 1 ]] && VITE_ARGS+=(--open)

  (cd web/dive && exec ./node_modules/.bin/vite ${VITE_ARGS[@]+"${VITE_ARGS[@]}"}) &
  FRONTEND_PID=$!

  # Stop the frontend whenever this script ends: 
  trap 'kill "$FRONTEND_PID" 2>/dev/null' EXIT
fi

# STEP 4 - Run the API in the foreground
step "Starting API on http://localhost:8080, frontends: $FRONTEND_URLS, dive bucket: $DIVE_BUCKET"

cd api

# Catches mistakes the compiler lets through (ex. a wrong Printf verb) before starting. Exits here if it finds any
go vet ./...

go run ./cmd/server
