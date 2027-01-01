#!/usr/bin/env bash
# Makes the README's demonstration: the daemon itself, run against a deck that is
# not there, with invented applications, repositories, badges and music, and a deck
# drawn round the keys it sends. Nothing is read from the screen, from an installed
# copy or from a configuration file of anyone's.
#
# Usage: scripts/record-demo.sh [FILE]
#   FILE is the GIF to write, docs/images/the-front-buttons-demo.gif if left out.
set -euo pipefail

started_in="$PWD"
cd "$(dirname "$0")/.."

output="${1:-$PWD/docs/images/the-front-buttons-demo.gif}"
case "$output" in
  /*) ;;
  *) output="$started_in/$output" ;;
esac

working="$(mktemp -d)"
trap 'rm -rf "$working"' EXIT

THE_FRONT_BUTTONS_DEMO_OUTPUT="$working/demo.gif" \
  go test -count=1 -run '^TestRecord_' ./internal/testsupport/demonstration/

if [ ! -s "$working/demo.gif" ]; then
  echo "record-demo: nothing was written" >&2
  exit 1
fi

mkdir -p "$(dirname "$output")"
mv "$working/demo.gif" "$output"
echo "record-demo: made $output"
