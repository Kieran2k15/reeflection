#!/usr/bin/env bash

#
# Store the Google sign-in secrets in AWS Parameter Store.
#
#   /rktube/google/client_secret   prompted for, never shown on screen
#   /rktube/session/key            random key for signing session cookies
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

# STEP 1 - Get google client secret
step "Google client secret"

read -r -s -p "Paste the Google client secret: " SECRET
echo

if [[ -z "$SECRET" ]]; then
  echo "No secret entered." >&2
  exit 1
else
  if [[ "$SECRET" != GOCSPX-* ]]; then
    echo "That doesn't look like a Google client secret (they start with GOCSPX-)" >&2
    exit 1
  fi

  aws ssm put-parameter --name "/$NAME/google/client_secret" --type SecureString --overwrite \
    --value "$SECRET" >/dev/null
  echo "Stored /$NAME/google/client_secret"
fi

unset SECRET

# STEP 2 - Session key (replacing it logs out)
step "Session key"

# Check if there is an existing key
if aws ssm get-parameter --name "/$NAME/session/key" >/dev/null 2>&1; then
  read -r -p "A session key already exists. Replace it? This logs everyone out. [y/N] " ANSWER
else
  ANSWER=y
fi

if [[ "$ANSWER" =~ ^[Yy]$ ]]; then
  # Generate a new key and store it
  aws ssm put-parameter --name "/$NAME/session/key" --type SecureString --overwrite \
    --value "$(openssl rand -base64 32)" >/dev/null
  echo "Stored /$NAME/session/key"
else
  echo "Using existing session key."
fi

# STEP 3 - Verify
step "Parameters under /$NAME"

aws ssm get-parameters-by-path --path "/$NAME" --recursive \
  --query 'Parameters[].Name' --output text | tr '\t' '\n'

echo
echo "Done. Run scripts/deploy.sh."
