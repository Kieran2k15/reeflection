#!/usr/bin/env bash

#
# One-time AWS setup for rktube
#

set -euo pipefail

export AWS_DEFAULT_REGION=${AWS_DEFAULT_REGION:-us-west-2}

step() { printf '\n==> %s\n' "$*"; }

NAME=rktube

# STEP 0 - Check login status
step "Checking AWS login status"
if ! ACCOUNT=$(aws sts get-caller-identity --query Account --output text 2>/dev/null); then
  echo "Not logged in to AWS. Run: aws sso login" >&2
  exit 1
fi

# STEP 1 - S3 Bucket. Go binary is uploaded here.
step "Checking for S3 Bucket"

ARTIFACTS_BUCKET="$NAME-artifacts-$ACCOUNT"

if ! aws s3api head-bucket --bucket "$ARTIFACTS_BUCKET" 2>/dev/null; then
  step "Creating bucket $ARTIFACTS_BUCKET"
  aws s3 mb "s3://$ARTIFACTS_BUCKET"
fi

# Dive log uploads bucket.
DIVE_BUCKET="$NAME-dive-$ACCOUNT"

if ! aws s3api head-bucket --bucket "$DIVE_BUCKET" 2>/dev/null; then
  
  step "Creating bucket $DIVE_BUCKET"
  
  aws s3 mb "s3://$DIVE_BUCKET"
fi

# Versioning on the production dive bucket
# A deleted or overwritten file is kept as an old version
# The server's role can only add "delete markers", not remove old versions
aws s3api put-bucket-versioning --bucket "$DIVE_BUCKET" --versioning-configuration Status=Enabled

# Old versions are removed 30 days after being replaced or deleted
aws s3api put-bucket-lifecycle-configuration --bucket "$DIVE_BUCKET" --lifecycle-configuration '{
  "Rules": [{
    "ID": "expire-old-versions",
    "Status": "Enabled",
    "Filter": {},
    "NoncurrentVersionExpiration": {"NoncurrentDays": 30},
    "Expiration": {"ExpiredObjectDeleteMarker": true}
  }]
}'

# Dive log uploads bucket for local development (see scripts/run_local.sh)
DEV_DIVE_BUCKET="$NAME-dive-dev-$ACCOUNT"

if ! aws s3api head-bucket --bucket "$DEV_DIVE_BUCKET" 2>/dev/null; then
  step "Creating bucket $DEV_DIVE_BUCKET"
  aws s3 mb "s3://$DEV_DIVE_BUCKET"
fi

# STEP 2 - IAM role
step "Checking IAM role for server"

ROLE="$NAME-ec2"

if ! aws iam get-role --role-name "$ROLE" >/dev/null 2>&1; then
  step "Creating IAM role $ROLE"
  aws iam create-role --role-name "$ROLE" --assume-role-policy-document '{
    "Version": "2012-10-17",
    "Statement": [{"Effect": "Allow", "Principal": {"Service": "ec2.amazonaws.com"}, "Action": "sts:AssumeRole"}]
  }' >/dev/null
  aws iam attach-role-policy --role-name "$ROLE" \
    --policy-arn arn:aws:iam::aws:policy/AmazonSSMManagedInstanceCore
fi

# Grants read access to bucket for the role
aws iam put-role-policy --role-name "$ROLE" --policy-name read-artifacts --policy-document "{
  \"Version\": \"2012-10-17\",
  \"Statement\": [{\"Effect\": \"Allow\", \"Action\": \"s3:GetObject\", \"Resource\": \"arn:aws:s3:::$ARTIFACTS_BUCKET/*\"}]
}"

# Grants read access to this project's secrets in Parameter Store (TLS certificate, keys)
aws iam put-role-policy --role-name "$ROLE" --policy-name read-secrets --policy-document "{
  \"Version\": \"2012-10-17\",
  \"Statement\": [{\"Effect\": \"Allow\", \"Action\": \"ssm:GetParameter\", \"Resource\": \"arn:aws:ssm:$AWS_DEFAULT_REGION:$ACCOUNT:parameter/$NAME/*\"}]
}"

# Grants read/write access to the dive log uploads bucket for the role
aws iam put-role-policy --role-name "$ROLE" --policy-name dive-uploads --policy-document "{
  \"Version\": \"2012-10-17\",
  \"Statement\": [{\"Effect\": \"Allow\", \"Action\": [\"s3:PutObject\", \"s3:GetObject\", \"s3:DeleteObject\"], \"Resource\": \"arn:aws:s3:::$DIVE_BUCKET/*\"}]
}"

