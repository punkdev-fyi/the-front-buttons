package main

import (
	"bytes"
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/TheScottBot/the-front-buttons/internal/config"
	"github.com/TheScottBot/the-front-buttons/internal/daemon"
	"github.com/TheScottBot/the-front-buttons/internal/diagnostics"
	"github.com/TheScottBot/the-front-buttons/internal/githubactions"
	"github.com/TheScottBot/the-front-buttons/internal/platform"
	"github.com/TheScottBot/the-front-buttons/internal/platform/systemadapter"
	"github.com/TheScottBot/the-front-buttons/internal/testsupport"
)

const leakCheckToken = "github_pat_MUST_NEVER_BE_LOGGED_0123456789" //nolint:gosec // made up, to catch a leak

// lockedLog is a log destination safe to read while the daemon writes. It
// broadcasts on written after each write, so a test can wait for a line.
type lockedLog struct {
	mutex   sync.Mutex
	buffer  bytes.Buffer
	written *sync.Cond
}

func newLockedLog() *lockedLog {
	log := &lockedLog{mutex: sync.Mutex{}, buffer: bytes.Buffer{}, written: nil}
	log.written = sync.NewCond(&log.mutex)

	return log
}

func (log *lockedLog) Write(content []byte) (int, error) {
	log.mutex.Lock()
	defer log.mutex.Unlock()
	defer log.written.Broadcast()

	return log.buffer.Write(content) //nolint:wrapcheck // a bytes.Buffer write cannot fail
}

func (log *lockedLog) String() string {
	log.mutex.Lock()
	defer log.mutex.Unlock()

	return log.buffer.String()
}

// TestComposition_NeverLogsTheToken runs the real composition, the real
// pipeline_status brick and the real GitHub client, against a fake GitHub that
// refuses the token, and checks every log line (specification TE8).
func TestComposition_NeverLogsTheToken(t *testing.T) {
	t.Parallel()

	fakeGitHub := httptest.NewTLSServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		writer.WriteHeader(http.StatusUnauthorized)
	}))
	t.Cleanup(fakeGitHub.Close)

	built := testCore(t)

	credentials := testsupport.NewCredentialStoreTestDouble()

	writeError := credentials.WriteCredential("github-work", leakCheckToken)
	if writeError != nil {
		t.Fatal(writeError)
	}

	// The fake GitHub stands in for an Enterprise host the token is bound to.
	bindError := platform.BindCredentialHost(credentials, "github-work", strings.TrimPrefix(fakeGitHub.URL, "https://"))
	if bindError != nil {
		t.Fatal(bindError)
	}

	logs := newLockedLog()
	logger := slog.New(slog.NewJSONHandler(logs, &slog.HandlerOptions{
		AddSource: false, Level: slog.LevelDebug, ReplaceAttr: nil,
	}))
	counters := diagnostics.NewCounters()

	configurations := make(chan config.Configuration, 1)
	configurations <- pipelineConfiguration(t, built, fakeGitHub.URL)

	runContext, cancel := context.WithCancel(t.Context())
	done := make(chan error, 1)

	go func() {
		done <- daemon.New(daemonOptions(built, logger, counters, credentials,
			githubactions.NewClient(fakeGitHub.Client(), credentials, counters),
			testsupport.NewDeckWatcherTestDouble(), func() string { return "http://127.0.0.1:1/" },
			systemadapter.NewKeyPresser(runContext, func() {}), nil)).Run(runContext, configurations)
	}()

	// The wait also ends on the token, so a leak that changes the reason is
	// still reported as a leak.
	waitForLog(logs, `"reason":"unauthorised"`, leakCheckToken, "MUST_NEVER")
	cancel()

	runError := <-done
	if runError != nil {
		t.Fatal(runError)
	}

	// The leak is checked first, so a leak is always reported as one.
	logged := logs.String()
	if strings.Contains(logged, leakCheckToken) || strings.Contains(logged, "MUST_NEVER") {
		t.Fatalf("the token appeared in the log:\n%s", logged)
	}

	if !strings.Contains(logged, `"reason":"unauthorised"`) {
		t.Fatalf("want the refused token reported by reason, got:\n%s", logged)
	}
}

// testCore is the core start builds.
func testCore(t *testing.T) core {
	t.Helper()

	parts, catalogueError := buildCatalogue()
	if catalogueError != nil {
		t.Fatal(catalogueError)
	}

	built, buildError := buildCore(parts)
	if buildError != nil {
		t.Fatal(buildError)
	}

	return built
}

// waitForLog waits, write by write, until a log holds any of some texts.
func waitForLog(logs *lockedLog, wanted ...string) {
	logs.mutex.Lock()
	defer logs.mutex.Unlock()

	for !slices.ContainsFunc(wanted, func(text string) bool { return strings.Contains(logs.buffer.String(), text) }) {
		logs.written.Wait()
	}
}

