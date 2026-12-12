package daemon_test

import (
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/TheScottBot/the-front-buttons/internal/render"
	"github.com/TheScottBot/the-front-buttons/internal/testsupport"
)

// jpegTolerance is the largest mean squared grey difference two renders of the
// same key may show after the deck's JPEG; any other picture is far beyond it.
const jpegTolerance = 40.0

// independentSummonLink is the one link a search key opens.
const independentSummonLink = "tfii://summon"

// TestDaemonIndependent_TfiiKeyShowsItsIcon_ThenErrorThenItsIconAgain: the key
// shows tfii's icon; a failed summon redraws it in error with open_failed; the
// next press, answered, opens the link and the key shows the icon again rather
// than staying in error. Each failure is logged and counted, a success is not.
func TestDaemonIndependent_TfiiKeyShowsItsIcon_ThenErrorThenItsIconAgain(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		running := startHarness(t)
		running.configurations <- tfiiSearchPage()

		device := testsupport.NewDeckDeviceTestDouble(xlModel(t))
		running.watcher.Attach("deck-a", device)
		time.Sleep(settle)
		synctest.Wait()

		iconKey := running.renderer.Render(render.Appearance{Icon: render.TfiiIconName})
		errorKey := running.renderer.Render(render.Appearance{Icon: render.TfiiIconName, ErrorReason: "open_failed"})

		if gap := distance(iconKey, errorKey); gap < 4*jpegTolerance {
			t.Fatalf("want the icon and the error told apart, distance only %.1f", gap)
		}

		if gap := distance(drawnImage(t, device, 0), iconKey); gap > jpegTolerance {
			t.Fatalf("want the key drawn with tfii's icon at first, distance %.1f", gap)
		}

		running.launches.FailNext()
		tap(device, 0)

		if gap := distance(drawnImage(t, device, 0), errorKey); gap > jpegTolerance {
			t.Fatalf("want the key drawn in error after a failed summon, distance %.1f", gap)
		}

		running.launches.FailNext()
		tap(device, 0)

		if count := running.counters.Snapshot()["brick_errors.tfii_search.open_failed"]; count != 2 {
			t.Fatalf("want each failed summon counted, got %d", count)
		}

		if logged := strings.Count(running.logs.String(), `"reason":"open_failed"`); logged < 2 {
			t.Fatalf("want each failed summon logged, got %d in:\n%s", logged, running.logs.String())
		}

		tap(device, 0)
		tap(device, 0)

		answered := []string{independentSummonLink, independentSummonLink}
		if launched := running.launches.Launched(); !slices.Equal(launched, answered) {
			t.Fatalf("want the two answered presses to open the summon link, got %v", launched)
		}

		if gap := distance(drawnImage(t, device, 0), iconKey); gap > jpegTolerance {
			t.Fatalf("want the icon back once a summon succeeds, distance %.1f", gap)
		}

		if count := running.counters.Snapshot()["brick_errors.tfii_search.open_failed"]; count != 2 {
			t.Fatalf("want successes left uncounted as failures, got %d", count)
		}

		running.stop(t)
	})
}
