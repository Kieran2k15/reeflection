#!/usr/bin/env bash

#
# Build the REEFlection frontend (web/dive) and deploy it to https://reeflection.ai
#
#   scripts/deploy_frontend.sh
#

set -euo pipefail

export AWS_DEFAULT_REGION=${AWS_DEFAULT_REGION:-us-west-2}

# Runs from repo root
cd "$(dirname "$0")/.."

step() { printf '\n==> %s\n' "$*"; }

# Only deploy what's merged into main
# shellcheck source=scripts/check_main.sh
source scripts/check_main.sh
check_main

NAME=rktube
SITE=dive
DOMAIN=reeflection.ai

# STEP 0 - Check login status
step "Checking AWS login status"

if ! ACCOUNT=$(aws sts get-caller-identity --query Account --output text 2>/dev/null); then
  echo "Not logged in to AWS. Run: aws sso login" >&2
  exit 1
fi

# Proceed check y/N
read -r -p "Deploy web/$SITE to https://$DOMAIN (AWS account $ACCOUNT)? [y/N] " REPLY
if [[ ! "$REPLY" =~ ^[Yy]$ ]]; then
  echo "Cancelled"
  exit 1
fi

# S3 bucket for frontend is created by setup_frontend.sh
BUCKET="$NAME-web-$SITE-$ACCOUNT"

# Get the distribution ID from Cloudfront for the domain
DIST_ID=$(aws cloudfront list-distributions \
  --query "DistributionList.Items[?Aliases.Items && contains(Aliases.Items, '$DOMAIN')].Id | [0]" --output text)

# Setup failure
if [[ "$DIST_ID" == "None" ]]; then
  echo "No CloudFront distribution for $DOMAIN. Run scripts/setup_frontend.sh first." >&2
  exit 1
fi

# Sentry: the release is the commit
# -dirty when there are uncommitted changes
RELEASE="reeflection@$(git rev-parse --short=12 HEAD)"
[[ -z "$(git status --porcelain)" ]] || RELEASE="$RELEASE-dirty"
export VITE_SENTRY_RELEASE="$RELEASE"

# Token for uploading source maps to Sentry (scripts/sentry_auth_token_update.sh)
SENTRY_AUTH_TOKEN=$(aws ssm get-parameter --name "/$NAME/sentry/auth_token" --with-decryption \
  --query Parameter.Value --output text)
export SENTRY_AUTH_TOKEN

# STEP 1 - Build.
# Bundles into web/$SITE/dist, and uploads its source maps to Sentry
# Uses .env.production (VITE_API_URL, VITE_SENTRY_DSN)
step "Building web/$SITE, release $RELEASE" # web/dive

(cd "web/$SITE" && npm ci && npm run build)

# STEP 2 - Upload
step "Uploading to s3://$BUCKET"

# Upload assets first, so the new HTML file isn't pointing at nothing
aws s3 sync "web/$SITE/dist/assets" "s3://$BUCKET/assets" \
  --cache-control "public, max-age=31536000, immutable"

# Removes old files, except assets/
aws s3 sync "web/$SITE/dist" "s3://$BUCKET" --exclude "assets/*" --delete \
  --cache-control "no-cache"

# STEP 3 - Tell CloudFront to drop its cached copies, so the new index.html is served now.
step "Invalidating CloudFront cache"

INV_ID=$(aws cloudfront create-invalidation --distribution-id "$DIST_ID" --paths "/*" \
  --query Invalidation.Id --output text)

# Blocking call, usually under a minute
aws cloudfront wait invalidation-completed --distribution-id "$DIST_ID" --id "$INV_ID"

# STEP 4 - Smoke test: checks production, API and frontend
scripts/smoke_test.sh

echo
echo "Deployed https://$DOMAIN"
