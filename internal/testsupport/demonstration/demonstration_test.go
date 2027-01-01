package demonstration_test

import (
	"bytes"
	"image/gif"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/TheScottBot/the-front-buttons/internal/testsupport"
	"github.com/TheScottBot/the-front-buttons/internal/testsupport/demonstration"
)

// outputVariable names the file scripts/record-demo.sh wants the animation
// written to; any other run of the tests keeps none.
const outputVariable = "THE_FRONT_BUTTONS_DEMO_OUTPUT"

// committedPath is the README's animation, from this package's folder.
const committedPath = "../../../docs/images/the-front-buttons-demo.gif"

// The limits an animation in a README keeps to.
const (
	longestAnimation = 15 * time.Second
	largestAnimation = 3 << 20
	gifTick          = 10 * time.Millisecond
	// fewestBarSteps is how many pictures a held key shows at the least: as
	// it was, pressed, and its bar part way.
	fewestBarSteps = 5
)

// TestRecord_ShowsTheAppsKeysTheDashboardAndTheWayBack runs the daemon through the
// story, checks the deck showed it, and writes the animation.
func TestRecord_ShowsTheAppsKeysTheDashboardAndTheWayBack(t *testing.T) {
	t.Parallel()

	recording := demonstration.Record(t)
	moments := recording.Moments

	if want := []string{demonstration.HeldApplication}; !slices.Equal(recording.Launched, want) {
		t.Fatalf("want the hold to open the app once, and going back to open nothing, got %v", recording.Launched)
	}

	first, last := moments[0], moments[len(moments)-1]
	if changed := changedKeys(first, last); len(changed) != 0 {
		t.Errorf("want the story to end on the page it began on, but keys %v differ", changed)
	}

	assertHeldThenChanged(t, moments)

	output := os.Getenv(outputVariable)
	if output == "" {
		output = filepath.Join(t.TempDir(), "demonstration.gif")
	}

	writeError := demonstration.Write(output, moments)
	if writeError != nil {
		t.Fatal(writeError)
	}

	assertShortSmallAndRepeats(t, output)
}

// assertHeldThenChanged wants two holds, each with its bar filling before the
// whole deck changes and then comes back: the app's key, to the app's keys, and
// the page marker, to the page dashboard, which keeps the marker top left.
func assertHeldThenChanged(t *testing.T, moments []demonstration.Moment) {
	t.Helper()

	main := moments[0]
	opened := openedByHolding(moments)

	if want := []int{demonstration.HeldKey, demonstration.MarkerKey}; !slices.Equal(opened.keys, want) {
		t.Fatalf("want the deck changed by holding keys %v in turn, got %v", want, opened.keys)
	}

	markerKept := func(moment demonstration.Moment) bool {
		return !slices.Contains(changedKeys(main, moment), demonstration.MarkerKey)
	}

	if markerKept(opened.last[0]) {
		t.Error("want the app's icon top left on the app's keys, got the page marker")
	}

	if !markerKept(opened.last[1]) {
		t.Error("want the page marker top left on the dashboard")
	}
}

// openings are the keys whose holds changed the whole deck, and what it last
// showed each time before coming back.
type openings struct {
	keys []int
	last []demonstration.Moment
}

func openedByHolding(moments []demonstration.Moment) openings {
	opened := openings{keys: nil, last: nil}
	pictures := map[string]bool{}
	heldKey, away := -1, false

	for _, moment := range moments {
		changed := changedKeys(moments[0], moment)

		switch {
		case len(changed) == 0:
			pictures, away = map[string]bool{}, false
		case len(changed) == 1:
			heldKey, away = changed[0], false
			pictures[string(moment.Keys[heldKey].Pix)] = true
		case away:
			opened.last[len(opened.last)-1] = moment
		case len(pictures) >= fewestBarSteps:
			opened.keys, opened.last = append(opened.keys, heldKey), append(opened.last, moment)
			pictures, away = map[string]bool{}, true
		}
	}

	return opened
}

// changedKeys are the keys that look different in two moments.
func changedKeys(before demonstration.Moment, after demonstration.Moment) []int {
	var changed []int

	for key := range before.Keys {
		if !testsupport.SameImage(before.Keys[key], after.Keys[key]) {
			changed = append(changed, key)
		}
	}

	return changed
}

// TestCommittedAnimation_IsShortSmallAndRepeats checks the file the README
// shows.
func TestCommittedAnimation_IsShortSmallAndRepeats(t *testing.T) {
	t.Parallel()

	assertShortSmallAndRepeats(t, filepath.FromSlash(committedPath))
}

func assertShortSmallAndRepeats(t *testing.T, path string) {
	t.Helper()

	content, readError := os.ReadFile(path) //nolint:gosec // the committed file, or the one just written
	if readError != nil {
		t.Fatal(readError)
	}

	if len(content) > largestAnimation {
		t.Errorf("want at most %d bytes, got %d", largestAnimation, len(content))
	}

	animation, decodeError := gif.DecodeAll(bytes.NewReader(content))
	if decodeError != nil {
		t.Fatal(decodeError)
	}

	var lasts time.Duration
	for _, delay := range animation.Delay {
		lasts += time.Duration(delay) * gifTick
	}

	if lasts > longestAnimation {
		t.Errorf("want at most %v, got %v", longestAnimation, lasts)
	}

	if animation.LoopCount != 0 {
		t.Errorf("want it to repeat without end, got a loop count of %d", animation.LoopCount)
	}
}
