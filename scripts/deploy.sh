#!/usr/bin/env bash

#
# Deploy everything: the API, then the dive frontend. Each one asks y/N.
# API first, so the new frontend never calls an API that doesn't have its changes yet.
#

set -euo pipefail

# Runs from repo root
cd "$(dirname "$0")/.."

scripts/deploy_api.sh
scripts/deploy_frontend.sh dive
