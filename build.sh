#!/bin/sh
# Every check, then the builds. The hooks run this on a copy, and CI runs it too.
#     ./build.sh [full]
# full runs the tests under the race detector. TESTING.md lists the checks that only CI runs.
set -eu
cd "$(dirname "$0")"

# A Git program started from the desktop may not have the shell's PATH.
if ! command -v go >/dev/null 2>&1; then
    PATH="$PATH:/opt/homebrew/bin:/usr/local/go/bin:/usr/local/bin"
    export PATH
    command -v go >/dev/null 2>&1 || { echo "Go is not installed, or not on PATH" >&2; exit 1; }
fi

for script in build.sh .githooks/*.sh .githooks/commit-msg .githooks/pre-commit .githooks/pre-push .githooks/tests/*.sh; do
    sh -n "$script"
done
for script in scripts/*.sh; do
    bash -n "$script"
done

# The project holds no C and builds without a C compiler (docs/SPECIFICATION_SYSTEM.md, section 1).
CGO_ENABLED=0
export CGO_ENABLED

go build ./...
# Each system has its own adapters, so both are checked from either.
GOOS=darwin go vet ./...
GOOS=windows go vet ./...

# The repository checks are among the tests: prose, operating system use and the README's first line.
if [ "${1:-}" = full ]; then
    # On Windows the race detector itself needs cgo; on macOS it does not.
    race_cgo=0
    if [ "$(go env GOOS)" = windows ]; then race_cgo=1; fi
    CGO_ENABLED=$race_cgo go test -race -count=1 ./...
else
    go test -count=1 ./...
fi

# golangci-lint ignores an unknown setting rather than refusing it, so a misspelt key would
# silently switch a rule off; verify the file first.
go tool -modfile=tools/go.mod golangci-lint config verify
go tool -modfile=tools/go.mod golangci-lint run ./...
scripts/check-duplicate-code.sh
# The editor's script is generated from TypeScript; this fails if the served file has drifted.
scripts/check-editor-script.sh
echo "build.sh: every check passed"
