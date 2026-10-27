#!/usr/bin/env bash

#
# Run the rktube API locally with Google sign-in, on http://localhost:8080
# Uses the local Postgres database (see README)
#
# Usage:
#   scripts/run_local.sh                                      sign-in only
#   DIVE_BUCKET=rktube-dive-<account> scripts/run_local.sh    enables dive APIs, uploads go to S3 bucket
#   scripts/run_local.sh -h                                   show this help
#

set -euo pipefail

# Prints the Usage section from the top of this file
usage() { sed -n '/^# Usage:/,/^#$/p' "$0" | sed 's/^# \{0,1\}//'; }

# No arguments runs the server, -h shows help, anything else is a mistake
case "${1:-}" in
  "") ;;
  -h|--help) usage; exit 0 ;;
  *) echo "Unknown argument: $1" >&2; usage >&2; exit 1 ;;
esac

export AWS_DEFAULT_REGION=${AWS_DEFAULT_REGION:-us-west-2}

# Runs from repo root
cd "$(dirname "$0")/.."

step() { printf '\n==> %s\n' "$*"; }

NAME=rktube

# STEP 0 - Check login status, needed to read the Google client secret
step "Checking AWS login status"

if ! aws sts get-caller-identity >/dev/null 2>&1; then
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

# See usage
DIVE_BUCKET=${DIVE_BUCKET:-}

# Local frontends for sign in return, comma separated
FRONTEND_URLS=${FRONTEND_URLS:-http://localhost:5173}

# Region for the AWS SDK
AWS_REGION=${AWS_REGION:-$AWS_DEFAULT_REGION}

export GOOGLE_CLIENT_ID GOOGLE_CLIENT_SECRET SESSION_KEY DATABASE_URL DIVE_BUCKET AWS_REGION FRONTEND_URLS

# STEP 3 - Run the server (Ctrl-C to stop)
step "Starting server on http://localhost:8080, frontends: $FRONTEND_URLS"

cd api
exec go run ./cmd/server
