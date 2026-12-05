#!/usr/bin/env bash

#
# Build the Go API and deploy it to EC2.
# Run scripts/setup.sh once before using this.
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

# STEP 0 - Check login status
step "Checking AWS login status"

if ! ACCOUNT=$(aws sts get-caller-identity --query Account --output text 2>/dev/null); then
  echo "Not logged in to AWS. Run: aws sso login" >&2
  exit 1
fi

# Proceed check y/N
read -r -p "Deploy to production (AWS account $ACCOUNT)? [y/N] " REPLY
if [[ ! "$REPLY" =~ ^[Yy]$ ]]; then
  echo "Cancelled"
  exit 1
fi

# STEP 1 - Go Build
step "Building for Linux on ARM..."

mkdir -p dist
(cd api && go vet ./... && GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -o ../dist/server ./cmd/server)

# STEP 2 - Upload binary and service file to S3
step "Uploading binary and service file"

NAME=rktube
ARTIFACTS_BUCKET="$NAME-artifacts-$ACCOUNT"

aws s3 cp dist/server "s3://$ARTIFACTS_BUCKET/server"
aws s3 cp deploy/rktube.service "s3://$ARTIFACTS_BUCKET/rktube.service"

# STEP 3 - Find the server
step "Finding the server ID"

ID=$(aws ec2 describe-instances \
  --filters Name=tag:Name,Values="$NAME" Name=instance-state-name,Values=running \
  --query 'Reservations[0].Instances[0].InstanceId' --output text)

if [[ "$ID" == "None" ]]; then
  echo "No running instance tagged Name=$NAME. Run scripts/setup.sh first." >&2
  exit 1
fi

# Database hostname, passed to the server in DATABASE_URL below
DB_HOST=$(aws rds describe-db-instances --db-instance-identifier "$NAME" \
  --query 'DBInstances[0].Endpoint.Address' --output text)

# STEP 4 - Tell the server to install the new binary, fetch the TLS certificate and secrets, and restart (via SSM)
step "Installing and restarting on $ID"

# Queue the command, this returns right away
CMD=$(aws ssm send-command --instance-ids "$ID" \
  --document-name AWS-RunShellScript \
  --comment "deploy $NAME" \
  --parameters "{\"commands\": [
    \"set -e\",
    \"id -u $NAME >/dev/null || (echo 'User $NAME missing on the server, run scripts/setup.sh' >&2; exit 1)\",
    \"aws s3 cp s3://$ARTIFACTS_BUCKET/rktube.service /etc/systemd/system/rktube.service\",
    \"aws s3 cp s3://$ARTIFACTS_BUCKET/server /usr/local/bin/rktube.new\",
    \"chmod 755 /usr/local/bin/rktube.new\",
    \"mv /usr/local/bin/rktube.new /usr/local/bin/rktube\",
    \"mkdir -p /etc/rktube/tls\",
    \"aws ssm get-parameter --region $AWS_DEFAULT_REGION --name /$NAME/tls/cert --with-decryption --query Parameter.Value --output text > /etc/rktube/tls/cert.pem\",
    \"aws ssm get-parameter --region $AWS_DEFAULT_REGION --name /$NAME/tls/key --with-decryption --query Parameter.Value --output text > /etc/rktube/tls/key.pem\",
    \"chmod 600 /etc/rktube/tls/cert.pem /etc/rktube/tls/key.pem\",
    \"chown $NAME:$NAME /etc/rktube/tls/cert.pem /etc/rktube/tls/key.pem\",
    \"umask 077\",
    \"aws ssm get-parameter --region $AWS_DEFAULT_REGION --name /$NAME/google/client_secret --with-decryption --query Parameter.Value --output text | sed 's/^/GOOGLE_CLIENT_SECRET=/' > /etc/rktube/secrets.env\",
    \"aws ssm get-parameter --region $AWS_DEFAULT_REGION --name /$NAME/google/google_maps_javascript_api_key --with-decryption --query Parameter.Value --output text | sed 's/^/GOOGLE_MAPS_JAVASCRIPT_API_KEY=/' >> /etc/rktube/secrets.env\",
    \"aws ssm get-parameter --region $AWS_DEFAULT_REGION --name /$NAME/anthropic/api_key --with-decryption --query Parameter.Value --output text | sed 's/^/ANTHROPIC_API_KEY=/' >> /etc/rktube/secrets.env\",
    \"aws ssm get-parameter --region $AWS_DEFAULT_REGION --name /$NAME/sentry/api_dsn --with-decryption --query Parameter.Value --output text | sed 's/^/SENTRY_DSN=/' >> /etc/rktube/secrets.env\",
    \"aws ssm get-parameter --region $AWS_DEFAULT_REGION --name /$NAME/session/key --with-decryption --query Parameter.Value --output text | sed 's/^/SESSION_KEY=/' >> /etc/rktube/secrets.env\",
    \"aws ssm get-parameter --region $AWS_DEFAULT_REGION --name /$NAME/db/password --with-decryption --query Parameter.Value --output text | sed 's|^|DATABASE_URL=postgres://$NAME:|; s|\$|@$DB_HOST:5432/$NAME?sslmode=require|' >> /etc/rktube/secrets.env\",
    \"systemctl daemon-reload\",
    \"systemctl enable rktube\",
    \"systemctl restart rktube\",
    \"sleep 2\",
    \"systemctl is-active rktube\"
  ]}" \
  --query Command.CommandId --output text)

# Blocks until deployment is complete
aws ssm wait command-executed --command-id "$CMD" --instance-id "$ID" 2>/dev/null || true

# Get result
RESULT=$(aws ssm get-command-invocation --command-id "$CMD" --instance-id "$ID" \
  --query '[Status, StandardOutputContent, StandardErrorContent]' --output text)

echo "$RESULT"
if [[ "$RESULT" != Success* ]]; then
  echo "Deploy failed on the instance (output above)." >&2
  exit 1
fi

# STEP 5 - Smoke test: health, sign-in and CORS checks against production
scripts/smoke_test.sh
