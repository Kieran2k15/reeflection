#!/usr/bin/env bash

#
# Quick checks against production (API and frontend), to catch a broken deploy.
# Both deploy.sh and deploy_frontend.sh run it at the end.
# Doesn't sign in with Google, but does use the read-only demo account
# Exits 1 if any check fails
#

set -euo pipefail

API=https://api.reeflection.ai
FRONTEND=https://reeflection.ai

# Origins that must be rejected: a lookalike subdomain (proves exact matching), and another site
BAD_ORIGINS=(https://not.reeflection.ai https://google.ca)

# An ID nothing has. Changes to it are refused for the demo before anything is looked up (403, not 404)
ZERO=00000000-0000-0000-0000-000000000000

FAILED=0

step() { printf '\n==> %s\n' "$*"; }
pass() { printf '  ok    %s\n' "$1"; }
fail() { printf '  FAIL  %s: %s\n' "$1" "$2"; FAILED=$((FAILED + 1)); }

# Checks the response status code
#   expect_status NAME WANT CURL_ARGS...
expect_status() {
  local name=$1 want=$2
  shift 2

  local got
  got=$(curl -sS -o /dev/null -w '%{http_code}' --max-time 10 "$@" || true)

  if [[ "$got" == "$want" ]]; then pass "$name"; else fail "$name" "status $got, want $want"; fi
}

# Checks the response body contains some text. Fails on 4xx/5xx too (-f)
#   expect_body NAME TEXT CURL_ARGS...
expect_body() {
  local name=$1 want=$2
  shift 2

  local body
  if ! body=$(curl -fsS --max-time 10 "$@"); then
    fail "$name" "request failed"
    return
  fi

  if [[ "$body" == *"$want"* ]]; then pass "$name"; else fail "$name" "response doesn't contain '$want'"; fi
}

# Checks one response header. WANT can be a pattern (https://accounts.google.com/*),
# and "" means the header must be missing
#   expect_header NAME HEADER WANT CURL_ARGS...
expect_header() {

  local name=$1 header=$2 want=$3
  shift 3

  # -D - prints the response headers, the body is thrown away. A failed request is a
  # failed check, otherwise "header must be missing" would pass with no response at all
  local headers
  if ! headers=$(curl -sS -o /dev/null -D - --max-time 10 "$@"); then
    fail "$name" "request failed"
    return
  fi

  # Find the header, case-insensitive (HTTP/2 lower-cases them). tr removes the \r line endings
  local got
  got=$(printf '%s' "$headers" | tr -d '\r' | grep -i "^$header:" | head -1 | cut -d' ' -f2- || true)

  # want is unquoted on purpose, so * works as a wildcard
  # shellcheck disable=SC2053
  if [[ "$got" == $want ]]; then pass "$name"; else fail "$name" "$header is '$got', want '$want'"; fi
}

step "API $API"

# Healthz heck post-deploy
expect_status "healthz is up" 200 --retry 5 --retry-delay 2 --retry-connrefused "$API/healthz"

# APIs that require sign-in should return 401. A photo's files too: a route that didn't exist would be a 404
for path in /auth/me /dive/dives /dive/trips /dive/pictures /dive/summary \
  "/dive/pictures/$ZERO/hd" "/dive/pictures/$ZERO/sd" "/dive/pictures/$ZERO/thumb"; do
  expect_status "$path needs sign-in" 401 "$API$path"
done

# Sign-in starts at Google, and only for allowed frontends (open-redirect protection)
expect_header "login redirects to Google" Location "https://accounts.google.com/*" \
  -G --data-urlencode "return_to=$FRONTEND/" "$API/auth/google/login"

# CORS: the frontend can read responses, with cookies
expect_header "CORS allows frontend" Access-Control-Allow-Origin "$FRONTEND" -H "Origin: $FRONTEND" "$API/healthz"
expect_header "CORS allows cookies" Access-Control-Allow-Credentials true -H "Origin: $FRONTEND" "$API/healthz"
expect_header "CORS Vary: Origin" Vary "*Origin*" -H "Origin: $FRONTEND" "$API/healthz"

# Preflight, the browser asks before a POST with a JSON body
expect_status "preflight from frontend" 204 -X OPTIONS \
  -H "Origin: $FRONTEND" -H "Access-Control-Request-Method: POST" "$API/dive/dives/upload"

# Every change on the dive, trip and photo pages is a PATCH or DELETE, asked about the same way
for method in PATCH DELETE; do
  expect_header "preflight allows $method" Access-Control-Allow-Methods "*$method*" -X OPTIONS \
    -H "Origin: $FRONTEND" -H "Access-Control-Request-Method: $method" "$API/dive/dives/$ZERO"
done

# Bad origins: no sign-in redirect, no CORS headers, no preflight approval.
# The origin is in each check's name, so a failure says which one
for o in "${BAD_ORIGINS[@]}"; do
  expect_status "login rejects $o" 400 \
    -G --data-urlencode "return_to=$o/" "$API/auth/google/login"
  expect_header "CORS blocks $o" Access-Control-Allow-Origin "" -H "Origin: $o" "$API/healthz"
  expect_header "preflight blocks $o" Access-Control-Allow-Origin "" -X OPTIONS \
    -H "Origin: $o" -H "Access-Control-Request-Method: POST" "$API/dive/dives/upload"
  expect_status "demo sign-in rejects $o" 403 -X POST -H "Origin: $o" "$API/auth/demo"
done

step "Demo account"

# Cookie jar for the demo session, deleted when the script ends
JAR=$(mktemp)
trap 'rm -f "$JAR"' EXIT

# Sign in to the demo from the frontend (-c saves the session cookie into the jar)
expect_body "demo sign-in" '"read_only":true' -X POST -H "Origin: $FRONTEND" -c "$JAR" "$API/auth/demo"

# With the demo cookie (-b): signed in and read-only, can read everything, can't change anything
expect_body "demo session is read-only" '"read_only":true' -b "$JAR" "$API/auth/me"

# Each page's data loads (Barry has dives and trips; no photos yet, so an empty list)
for path in /dive/dives /dive/dives/latest /dive/trips /dive/summary /dive/drawings /dive/pictures; do
  expect_status "demo can read $path" 200 -b "$JAR" "$API$path"
done

# Every route that changes data refuses the demo (RequireWritable). A new write route goes in this list
WRITES=(
  "POST /dive/dives/upload"
  "POST /dive/dives/create"
  "POST /dive/dives/scan"
  "POST /dive/dives/delete"
  "POST /dive/dives/reprocess"
  "PATCH /dive/dives"
  "PATCH /dive/dives/$ZERO"
  "DELETE /dive/dives/$ZERO"
  "POST /dive/dives/$ZERO/reprocess"
  "POST /dive/dives/$ZERO/reflection"
  "POST /dive/trips"
  "PATCH /dive/trips/$ZERO"
  "DELETE /dive/trips/$ZERO"
  "POST /dive/pictures"
  "PATCH /dive/pictures/$ZERO"
  "DELETE /dive/pictures/$ZERO"
)
for write in "${WRITES[@]}"; do
  read -r method path <<<"$write"
  expect_status "demo can't $method $path" 403 -X "$method" -b "$JAR" "$API$path"
done

step "Frontend $FRONTEND"

# The page loads. index.html has the element React draws into
expect_body "frontend serves the app" '<div id="root">' "$FRONTEND/"

# Single page app fallback: a path with no file behind it still gets the app
# (CloudFront turns S3's 403 into index.html, setup_frontend.sh step 4)
expect_body "unknown path serves the app" '<div id="root">' "$FRONTEND/some/page"

# http:// is sent to https://
expect_status "http redirects to https" 301 "http://${FRONTEND#https://}/"

# index.html is never cached, so a new deploy shows up straight away (deploy_frontend.sh step 2)
expect_header "index.html not cached" Cache-Control "no-cache" "$FRONTEND/"

echo
if ((FAILED > 0)); then
  echo "$FAILED check(s) failed" >&2
  exit 1
fi
echo "All checks passed"
