#!/usr/bin/env bash

#
# Re-read uploaded dive files with the current parser and update the saved dives
#
# Uses POST /dive/dives/reprocess.
#
#   ./scripts/reprocess.sh            your own dives (whoever owns the cookie passed in)
#   ./scripts/reprocess.sh <user-id>  another user's dives (works for admin cookies only)
#
#

set -euo pipefail

API=${API:-https://api.reeflection.ai}
USER_ID=${1:-}

read -rsp "rktube_session cookie value: " SESSION
echo

# Your own dives without a user ID, someone else's with ?user=
URL="$API/dive/dives/reprocess"
if [[ -n "$USER_ID" ]]; then
  URL="$URL?user=$USER_ID"
fi

# Prints the server's answer: {"files": N, "dives": N, "failed": N}, or the error
curl -sS --fail-with-body -b "rktube_session=$SESSION" -X POST "$URL"
echo