# Lets the server send sign-up alerts to its SNS topic (the topic and its email subscription are made in the console)
aws iam put-role-policy --role-name "$ROLE" --policy-name signup-alerts --policy-document "{
  \"Version\": \"2012-10-17\",
  \"Statement\": [{\"Effect\": \"Allow\", \"Action\": \"sns:Publish\", \"Resource\": \"arn:aws:sns:$AWS_DEFAULT_REGION:$ACCOUNT:reeflection-signups\"}]
}"

# Create instance profile if it doesn't exist
if ! aws iam get-instance-profile --instance-profile-name "$ROLE" >/dev/null 2>&1; then
  
  step "Creating instance profile for role $ROLE"
  
  aws iam create-instance-profile --instance-profile-name "$ROLE" >/dev/null
  aws iam add-role-to-instance-profile --instance-profile-name "$ROLE" --role-name "$ROLE"
  
  # IAM changes take a few seconds to reach EC2
  sleep 15
fi

# STEP 3 - Security Group (firewall allowing port 443 in)
step "Checking Security Group"

SG=$(aws ec2 describe-security-groups --filters Name=group-name,Values="$NAME-web" \
  --query 'SecurityGroups[0].GroupId' --output text)

if [[ "$SG" == "None" ]]; then
  
  step "Creating security group"
  
  SG=$(aws ec2 create-security-group --group-name "$NAME-web" \
    --description "HTTPS from anywhere" --query GroupId --output text)
fi

# Open 443 for HTTPS if it isn't already
HAS_443=$(aws ec2 describe-security-groups --group-ids "$SG" \
  --query 'length(SecurityGroups[0].IpPermissions[?FromPort==`443`])' --output text)

if [[ "$HAS_443" == "0" ]]; then
  
  step "Opening port 443"
  
  aws ec2 authorize-security-group-ingress --group-id "$SG" \
    --protocol tcp --port 443 --cidr 0.0.0.0/0 >/dev/null
fi

# STEP 4 - EC2 Instance
step "Checking EC2 Instance Status"

ID=$(aws ec2 describe-instances \
  --filters Name=tag:Name,Values="$NAME" Name=instance-state-name,Values=pending,running,stopping,stopped \
  --query 'Reservations[0].Instances[0].InstanceId' --output text)

if [[ "$ID" == "None" ]]; then
  
  step "Launching a new instance"
  
  ID=$(aws ec2 run-instances \
    --image-id resolve:ssm:/aws/service/ami-amazon-linux-latest/al2023-ami-kernel-default-arm64 \
    --instance-type t4g.micro \
    --security-group-ids "$SG" \
    --iam-instance-profile Name="$ROLE" \
    --metadata-options HttpTokens=required \
    --tag-specifications "ResourceType=instance,Tags=[{Key=Name,Value=$NAME}]" \
    --query 'Instances[0].InstanceId' --output text)
  
else
  
  step "Using existing instance $ID"
  
  aws ec2 start-instances --instance-ids "$ID" >/dev/null   # no-op if already running
  aws ec2 wait instance-running --instance-ids "$ID"
  
  # Instances launched before this script existed have no role; attach one.
  HAS_ROLE=$(aws ec2 describe-iam-instance-profile-associations \
    --filters Name=instance-id,Values="$ID" Name=state,Values=associated \
    --query 'IamInstanceProfileAssociations[0].AssociationId' --output text)
  
  if [[ "$HAS_ROLE" == "None" ]]; then
    
    step "Attaching IAM role and rebooting"
    
    aws ec2 associate-iam-instance-profile --instance-id "$ID" \
      --iam-instance-profile Name="$ROLE" >/dev/null
    aws ec2 reboot-instances --instance-ids "$ID"
    
    sleep 30
  fi
fi

# Blocking call, waits until server is running
aws ec2 wait instance-running --instance-ids "$ID"

# STEP 5 - Elastic IP
step "Checking Elastic IP Status"

ALLOC=$(aws ec2 describe-addresses --filters Name=tag:Name,Values="$NAME" \
  --query 'Addresses[0].AllocationId' --output text)

if [[ "$ALLOC" == "None" ]]; then
  
  step "Allocating an Elastic IP"
  
  ALLOC=$(aws ec2 allocate-address --domain vpc \
    --tag-specifications "ResourceType=elastic-ip,Tags=[{Key=Name,Value=$NAME}]" \
    --query AllocationId --output text)
fi

# Attach IP to server
aws ec2 associate-address --instance-id "$ID" --allocation-id "$ALLOC" >/dev/null
IP=$(aws ec2 describe-addresses --allocation-ids "$ALLOC" --query 'Addresses[0].PublicIp' --output text)

