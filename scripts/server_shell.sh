#!/usr/bin/env bash

#
# Open a shell on the rktube server, through SSM
# Needs the session-manager-plugin (see README)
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

# STEP 1 - Find the server
step "Finding the server ID"

ID=$(aws ec2 describe-instances \
  --filters Name=tag:Name,Values="$NAME" Name=instance-state-name,Values=running \
  --query 'Reservations[0].Instances[0].InstanceId' --output text)

if [[ "$ID" == "None" ]]; then
  echo "No running instance tagged Name=$NAME. Run scripts/setup.sh first." >&2
  exit 1
fi

# STEP 2 - Open the session
step "Opening a shell on $ID"

exec aws ssm start-session --target "$ID"
