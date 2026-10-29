# RKTube.io

A Go API hosted on AWS, served at **https://api.rktube.io**

## Layout

```
api/
  cmd/server/          main.go: reads config, connects to the database, starts the HTTPS server
  internal/
    auth/              sign-in and sessions
      auth.go            Auth management, top level package
      user.go            User struct
      google.go          Google OAuth login
    cors/              lets the frontends call the API
    db/                Postgres connection, schema.sql
    users/             rktube users and their login methods (users, identities tables)
    dive/              dive features, including log upload endpoint
      handler.go         endpoints: upload, list dives, get dive
      parse.go           parses raw dive files
      postgres.go        saves and loads dives

deploy/
  rktube.service       systemd service that runs the API on the server

web/                   web frontend(s)
  dive/                dive frontend (React + TypeScript + Vite)
    src/App.tsx          sign-in check, top bar, and routes
    src/api.ts           API wrapper
    src/format.ts        formats for dates, depths, durations for display
    src/pages/           Frontend pages
    src/components/      Frontend UI components
    src/assets/          Assets
    public/              Resources
    src/styles.css       CSS Styles
    vite.config.ts       dev server on :5173

scripts/
  deploy.sh                        build, upload, restart on the server, smoke test
  smoke_test.sh                    checks production: API health, sign-in, CORS, frontend
  run_local.sh                     run the API locally
  server_shell.sh                  open a shell on the server through SSM
  cert_update.sh                   store the Cloudflare origin certificate in Parameter Store
  google_auth_secrets_update.sh    store the Google client secret in Parameter Store
  setup.sh                         one-time AWS setup: buckets, IAM role, firewall, server, IP, database, server user
  setup_frontend.sh                one-time AWS setup for frontend
  deploy_frontend.sh               build and deploy frontend
```

## Endpoints

```
GET  /healthz                 health check
GET  /auth/google/login       sign in with Google
GET  /auth/google/callback    Google redirects back here after sign-in
GET  /auth/me                 current user (401 if not signed in)
POST /auth/logout             sign out
POST /dive/upload             upload dive log files
GET  /dive/dives              lists stored dives
GET  /dive/dives/:id          returns a particular dive
```

## Dev machine setup (macOS)

1. Install tools

    ```bash
    brew install go awscli node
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

## Production overview

```
Domain + DNS   Cloudflare (rktube.io)
API            api.rktube.io -> Cloudflare proxy -> EC2 t4g.micro, us-west-2 (Go, systemd)
API TLS        Cloudflare edge certificate, Cloudflare origin certificate on the server
Database       RDS Postgres, private, only reachable from the server
Frontend       dive.rktube.io -> CloudFront -> private S3 bucket (rktube-web-dive-*)
Frontend TLS   ACM certificate (us-east-1)
Storage        S3: rktube-artifacts-* (server binary)
                   rktube-dive-* (uploaded dive logs)
Secrets        SSM Parameter Store, /rktube/*
Sign-in        Google OAuth, signed session cookie
Server access  SSM (no SSH, only port 443 open)
```

## Production setup from scratch

1. `./scripts/setup.sh`
2. Cloudflare: `api` A record to the printed IP (proxied)
3. `./scripts/cert_update.sh cert.pem key.pem` (Cloudflare origin certificate)
4. `./scripts/google_auth_secrets_update.sh`
5. `./scripts/deploy.sh`
6. `./scripts/setup_frontend.sh dive`, add the 2 CNAMEs it prints in Cloudflare (DNS only)
7. `./scripts/deploy_frontend.sh dive`

## Usage

```bash
./scripts/setup.sh                          # one time: bucket, IAM role, firewall, server, IP, database
./scripts/cert_update.sh cert.pem key.pem   # one time (mostly): store/replace the TLS certificate
./scripts/deploy.sh                         # build, upload, restart, smoke test
./scripts/smoke_test.sh                     # Runs checks against production
./scripts/setup_frontend.sh dive            # one time: configures hosting for https://dive.rktube.io
./scripts/deploy_frontend.sh dive           # build web/dive and deploy it
```

Run locally with Google sign-in, dive APIs and the frontend (http://localhost:5173):

```bash
DIVE_BUCKET=rktube-dive-494170326739 ./scripts/run_local.sh
cd web/dive && npm install && npm run dev
```

Run locally without sign-in (only /healthz):

```bash
cd api && go run ./cmd/server
```

Run tests (database tests are skipped if TEST_DATABASE_URL isn't set):

```bash
cd api && TEST_DATABASE_URL=postgres:///rktube_test go test ./...
```

Open a shell on the server through SSM

```bash
./scripts/server_shell.sh
```