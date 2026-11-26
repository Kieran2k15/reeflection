#!/usr/bin/env bash

#
# Store the API's Sentry DSN (error reporting) in AWS Parameter Store.
#
#   /rktube/sentry/api_dsn   prompted for
#
# The DSN can only send events to Sentry, but it's kept out of the repo so nobody can flood the project with junk.
#
# Run scripts/deploy.sh following changes.
#

set -euo pipefail

export AWS_DEFAULT_REGION=${AWS_DEFAULT_REGION:-us-west-2}

step() { printf '\n==> %s\n' "$*"; }

NAME=rktube

# STEP 0 - Check login status
step "Checking AWS login status"

if ! aws sts get-caller-identity >/dev/null 2>&1; then
  echo "Not logged in to AWS. Run: aws sso login" >&2
  exit 1
fi

# STEP 1 - Get the DSN (Sentry: reeflection-server > Settings > Client Keys, or: sentry dsn list reeflectionai/reeflection-server)
step "Sentry DSN"

read -r -s -p "Paste the reeflection-server DSN: " SECRET
echo

if [[ -z "$SECRET" ]]; then
  echo "No DSN entered." >&2
  exit 1
else
  if [[ "$SECRET" != https://*@*.ingest.*sentry.io/* ]]; then
    echo "That doesn't look like a Sentry DSN (https://<key>@<org>.ingest.sentry.io/<project>)" >&2
    exit 1
  fi

  aws ssm put-parameter --name "/$NAME/sentry/api_dsn" --type SecureString --overwrite \
    --value "$SECRET" >/dev/null
  echo "Stored /$NAME/sentry/api_dsn"
fi

unset SECRET

# STEP 2 - Verify
step "Parameters under /$NAME"

aws ssm get-parameters-by-path --path "/$NAME" --recursive \
  --query 'Parameters[].Name' --output text | tr '\t' '\n'

echo
echo "Done. Run scripts/deploy.sh."
