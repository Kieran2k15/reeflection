#!/usr/bin/env bash

#
# One-time AWS setup to host the REEFlection frontend (web/dive) at https://reeflection.ai
#
#   scripts/setup_frontend.sh
#
#
# Safely idempotent
#

set -euo pipefail

export AWS_DEFAULT_REGION=${AWS_DEFAULT_REGION:-us-west-2}

step() { printf '\n==> %s\n' "$*"; }

NAME=rktube
SITE=dive
DOMAIN=reeflection.ai

# STEP 0 - Check login status
step "Checking AWS login status"
if ! ACCOUNT=$(aws sts get-caller-identity --query Account --output text 2>/dev/null); then
  echo "Not logged in to AWS. Run: aws sso login" >&2
  exit 1
fi

if [[ ! -d "$(dirname "$0")/../web/$SITE" ]]; then
  echo "No frontend at web/$SITE" >&2
  exit 1
fi

# STEP 1 - S3 bucket for the built files (index.html, assets/).
step "Checking for frontend S3 bucket"

BUCKET="$NAME-web-$SITE-$ACCOUNT"

if ! aws s3api head-bucket --bucket "$BUCKET" 2>/dev/null; then

  step "Creating bucket $BUCKET"

  # First time creation of S3 bucket to host frontend files
  aws s3 mb "s3://$BUCKET"
fi

# STEP 2 - HTTPS certificate for the domain, from AWS Certificate Manager (aka ACM).
step "Checking certificate for $DOMAIN"

# Fetch for the certs, only proceed if they don't exist already
CERT_ARN=$(aws acm list-certificates --region us-east-1 \
  --certificate-statuses PENDING_VALIDATION ISSUED \
  --query "CertificateSummaryList[?DomainName=='$DOMAIN'].CertificateArn | [0]" --output text)

if [[ "$CERT_ARN" == "None" ]]; then
  step "Requesting certificate"

  # Generates a certificate for the domain
  CERT_ARN=$(aws acm request-certificate --region us-east-1 \
    --domain-name "$DOMAIN" --validation-method DNS \
    --query CertificateArn --output text)
fi

CERT_STATUS=$(aws acm describe-certificate --region us-east-1 --certificate-arn "$CERT_ARN" \
  --query Certificate.Status --output text)

if [[ "$CERT_STATUS" != "ISSUED" ]]; then

  # Not issued yet. Need to proving we own the domain
  # AWS gives a random CNAME record to add, then checks DNS for it
  # The record takes a few seconds to appear after the request
  RECORD="None"

  # ACM takes time to generate the record, so wait for that
  for _ in $(seq 15); do
    RECORD=$(aws acm describe-certificate --region us-east-1 --certificate-arn "$CERT_ARN" \
      --query 'Certificate.DomainValidationOptions[0].ResourceRecord.[Name, Value]' --output text)
    [[ "$RECORD" != "None" ]] && break
    sleep 2
  done

  read -r REC_NAME REC_VALUE <<< "$RECORD"

  echo
  echo "CNAME for Cloudflare DNS record."
  echo "This goes into Cloudflare, in the $DOMAIN zone (DNS -> Records -> Add record)"
  echo "DO NOT REMOVE - ACM will re-use it to renew the ertificate"
  echo
  echo "  Type:    CNAME"
  echo "  Name:    ${REC_NAME%.}"
  echo "  Target:  ${REC_VALUE%.}"
  echo "  Proxy:   off (DNS only, grey cloud)"
  echo
  echo "Waiting for AWS to see it..."

  # Waits until CNAME record is added
  # Cloudflare → reeflection.ai → DNS → Records → Add record
  # Getting the record back proves we own the domain
  # NOTE: Using east here because CloudFront only looks for certs from there.
  aws acm wait certificate-validated --region us-east-1 --certificate-arn "$CERT_ARN"
fi

# STEP 3 - Origin Access Control: lets CloudFront sign its requests to the private S3 bucket
step "Checking CloudFront origin access control"

# Origin Access Control name
# "rktube-web-dive"
OAC_NAME="$NAME-web-$SITE"

OAC_ID=$(aws cloudfront list-origin-access-controls \
  --query "OriginAccessControlList.Items[?Name=='$OAC_NAME'].Id | [0]" --output text)

if [[ "$OAC_ID" == "None" ]]; then

  step "Creating origin access control"

  # ID for the name above not found / created previously, so do that now
  OAC_ID=$(aws cloudfront create-origin-access-control \
    --origin-access-control-config "Name=$OAC_NAME,SigningProtocol=sigv4,SigningBehavior=always,OriginAccessControlOriginType=s3" \
    --query OriginAccessControl.Id --output text)
fi

# STEP 4 - Set up CloudFront distribution: serves the bucket over HTTPS at the domain
step "Checking CloudFront distribution for $DOMAIN"

