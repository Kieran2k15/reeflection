#!/usr/bin/env bash

#
# Run the rktube API locally with Google sign-in, on http://localhost:8080
# Uses the local Postgres database (see README)
#

set -euo pipefail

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

# New random session key each run, so restarting signs you out locally
SESSION_KEY=$(openssl rand -base64 32)

# Local database
DATABASE_URL="postgres:///$NAME"

export GOOGLE_CLIENT_ID GOOGLE_CLIENT_SECRET SESSION_KEY DATABASE_URL

# STEP 3 - Run the server (Ctrl-C to stop)
step "Starting server, sign in at http://localhost:8080/auth/google/login"

cd api
exec go run ./cmd/server
