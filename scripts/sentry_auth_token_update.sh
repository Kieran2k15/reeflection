#!/usr/bin/env bash

#
# Store the Sentry auth token in AWS Parameter Store. deploy_frontend.sh uses it to upload source maps.
#
#   /rktube/sentry/auth_token   prompted for
#
# Create it in Sentry: Settings > Organization Tokens.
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

# STEP 1 - Get the token
step "Sentry auth token"

read -r -s -p "Paste the Sentry auth token: " SECRET
echo

if [[ -z "$SECRET" ]]; then
  echo "No token entered." >&2
  exit 1
else
  if [[ "$SECRET" != sntrys_* ]]; then
    echo "That doesn't look like a Sentry organization token (they start with sntrys_)" >&2
    exit 1
  fi

  aws ssm put-parameter --name "/$NAME/sentry/auth_token" --type SecureString --overwrite \
    --value "$SECRET" >/dev/null
  echo "Stored /$NAME/sentry/auth_token"
fi

unset SECRET

# STEP 2 - Verify
step "Parameters under /$NAME"

aws ssm get-parameters-by-path --path "/$NAME" --recursive \
  --query 'Parameters[].Name' --output text | tr '\t' '\n'

echo
echo "Done. Run scripts/deploy.sh."
