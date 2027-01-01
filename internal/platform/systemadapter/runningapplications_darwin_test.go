package systemadapter_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestNoAdapter_ListsApplicationsThroughTheWorkspace: NSWorkspace's
// runningApplications stays as it was at its first call in a process with no
// main run loop, as the daemon is, so no adapter or helper may list running
// applications through it.
func TestNoAdapter_ListsApplicationsThroughTheWorkspace(t *testing.T) {
	t.Parallel()

	sources, globError := filepath.Glob("*.go")
	if globError != nil {
		t.Fatal(globError)
	}

	helpers, helperError := filepath.Glob("../objcbridge/*.go")
	if helperError != nil {
		t.Fatal(helperError)
	}

	for _, source := range append(sources, helpers...) {
		if strings.HasSuffix(source, "_test.go") {
			continue
		}

		content, readError := os.ReadFile(source) //nolint:gosec // the package's own files
		if readError != nil {
			t.Fatal(readError)
		}

		for _, frozen := range []string{"sharedWorkspace] runningApplications]", `"runningApplications"`} {
			if strings.Contains(string(content), frozen) {
				t.Errorf("%s lists running applications through NSWorkspace (%s)", source, frozen)
			}
		}
	}
}
