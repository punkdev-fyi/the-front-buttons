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

// TestRecord_ShowsTheHoldTheAppsKeysAndTheWayBack runs the daemon through the
// story, checks the deck showed it, and writes the animation.
func TestRecord_ShowsTheHoldTheAppsKeysAndTheWayBack(t *testing.T) {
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

// assertHeldThenChanged wants the held key alone to change, its bar filling,
// and then the whole deck.
func assertHeldThenChanged(t *testing.T, moments []demonstration.Moment) {
	t.Helper()

	held := map[string]bool{}
	deckChanged := false

	for _, moment := range moments {
		changed := changedKeys(moments[0], moment)

		switch {
		case len(changed) == 0:
		case slices.Equal(changed, []int{demonstration.HeldKey}):
			held[string(moment.Keys[demonstration.HeldKey].Pix)] = true
		case len(held) >= fewestBarSteps:
			deckChanged = true
		}
	}

	if !deckChanged {
		t.Errorf("want the held key drawn with its bar filling, then the app's keys; got %d pictures of the key", len(held))
	}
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
