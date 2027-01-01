#!/bin/sh
# Every check, then the builds. The hooks run this on a copy, and CI runs it too.
#     ./build.sh [full]
# full runs every test, under the race detector. Without it, two packages are left out: their tests
# compare the running applications and icons of a live desktop, which can change part way through,
# and a commit must not be refused by chance. TESTING.md lists the checks that only CI runs.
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

go build ./...
go vet ./...
# Without cgo every system adapter has a second version, and Windows has its own.
CGO_ENABLED=0 GOOS=darwin go vet ./...
CGO_ENABLED=0 GOOS=windows go vet ./...

# The repository checks are among the tests: prose, operating system use and the README's first line.
if [ "${1:-}" = full ]; then
    go test -race -count=1 ./...
else
    packages=$(go list ./... | grep -v -e '/internal/platform/objcbridge$' -e '/internal/platform/systemadapter$')
    # shellcheck disable=SC2086 # one argument for each package
    go test -count=1 $packages
fi

# golangci-lint ignores an unknown setting rather than refusing it, so a misspelt key would
# silently switch a rule off; verify the file first.
go tool -modfile=tools/go.mod golangci-lint config verify
go tool -modfile=tools/go.mod golangci-lint run ./...
scripts/check-duplicate-code.sh
# The editor's script is generated from TypeScript; this fails if the served file has drifted.
scripts/check-editor-script.sh
echo "build.sh: every check passed"
