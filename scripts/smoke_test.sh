#!/usr/bin/env bash

#
# Quick checks against production, to catch a broken deploy.
# For now, only checking non-sign-in things
# Exits 1 if any check fails
#

set -euo pipefail

API=https://api.rktube.io
FRONTEND=https://dive.rktube.io

# Origins that must be rejected: a lookalike subdomain (proves exact matching), and another site
BAD_ORIGINS=(https://not.rktube.io https://google.ca)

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

step "Smoke testing $API (frontend $FRONTEND)"

# Healthz heck post-deploy
expect_status "healthz is up" 200 --retry 5 --retry-delay 2 --retry-connrefused "$API/healthz"

# APIs that require sign-in should return 401
expect_status "/auth/me needs sign-in" 401 "$API/auth/me"
expect_status "/dive/dives needs sign-in" 401 "$API/dive/dives"

# Sign-in starts at Google, and only for allowed frontends (open-redirect protection)
expect_header "login redirects to Google" Location "https://accounts.google.com/*" \
  -G --data-urlencode "return_to=$FRONTEND/" "$API/auth/google/login"

# CORS: the frontend can read responses, with cookies
expect_header "CORS allows frontend" Access-Control-Allow-Origin "$FRONTEND" -H "Origin: $FRONTEND" "$API/healthz"
expect_header "CORS allows cookies" Access-Control-Allow-Credentials true -H "Origin: $FRONTEND" "$API/healthz"
expect_header "CORS Vary: Origin" Vary "*Origin*" -H "Origin: $FRONTEND" "$API/healthz"

# Preflight, the browser asks before a POST with a JSON body
expect_status "preflight from frontend" 204 -X OPTIONS \
  -H "Origin: $FRONTEND" -H "Access-Control-Request-Method: POST" "$API/dive/upload"

# Bad origins: no sign-in redirect, no CORS headers, no preflight approval.
# The origin is in each check's name, so a failure says which one
for o in "${BAD_ORIGINS[@]}"; do
  expect_status "login rejects $o" 400 \
    -G --data-urlencode "return_to=$o/" "$API/auth/google/login"
  expect_header "CORS blocks $o" Access-Control-Allow-Origin "" -H "Origin: $o" "$API/healthz"
  expect_header "preflight blocks $o" Access-Control-Allow-Origin "" -X OPTIONS \
    -H "Origin: $o" -H "Access-Control-Request-Method: POST" "$API/dive/upload"
done

echo
if ((FAILED > 0)); then
  echo "$FAILED check(s) failed" >&2
  exit 1
fi
echo "All checks passed"