# Found by its domain name (alias)
DIST_ID=$(aws cloudfront list-distributions \
  --query "DistributionList.Items[?Aliases.Items && contains(Aliases.Items, '$DOMAIN')].Id | [0]" --output text)

if [[ "$DIST_ID" == "None" ]]; then

  step "Creating distribution, this takes a few minutes to go live..."

  # Settings overview:
  # - Origins: the bucket, read through the origin access control
  # - DefaultCacheBehavior: http -> https redirect, GET/HEAD only, gzip/brotli, and AWS's
  #   managed "CachingOptimized" policy, which follows the Cache-Control headers deploy_frontend.sh sets
  # - CustomErrorResponses: single page app fallback. The bucket answers 403 for files that
  #   don't exist, so any unknown path gets index.html and React decides what to show
  # - PriceClass_100: only North America and Europe edge locations, the cheapest
  # - CallerReference: any unique string, stops a retried request creating two distributions
  DIST_CONFIG=$(cat <<JSON
{
  "CallerReference": "$DOMAIN-$(date +%s)",
  "Comment": "REEFlection frontend ($DOMAIN)",
  "Enabled": true,
  "Aliases": {"Quantity": 1, "Items": ["$DOMAIN"]},
  "DefaultRootObject": "index.html",
  "Origins": {"Quantity": 1, "Items": [{
    "Id": "s3",
    "DomainName": "$BUCKET.s3.$AWS_DEFAULT_REGION.amazonaws.com",
    "S3OriginConfig": {"OriginAccessIdentity": ""},
    "OriginAccessControlId": "$OAC_ID"
  }]},
  "DefaultCacheBehavior": {
    "TargetOriginId": "s3",
    "ViewerProtocolPolicy": "redirect-to-https",
    "CachePolicyId": "658327ea-f89d-4fab-a63d-7e88639e58f6",
    "Compress": true,
    "AllowedMethods": {"Quantity": 2, "Items": ["GET", "HEAD"],
      "CachedMethods": {"Quantity": 2, "Items": ["GET", "HEAD"]}}
  },
  "CustomErrorResponses": {"Quantity": 2, "Items": [
    {"ErrorCode": 403, "ResponsePagePath": "/index.html", "ResponseCode": "200", "ErrorCachingMinTTL": 10},
    {"ErrorCode": 404, "ResponsePagePath": "/index.html", "ResponseCode": "200", "ErrorCachingMinTTL": 10}
  ]},
  "ViewerCertificate": {
    "ACMCertificateArn": "$CERT_ARN",
    "SSLSupportMethod": "sni-only",
    "MinimumProtocolVersion": "TLSv1.2_2021"
  },
  "PriceClass": "PriceClass_100",
  "HttpVersion": "http2and3",
  "IsIPV6Enabled": true
}
JSON
)

  # Create the Cloudfront distribution
  DIST_ID=$(aws cloudfront create-distribution --distribution-config "$DIST_CONFIG" \
    --query Distribution.Id --output text)
fi

# STEP 5 - Bucket policy: CloudFront can read files, but only for the distributions that serve this bucket.
step "Setting bucket policy"

# ARNs of every distribution with this bucket as an origin, as a JSON list
DIST_ARNS=$(aws cloudfront list-distributions \
  --query "DistributionList.Items[?Origins.Items[?DomainName=='$BUCKET.s3.$AWS_DEFAULT_REGION.amazonaws.com']].ARN" \
  --output json)

echo "  Bucket:        ${BUCKET}"
echo "  Account:       ${ACCOUNT}"
echo "  Readable by:   $(echo "$DIST_ARNS" | tr -d '\n ')"

aws s3api put-bucket-policy --bucket "$BUCKET" --policy "{
  \"Version\": \"2012-10-17\",
  \"Statement\": [{
    \"Effect\": \"Allow\",
    \"Principal\": {\"Service\": \"cloudfront.amazonaws.com\"},
    \"Action\": \"s3:GetObject\",
    \"Resource\": \"arn:aws:s3:::$BUCKET/*\",
    \"Condition\": {\"StringEquals\": {\"AWS:SourceArn\": $DIST_ARNS}}
  }]
}"

DIST_DOMAIN=$(aws cloudfront get-distribution --id "$DIST_ID" --query Distribution.DomainName --output text)

echo "  Distribution:  ${DIST_ID} (${DIST_DOMAIN})"

echo
echo "Setup complete"
echo
echo "Add this record in Cloudflare:"
echo
echo "  Zone:    $DOMAIN"
echo "  Type:    CNAME"
echo "  Name:    @"
echo "  Target:  $DIST_DOMAIN"
echo "  Proxy:   off"
echo
echo "Replaces the current $DOMAIN redirect. Run scripts/deploy_frontend.sh to deploy"
echo
