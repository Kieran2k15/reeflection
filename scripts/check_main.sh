#!/usr/bin/env bash

#
# Deploys only ship what's been merged: on main, nothing uncommitted, and the same commit as GitHub.
# Sourced by deploy_api.sh and deploy_frontend.sh (deploy.sh runs both).
#
#   DEPLOY_ANYWAY=1 scripts/deploy.sh    skips the check, ex. an urgent fix that isn't merged yet
#

check_main() {

  if [[ "${DEPLOY_ANYWAY:-}" == 1 ]]; then
    echo "DEPLOY_ANYWAY=1, skipping the main branch check" >&2
    return
  fi

  local branch
  branch=$(git rev-parse --abbrev-ref HEAD)
  if [[ "$branch" != main ]]; then
    echo "On branch '$branch'. Deploy from main: git checkout main && git pull" >&2
    exit 1
  fi

  # Untracked files count too: the build would pick up a stray .go or .tsx file
  if [[ -n "$(git status --porcelain)" ]]; then
    echo "Uncommitted changes. Merge them through a PR, or stash them, before deploying:" >&2
    git status --short >&2
    exit 1
  fi

  git fetch --quiet origin main
  if [[ "$(git rev-parse HEAD)" != "$(git rev-parse origin/main)" ]]; then
    echo "Local main isn't the same as GitHub's. Run: git pull" >&2
    exit 1
  fi
}
