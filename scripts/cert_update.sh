#!/usr/bin/env bash

#
# Store the Cloudflare Origin Certificate and its private key in
# AWS Parameter Store, then delete the local copies.
#
# Usage: scripts/cert_update.sh [cert-file] [key-file]
#   defaults: origin.pem and origin.key in the current folder
#
# Run scripts/deploy.sh afterwards so the server picks up the new certificate.
#

set -euo pipefail

export AWS_DEFAULT_REGION=${AWS_DEFAULT_REGION:-us-west-2}

step() { printf '\n==> %s\n' "$*"; }

NAME=rktube
CERT_FILE=${1:-origin.pem}
KEY_FILE=${2:-origin.key}

# STEP 0 - Check login status
step "Checking AWS login status"

if ! aws sts get-caller-identity >/dev/null 2>&1; then
  echo "Not logged in to AWS. Run: aws sso login" >&2
  exit 1
fi

# STEP 1 - Check if files are valid and exist
step "Checking $CERT_FILE and $KEY_FILE"

for f in "$CERT_FILE" "$KEY_FILE"; do
  if [[ ! -f "$f" ]]; then
    echo "File not found: $f" >&2
    exit 1
  fi
done

# Each file should be the right kind of PEM
if ! grep -q -- "-----BEGIN CERTIFICATE-----" "$CERT_FILE"; then
  echo "$CERT_FILE doesn't look like a certificate (no BEGIN CERTIFICATE line)" >&2
  exit 1
fi

if ! grep -q -- "-----BEGIN .*PRIVATE KEY-----" "$KEY_FILE"; then
  echo "$KEY_FILE doesn't look like a private key (no BEGIN PRIVATE KEY line)" >&2
  exit 1
fi

# The key must belong to the certificate, both contain the same public key
CERT_PUB=$(openssl x509 -in "$CERT_FILE" -noout -pubkey)
KEY_PUB=$(openssl pkey -in "$KEY_FILE" -pubout)

if [[ "$CERT_PUB" != "$KEY_PUB" ]]; then
  echo "$KEY_FILE is not the private key for $CERT_FILE" >&2
  exit 1
fi

# Show what we're about to store
openssl x509 -in "$CERT_FILE" -noout -subject -enddate

# STEP 2 - Upload (--overwrite replaces any previous version)
step "Uploading to Parameter Store"

aws ssm put-parameter --name "/$NAME/tls/cert" --type SecureString --overwrite \
  --value "file://$CERT_FILE" >/dev/null
aws ssm put-parameter --name "/$NAME/tls/key" --type SecureString --overwrite \
  --value "file://$KEY_FILE" >/dev/null

# Read the certificate back to confirm it was stored correctly
STORED=$(aws ssm get-parameter --name "/$NAME/tls/cert" --with-decryption \
  --query Parameter.Value --output text)

if [[ "$(openssl x509 -noout -fingerprint <<< "$STORED")" != "$(openssl x509 -in "$CERT_FILE" -noout -fingerprint)" ]]; then
  echo "Stored certificate doesn't match $CERT_FILE; local files kept" >&2
  exit 1
fi

# STEP 3 - Remove the local copies (the key now lives only in Parameter Store)
step "Removing local copies"

read -r -p "Delete $CERT_FILE and $KEY_FILE? [y/N] " ANSWER

if [[ "$ANSWER" =~ ^[Yy]$ ]]; then
 rm "$CERT_FILE" "$KEY_FILE"
 echo "Deleted."
else
 echo "Kept. Delete them yourself once you're done; the private key shouldn't stay on disk."
fi

echo
echo "Certificate stored. Run scripts/deploy.sh to install it on the server."
