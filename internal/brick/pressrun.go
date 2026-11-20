package brick

import (
	"sync"
	"time"

	"github.com/TheScottBot/the-front-buttons/internal/render"
)

// The timings of a run of quick presses, such as the triple press that quits
// an application: each press comes within PressGap of the one before, as
// quick taps on a key do, and once the run is complete the key keeps quiet
// until it has gone QuietAfterRun without a press, so the presses of an
// overeager hand after the last never act again.
const (
	PressGap      = 500 * time.Millisecond
	QuietAfterRun = 1500 * time.Millisecond
)

// PressRun counts a key's quick presses towards an action taken on the last
// of them. It is safe for presses from more than one goroutine.
type PressRun struct {
	of int

	mutex     sync.Mutex
	presses   int
	lastPress time.Time
	quiet     bool
}

// NewPressRun counts runs of presses that end on the press numbered of.
func NewPressRun(of int) *PressRun {
	return &PressRun{of: of, mutex: sync.Mutex{}, presses: 0, lastPress: time.Time{}, quiet: false}
}

// Count notes a press at now and returns its place in the run of quick
// presses: 1 for the first, the run's length for the last, which completes
// the run, or 0 for a press while the key keeps quiet after a run, which
// starts the quiet again.
func (run *PressRun) Count(now time.Time) int {
	run.mutex.Lock()
	defer run.mutex.Unlock()

	since := now.Sub(run.lastPress)
	run.lastPress = now

	if run.quiet && since < QuietAfterRun {
		return 0
	}

	run.quiet = false

	if run.presses > 0 && since <= PressGap {
		run.presses++
	} else {
		run.presses = 1
	}

	if run.presses == run.of {
		run.presses, run.quiet = 0, true

		return run.of
	}

	return run.presses
}

// PressCount says how many presses of the run have been made and until when
// the next is awaited: none before a press, once the gap has passed, or after
// the run completes.
func (run *PressRun) PressCount(now time.Time) (render.PressCount, time.Time) {
	run.mutex.Lock()
	defer run.mutex.Unlock()

	until := run.lastPress.Add(PressGap)
	if run.presses == 0 || !now.Before(until) {
		return render.PressCount{Done: 0, Of: run.of}, time.Time{}
	}

	return render.PressCount{Done: run.presses, Of: run.of}, until
}

// Forget drops a run in progress, as when the key stops counting.
func (run *PressRun) Forget() {
	run.mutex.Lock()
	defer run.mutex.Unlock()

	run.presses = 0
}
