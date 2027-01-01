#!/usr/bin/env bash
# Builds the program at the root of the repository, ready for install-macos.sh.
#
# Usage: scripts/build-macos.sh
set -euo pipefail

cd "$(dirname "$0")/.."

CGO_ENABLED=0 go build -o the-front-buttons ./cmd/the-front-buttons
echo "Built ./the-front-buttons."