# STEP 6 - Session key - created once, not overwritten
step "Checking session key"

if ! aws ssm get-parameter --name "/$NAME/session/key" >/dev/null 2>&1; then
  
  step "Creating session key"
  
  aws ssm put-parameter --name "/$NAME/session/key" --type SecureString \
    --value "$(openssl rand -base64 32)" >/dev/null
fi

# STEP 7 - Database (RDS Postgres)
step "Checking database security group"

# Look up the database security group by name, "None" if it doesn't exist
DB_SG=$(aws ec2 describe-security-groups --filters Name=group-name,Values="$NAME-db" \
  --query 'SecurityGroups[0].GroupId' --output text)

if [[ "$DB_SG" == "None" ]]; then
  
  step "Creating database security group"
  
  DB_SG=$(aws ec2 create-security-group --group-name "$NAME-db" \
    --description "Postgres from the rktube server" --query GroupId --output text)
  
  # Postgres port 5432, only from instances in the server's security group
  aws ec2 authorize-security-group-ingress --group-id "$DB_SG" \
    --protocol tcp --port 5432 --source-group "$SG" >/dev/null
fi

# Database password - created once, not overwritten
step "Checking database password"

if ! aws ssm get-parameter --name "/$NAME/db/password" >/dev/null 2>&1; then
  
  step "Creating database password"
  
  aws ssm put-parameter --name "/$NAME/db/password" --type SecureString \
    --value "$(openssl rand -hex 24)" >/dev/null
fi

step "Checking database"

# Create the database if it doesn't exist
if ! aws rds describe-db-instances --db-instance-identifier "$NAME" >/dev/null 2>&1; then
  
  step "Creating database (NOTE: takes about 10 minutes, this will block)"
  
  # Read the password back from Parameter Store to give to RDS
  DB_PASSWORD=$(aws ssm get-parameter --name "/$NAME/db/password" --with-decryption \
    --query Parameter.Value --output text)
  
  # Smallest Postgres instance, private, encrypted, 7 days of backups
  aws rds create-db-instance \
    --db-instance-identifier "$NAME" \
    --engine postgres \
    --db-instance-class db.t4g.micro \
    --allocated-storage 20 \
    --storage-type gp3 \
    --storage-encrypted \
    --db-name "$NAME" \
    --master-username "$NAME" \
    --master-user-password "$DB_PASSWORD" \
    --vpc-security-group-ids "$DB_SG" \
    --no-publicly-accessible \
    --backup-retention-period 7 \
    --deletion-protection >/dev/null
fi

# Blocking call, waits until the database is ready
aws rds wait db-instance-available --db-instance-identifier "$NAME"

# Database hostname, the server uses this to connect
DB_HOST=$(aws rds describe-db-instances --db-instance-identifier "$NAME" \
  --query 'DBInstances[0].Endpoint.Address' --output text)

# STEP 8 - Wait for server to check in with SSM
step "Waiting for the instance to check in with SSM"

PING=""
for _ in $(seq 60); do
  PING=$(aws ssm describe-instance-information --filters Key=InstanceIds,Values="$ID" \
    --query 'InstanceInformationList[0].PingStatus' --output text)
  [[ "$PING" == "Online" ]] && break
  sleep 10
done

if [[ "$PING" != "Online" ]]; then
  echo "Instance never came online in SSM. Try: aws ec2 reboot-instances --instance-ids $ID, then rerun." >&2
  exit 1
fi

# STEP 9 - Server user name. The API server runs as this unprivileged user, not root (see deploy/rktube.service)
step "Checking server user $NAME"

# Runs on the server through SSM. Only creates the user if it doesn't exist yet.
# --system: service account, --no-create-home and nologin: nobody can sign in as it
USER_CMD=$(aws ssm send-command --instance-ids "$ID" \
  --document-name AWS-RunShellScript \
  --comment "setup $NAME user" \
  --parameters "{\"commands\": [
    \"id -u $NAME >/dev/null 2>&1 || useradd --system --no-create-home --shell /sbin/nologin $NAME\",
    \"id $NAME\"
  ]}" \
  --query Command.CommandId --output text)

# Blocks until the command is done, fails if it failed
if ! aws ssm wait command-executed --command-id "$USER_CMD" --instance-id "$ID" 2>/dev/null; then
  echo "Creating user $NAME on the server failed. See: aws ssm get-command-invocation --command-id $USER_CMD --instance-id $ID" >&2
  exit 1
fi

echo
echo "Setup complete"
echo "IP: $IP"
echo "Database: $DB_HOST"
