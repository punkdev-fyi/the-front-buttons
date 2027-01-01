//nolint:testpackage // reaches the unexported adapters
package systemadapter

import (
	"os"
	"testing"
)

// actingVariable lets the tests that change the desktop run. They
// are off by default because they activate and quit applications, post keys,
// write the clipboard and raise windows; they run one at a time.
const actingVariable = "THE_FRONT_BUTTONS_ACTING"

// actingAllowed skips a test that changes the desktop (activates, quits,
// posts keys, writes the clipboard, raises a window) unless
// THE_FRONT_BUTTONS_ACTING is set; those run one at a time.
func actingAllowed(t *testing.T) {
	t.Helper()

	if os.Getenv(actingVariable) == "" {
		t.Skipf("set %s=1 to run tests that change the desktop", actingVariable)
	}
}

// TestActingAllowed_SkipsWithoutTheVariable_AndRunsWithIt sets the variable,
// so it cannot run in parallel with other tests.
//
//nolint:paralleltest // t.Setenv cannot be used in a parallel test
func TestActingAllowed_SkipsWithoutTheVariable_AndRunsWithIt(t *testing.T) {
	for _, example := range []struct {
		value    string
		skipping bool
	}{
		{value: "", skipping: true},
		{value: "1", skipping: false},
	} {
		t.Setenv(actingVariable, example.value)

		reachedPastTheGuard := false

		var inner *testing.T

		t.Run("acting="+example.value, func(t *testing.T) {
			inner = t

			actingAllowed(t)

			reachedPastTheGuard = true
		})

		if inner.Skipped() != example.skipping || reachedPastTheGuard == example.skipping {
			t.Errorf("%s=%q: want skipped %v, got skipped %v and reached past the guard %v",
				actingVariable, example.value, example.skipping, inner.Skipped(), reachedPastTheGuard)
		}
	}
}
