#!/usr/bin/env bash

#
# Build a frontend from web/<name> and deploy it to https://<name>.rktube.io
# Defaults to web/dive but can take a parameter
#
#   scripts/deploy_frontend.sh          # dive
#   scripts/deploy_frontend.sh other    # web/other
#

set -euo pipefail

export AWS_DEFAULT_REGION=${AWS_DEFAULT_REGION:-us-west-2}

# Runs from repo root
cd "$(dirname "$0")/.."

step() { printf '\n==> %s\n' "$*"; }

NAME=rktube
SITE=${1:-dive}
DOMAIN="$SITE.rktube.io"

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
  echo "No CloudFront distribution for $DOMAIN. Run scripts/setup_frontend.sh $SITE first." >&2
  exit 1
fi

# STEP 1 - Build.
# Bundles into web/$SITE/dist
# Uses .env.production (VITE_API_URL)
step "Building web/$SITE" # web/dive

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