// pipelineConfiguration is one pipeline_status key pointed at the fake GitHub.
func pipelineConfiguration(t *testing.T, built core, apiBaseURL string) config.Configuration {
	t.Helper()

	decoder := config.NewDecoder(built.registry, built.presetTable, built.grid)

	configuration, decodeError := decoder.Decode([]byte(`schema_version: 1
pages:
  - name: Work
    keys:
      - row: 0
        column: 0
        kind: pipeline_status
        parameters:
          repository: octo-org/hello-world
          workflow: ci.yml
          branch: main
          credential: github-work
          api_base_url: ` + apiBaseURL + `
`))
	if decodeError != nil {
		t.Fatal(decodeError)
	}

	return configuration
}

// brokenStandardError fails every write, as standard error does in a Windows
// build with no console started by its logon task.
type brokenStandardError struct{}

func (brokenStandardError) Write([]byte) (int, error) { return 0, os.ErrInvalid }

// TestLog_ReachesTheFile_WhenStandardErrorFails: the log file is the only log a
// daemon with no console has, so a failing standard error must not stop it.
func TestLog_ReachesTheFile_WhenStandardErrorFails(t *testing.T) {
	t.Parallel()

	var file bytes.Buffer

	logger := slog.New(slog.NewJSONHandler(logDestination(&file, brokenStandardError{}, true), nil))
	logger.InfoContext(t.Context(), "written")

	if !strings.Contains(file.String(), `"msg":"written"`) {
		t.Fatalf("want the line in the file, got %q", file.String())
	}
}

// TestLog_GoesToStandardErrorOnlyFromATerminal: the login agent keeps what the
// daemon writes to standard error, so a second copy of the log would pile up
// there; only a person watching a terminal sees one.
func TestLog_GoesToStandardErrorOnlyFromATerminal(t *testing.T) {
	t.Parallel()

	for _, fromTerminal := range []bool{true, false} {
		var file, standardError bytes.Buffer

		logger := slog.New(slog.NewJSONHandler(logDestination(&file, &standardError, fromTerminal), nil))
		logger.InfoContext(t.Context(), "written")

		if file.Len() == 0 || (standardError.Len() > 0) != fromTerminal {
			t.Errorf("from a terminal %t: want the file written and standard error only then, got %q and %q",
				fromTerminal, file.String(), standardError.String())
		}
	}
}

// TestIsTerminal_IsFalseForAFileOrAClosedOne: launchd gives the daemon a file,
// and a Windows build with no console nothing at all.
func TestIsTerminal_IsFalseForAFileOrAClosedOne(t *testing.T) {
	t.Parallel()

	file, createError := os.Create(filepath.Join(t.TempDir(), launchdLogName))
	if createError != nil {
		t.Fatal(createError)
	}

	if isTerminal(file) {
		t.Error("want a file not taken for a terminal")
	}

	closeError := file.Close()
	if closeError != nil {
		t.Fatal(closeError)
	}

	if isTerminal(file) {
		t.Error("want a closed file not taken for a terminal")
	}
}

// TestTidyCrashLog_EmptiesALargeOneAndKeepsItPrivate: what launchd keeps of
// standard error is for a crash alone. One over the limit is emptied as the
// daemon starts, a small one is kept, and either becomes the person's alone.
func TestTidyCrashLog_EmptiesALargeOneAndKeepsItPrivate(t *testing.T) {
	t.Parallel()

	// What a private file's mode reads as differs by system.
	privatePath := filepath.Join(t.TempDir(), "private")

	privateError := os.WriteFile(privatePath, nil, 0o600)
	if privateError != nil {
		t.Fatal(privateError)
	}

	private, privateError := os.Stat(privatePath)
	if privateError != nil {
		t.Fatal(privateError)
	}

	for size, wantSize := range map[int]int64{logFileBytes: logFileBytes, logFileBytes + 1: 0} {
		path := filepath.Join(t.TempDir(), launchdLogName)

		writeError := os.WriteFile(path, make([]byte, size), 0o644) //nolint:gosec // as launchd makes it
		if writeError != nil {
			t.Fatal(writeError)
		}

		tidyError := tidyCrashLog(path)
		found, statError := os.Stat(path)

		if tidyError != nil || statError != nil || found.Size() != wantSize {
			t.Errorf("%d bytes: want %d left, got %v (%v, %v)", size, wantSize, found, tidyError, statError)

			continue
		}

		if found.Mode() != private.Mode() {
			t.Errorf("want it private, %v, got %v", private.Mode(), found.Mode())
		}
	}

	missingError := tidyCrashLog(filepath.Join(t.TempDir(), launchdLogName))
	if missingError != nil {
		t.Errorf("none there: want nothing done, got %v", missingError)
	}
}
