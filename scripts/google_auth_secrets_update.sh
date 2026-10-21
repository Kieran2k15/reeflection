#!/usr/bin/env bash

#
# Store the Google client secret in AWS Parameter Store.
#
#   /rktube/google/client_secret   prompted for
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

# STEP 2 - Verify
step "Parameters under /$NAME"

aws ssm get-parameters-by-path --path "/$NAME" --recursive \
  --query 'Parameters[].Name' --output text | tr '\t' '\n'

echo
echo "Done. Run scripts/deploy.sh."
