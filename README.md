# RKTube.io

A Go API hosted on AWS, served at **https://api.rktube.io**

## Layout

```
api/       Go API (api/cmd/server/main.go)
deploy/    systemd service file
scripts/   setup, deploy, and certificate scripts
```

## Endpoints

```
GET  /healthz                 health check
GET  /auth/google/login       sign in with Google
GET  /auth/google/callback    Google redirects back here after sign-in
GET  /auth/me                 current user (401 if not signed in)
POST /auth/logout             sign out
```

## Dev machine setup (macOS)

1. Install tools

    ```bash
    brew install go awscli
    brew install --cask session-manager-plugin
    ```

2. AWS CLI account configuration

    ```bash
    aws configure sso
    #   SSO session name:      rktube
    #   SSO start URL:         <AWS access portal URL>
    #   SSO region:            us-west-2
    #   Default client region: us-west-2
    #   Profile name:          rktube
    ```

3. zshrc updates

    ```bash
    echo 'export AWS_PROFILE=rktube' >> ~/.zshrc && source ~/.zshrc
    ```

4. AWS login

    ```bash
    aws sso login
    aws sts get-caller-identity
    ```

5. Clone repo

    ```bash
    git clone git@github.com:Kieran2k15/rktube.git
    ```

6. Local Postgres Database

    ```bash
    brew install postgresql@17
    echo 'export PATH="$(brew --prefix postgresql@17)/bin:$PATH"' >> ~/.zshrc && source ~/.zshrc
    brew services start postgresql@17
    createdb rktube         # for running the server locally
    createdb rktube_test    # for tests
    ```

## Usage

```bash
./scripts/setup.sh                          # one time: bucket, IAM role, firewall, server, IP, database
./scripts/cert_update.sh cert.pem key.pem   # one time (mostly): store/replace the TLS certificate
./scripts/deploy.sh                         # build, upload, restart, health check
```

Run locally with Google sign-in (http://localhost:8080):

```bash
./scripts/run_local.sh
```

Run locally without sign-in (only /healthz):

```bash
cd api && go run ./cmd/server
```

Run tests (database tests are skipped if TEST_DATABASE_URL isn't set):

```bash
cd api && TEST_DATABASE_URL=postgres:///rktube_test go test ./...
```

Open a shell on the server

```bash
aws ec2 describe-instances --filters Name=tag:Name,Values=rktube \
  --query 'Reservations[].Instances[].InstanceId' --output text

aws ssm start-session --target <instance-id>
```