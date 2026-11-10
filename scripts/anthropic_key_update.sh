#!/usr/bin/env bash

#
# Store the Anthropic API key (AI reflections) in AWS Parameter Store.
#
#   /rktube/anthropic/api_key   prompted for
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

# STEP 1 - Get the Anthropic API key
step "Anthropic API key"

read -r -s -p "Paste the Anthropic API key: " SECRET
echo

if [[ -z "$SECRET" ]]; then
  echo "No key entered." >&2
  exit 1
else
  if [[ "$SECRET" != sk-ant-* ]]; then
    echo "That doesn't look like an Anthropic API key (they start with sk-ant-)" >&2
    exit 1
  fi

  aws ssm put-parameter --name "/$NAME/anthropic/api_key" --type SecureString --overwrite \
    --value "$SECRET" >/dev/null
  echo "Stored /$NAME/anthropic/api_key"
fi

unset SECRET

# STEP 2 - Verify
step "Parameters under /$NAME"

aws ssm get-parameters-by-path --path "/$NAME" --recursive \
  --query 'Parameters[].Name' --output text | tr '\t' '\n'

echo
echo "Done. Run scripts/deploy.sh."
