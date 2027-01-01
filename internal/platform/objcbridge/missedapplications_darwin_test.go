package objcbridge_test

import (
	"slices"
	"testing"

	"github.com/ebitengine/purego/objc"

	"github.com/TheScottBot/the-front-buttons/internal/platform/objcbridge"
)

// TestApplicationsOf_KeepsAnApplication_MacOSFirstGivesNilFor: macOS answers
// nil now and then for an application that is running, so one nil does not
// leave it out, its place in the order is kept, and a process that is no
// application stays out.
func TestApplicationsOf_KeepsAnApplication_MacOSFirstGivesNilFor(t *testing.T) {
	t.Parallel()

	const missedOnce = 20

	applications := map[int32]objc.ID{10: 1, missedOnce: 2, 40: 4}
	asked := map[int32]int{}

	found := objcbridge.ApplicationsOf([]int32{10, missedOnce, 30, 40}, func(processID int32) objc.ID {
		asked[processID]++

		if processID == missedOnce && asked[processID] == 1 {
			return 0
		}

		return applications[processID]
	})

	if want := []objc.ID{1, 2, 4}; !slices.Equal(found, want) {
		t.Errorf("want %v, got %v", want, found)
	}
}

// TestApplicationsForBundleID_FindsTheDock_WhenMacOSGivesNoneForIt: the
// lookup by bundle identifier has the same gaps, so none is checked against
// every running application.
func TestApplicationsForBundleID_FindsTheDock_WhenMacOSGivesNoneForIt(t *testing.T) {
	t.Parallel()

	giveNone := func(string) []objc.ID { return nil }

	objcbridge.WithAutoreleasePool(func() {
		found := describeApplications(objcbridge.ApplicationsForBundleID(dockBundleID, giveNone))
		if len(found) != 1 || found[0].bundleID != dockBundleID {
			t.Errorf("want the one Dock, got %v", found)
		}
	})
}
