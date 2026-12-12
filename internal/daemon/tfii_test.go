package daemon_test

import (
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/TheScottBot/the-front-buttons/internal/bricks/tfii"
	"github.com/TheScottBot/the-front-buttons/internal/config"
	"github.com/TheScottBot/the-front-buttons/internal/layout"
	"github.com/TheScottBot/the-front-buttons/internal/testsupport"
)

// tfiiSearchPage is one page with a tfii search key top left.
func tfiiSearchPage() config.Configuration {
	return config.Configuration{
		SchemaVersion:        config.CurrentSchemaVersion,
		WorldClocks:          nil,
		PlatformBridge:       "",
		NavigationBackground: "",
		Pages: []config.Page{{Name: firstPageName, Application: "", Keys: []config.Key{{
			Position:   layout.Position{Row: 0, Column: 0},
			Kind:       tfii.SearchKindName,
			Parameters: &tfii.Parameters{Label: "", Icon: "", Background: "", IconFile: ""},
			Preset:     nil,
		}}}},
	}
}

// TestDaemon_ShowsAndLogsAFailedSummon_WhenNothingAnswersTheTfiiLink: with
// tfii not installed nothing answers its link; the key is redrawn in error,
// and the failure is logged and counted by its kind and reason category,
// never silently. A later press, with the link answered, opens it.
func TestDaemon_ShowsAndLogsAFailedSummon_WhenNothingAnswersTheTfiiLink(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		running := startHarness(t)
		running.configurations <- tfiiSearchPage()

		device := testsupport.NewDeckDeviceTestDouble(xlModel(t))
		running.watcher.Attach("deck-a", device)
		time.Sleep(settle)
		synctest.Wait()

		running.launches.FailNext()

		drawnBefore := device.DrawnKeys()[0]

		tap(device, 0)

		if drawnAfter := device.DrawnKeys()[0]; drawnAfter != drawnBefore+3 {
			t.Fatalf("want the key redrawn pressed, in error, and let go, drawn %d then %d", drawnBefore, drawnAfter)
		}

		logs := running.logs.String()
		if !strings.Contains(logs, `"kind":"tfii_search"`) || !strings.Contains(logs, `"reason":"open_failed"`) {
			t.Fatalf("want the failed summon logged by kind and reason, got:\n%s", logs)
		}

		if count := running.counters.Snapshot()["brick_errors.tfii_search.open_failed"]; count != 1 {
			t.Fatalf("want the failed summon counted once, got %d", count)
		}

		tap(device, 0)

		if launched := running.launches.Launched(); !slices.Equal(launched, []string{"tfii://summon"}) {
			t.Fatalf("want the second press to open tfii://summon alone, got %v", launched)
		}

		running.stop(t)
	})
}
