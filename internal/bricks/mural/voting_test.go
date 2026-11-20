package mural_test

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/TheScottBot/the-front-buttons/internal/brick"
	"github.com/TheScottBot/the-front-buttons/internal/bricks/mural"
	"github.com/TheScottBot/the-front-buttons/internal/murals"
	"github.com/TheScottBot/the-front-buttons/internal/render"
)

// openerFake records the addresses a key opens.
type openerFake struct {
	mutex  sync.Mutex
	opened []string
}

func (opener *openerFake) OpenURL(_ context.Context, address string) error {
	opener.mutex.Lock()
	defer opener.mutex.Unlock()

	opener.opened = append(opener.opened, address)

	return nil
}

func (opener *openerFake) addresses() []string {
	opener.mutex.Lock()
	defer opener.mutex.Unlock()

	return append([]string(nil), opener.opened...)
}

// votingKey is a voting key as the daemon uses it.
type votingKey interface {
	brick.LiveSource
	brick.LivePressable
	brick.LiveDrawn
	brick.DefaultLabelled
	brick.PressCounter
}

// votingKeys builds voting keys for the board over the fake, from one
// registry, as the daemon does, so they share what they know of the session.
func votingKeys(t *testing.T, fake murals.Board, parameters ...*mural.VotingParameters) []votingKey {
	t.Helper()

	return votingKeysOpening(t, fake, &openerFake{mutex: sync.Mutex{}, opened: nil}, parameters...)
}

// votingKeysOpening is votingKeys whose keys open links through opener.
func votingKeysOpening(
	t *testing.T, fake murals.Board, opener *openerFake, parameters ...*mural.VotingParameters,
) []votingKey {
	t.Helper()

	registry := brick.NewRegistry()

	registerError := mural.Register(registry)
	if registerError != nil {
		t.Fatal(registerError)
	}

	kind, _ := registry.Kind(mural.VotingKindName)
	keys := make([]votingKey, 0, len(parameters))

	for _, each := range parameters {
		constructed, constructError := kind.Construct(each, brick.Ports{MuralBoard: fake, URLOpener: opener})
		if constructError != nil {
			t.Fatal(constructError)
		}

		key, _ := constructed.(votingKey)
		if key == nil {
			t.Fatal("want the voting key live, pressed with its state, drawn, labelled and counting presses")
		}

		keys = append(keys, key)
	}

	return keys
}

// votingParameters is a voting key's parameters for the board.
func votingParameters(title string, votes int, anyoneCanEnd bool) *mural.VotingParameters {
	return &mural.VotingParameters{
		Appearance: noAppearance(), Link: boardLink, Title: title, Votes: votes, AnyoneCanEnd: anyoneCanEnd,
	}
}

// TestVoting_PressStartsThenEnds: the first press starts a session with the
// key's title and votes, Vote and three if left out; the next tallies it and
// ends it; and once a quick triple press has cleared it and the key has kept
// quiet, the next press starts another.
func TestVoting_PressStartsThenEnds(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		fake := newBoardFake(nil, false)
		keys := votingKeys(t, fake, votingParameters("", 0, false), votingParameters("Ideas", 5, true))
		collected := watchKey(t, keys[0])

		synctest.Wait()
		pressThenSettle(t, keys[0], collected)
		pressThenSettle(t, keys[0], collected)
		clearEndedVote(t, keys[1], collected)
		pressThenSettle(t, keys[1], collected)

		want := []string{
			"vote " + boardID + ` "Vote" votes=3 anyone=false`,
			"tally " + boardID + " session-1",
			"end vote " + boardID,
			"vote " + boardID + ` "Ideas" votes=5 anyone=true`,
		}

		var made []string

		for _, call := range fake.recorded() {
			if !strings.HasPrefix(call, "tally ") || len(made) == 1 {
				made = append(made, call)
			}
		}

		if fmt.Sprint(made) != fmt.Sprint(want) {
			t.Errorf("want %v, got %v", want, fake.recorded())
		}
	})
}

// clearEndedVote clears an ended session with a quick triple press, then
// waits out the quiet that follows.
func clearEndedVote(t *testing.T, key votingKey, collected *published) {
	t.Helper()

	time.Sleep(time.Second)

	for range 3 {
		pressThenSettle(t, key, collected)
	}

	time.Sleep(2 * time.Second)
}

// TestVoting_ShowsTheVotesThenTheTopCount: while the session runs the key
// shows the votes cast, read again in time to see new ones; once it ends it
// shows the most any one widget has; and with no session it shows nothing.
func TestVoting_ShowsTheVotesThenTheTopCount(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		fake := newBoardFake(nil, false)
		key := votingKeys(t, fake, votingParameters("", 0, false))[0]
		collected := &published{mutex: sync.Mutex{}, states: nil}

		watchContext, cancel := context.WithCancel(t.Context())
		defer cancel()

		go key.Watch(watchContext, collected.add)

		synctest.Wait()

		if state := collected.last(); state.Text != "" || state.Playing {
			t.Errorf("before a session: want nothing shown, got %+v", state)
		}

		fake.setTally(murals.VotingTally{Total: 1, Top: 1, TopWidget: ""})

		pressThenSettle(t, key, collected)

		if state := collected.last(); state.Text != "1 vote" || !state.Playing {
			t.Errorf("open: want 1 vote, running, got %+v", state)
		}

		fake.setTally(murals.VotingTally{Total: 7, Top: 4, TopWidget: ""})
		time.Sleep(time.Minute)
		synctest.Wait()

		if state := collected.last(); state.Text != "7 votes" {
			t.Errorf("open later: want 7 votes, got %+v", state)
		}

		pressThenSettle(t, key, collected)

		if state := collected.last(); state.Text != "Top 4" || state.Playing || state.ErrorReason != "" {
			t.Errorf("ended: want Top 4 from the tally taken before ending, got %+v", state)
		}

		time.Sleep(time.Hour)
		synctest.Wait()

		requireTalliedThenEnded(t, fake)
	})
}

// pressThenSettle presses a key with the state last shown, and waits for
// what the press sets off to settle.
func pressThenSettle(t *testing.T, key brick.LivePressable, collected *published) {
	t.Helper()

	pressError := key.PressWithState(t.Context(), collected.last())
	if pressError != nil {
		t.Fatal(pressError)
	}

	synctest.Wait()
}

// requireTalliedThenEnded fails unless the session was tallied just before
// it ended, and never read after.
func requireTalliedThenEnded(t *testing.T, fake *boardFake) {
	t.Helper()

	calls := fake.recorded()
	if len(calls) < 2 || calls[len(calls)-1] != "end vote "+boardID ||
		calls[len(calls)-2] != "tally "+boardID+" session-1" {
		t.Errorf("want the tally read just before ending and not after, got %v", calls)
	}
}

// TestVoting_SeesASessionEndedOnTheBoard: a session ended on the board, not
// with the key, gives no results, so the key shows Ended rather than the
// votes it last read, and once cleared the next press starts a new session
// rather than ending one.
func TestVoting_SeesASessionEndedOnTheBoard(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		fake := newBoardFake(nil, false)
		key := votingKeys(t, fake, votingParameters("", 0, false))[0]
		collected := watchKey(t, key)

		synctest.Wait()
		fake.setTally(murals.VotingTally{Total: 1, Top: 1, TopWidget: ""})
		pressThenSettle(t, key, collected)

		fake.mutex.Lock()
		fake.voteEnded = true
		fake.mutex.Unlock()

		time.Sleep(time.Minute)
		synctest.Wait()

		if state := collected.last(); state.Text != "Ended" || state.Playing || state.ErrorReason != "" {
			t.Errorf("want Ended once the board ended it, got %+v", state)
		}

		clearEndedVote(t, key, collected)
		pressThenSettle(t, key, collected)

		starts, ends := 0, 0

		for _, call := range fake.recorded() {
			switch call {
			case "vote " + boardID + ` "Vote" votes=3 anyone=false`:
				starts++
			case "end vote " + boardID:
				ends++
			}
		}

		if starts != 2 || ends != 0 {
			t.Errorf("want the next press to start a new session, not end one, got %v", fake.recorded())
		}
	})
}

// TestVoting_PressOnTheTopCountOpensTheTopItem: once a session has ended, a
// press opens the board at the item with the most votes, and the dots count
// towards clearing.
func TestVoting_PressOnTheTopCountOpensTheTopItem(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		fake := newBoardFake(nil, false)
		fake.setTally(murals.VotingTally{Total: 6, Top: 4, TopWidget: "w-1"})

		opener := &openerFake{mutex: sync.Mutex{}, opened: nil}
		key := votingKeysOpening(t, fake, opener, votingParameters("", 0, false))[0]
		collected := watchKey(t, key)

		synctest.Wait()
		pressThenSettle(t, key, collected)

		if count, _ := key.PressCount(time.Now()); count.Done != 0 {
			t.Errorf("while open: want no dots, got %+v", count)
		}

		pressThenSettle(t, key, collected)
		time.Sleep(time.Second)
		pressThenSettle(t, key, collected)

		want := "https://app.mural.co/t/team/m/team/1712345678901?wid=w-1"
		if opened := opener.addresses(); fmt.Sprint(opened) != fmt.Sprint([]string{want}) {
			t.Errorf("want the top item opened, got %v", opened)
		}

		if count, _ := key.PressCount(time.Now()); count.Done != 1 || count.Of != 3 {
			t.Errorf("want one dot of three, got %+v", count)
		}

		if state := collected.last(); state.Text != "Top 4" {
			t.Errorf("want Top 4 still shown, got %+v", state)
		}
	})
}

// TestVoting_TriplePressClearsBackToStart: three quick presses on the top
// count forget the session, so the key shows its own Start vote again; a
// press while it keeps quiet does nothing, and the next one after starts a
// new session.
func TestVoting_TriplePressClearsBackToStart(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		fake := newBoardFake(nil, false)
		fake.setTally(murals.VotingTally{Total: 2, Top: 2, TopWidget: "w-1"})

		opener := &openerFake{mutex: sync.Mutex{}, opened: nil}
		key := votingKeysOpening(t, fake, opener, votingParameters("", 0, false))[0]
		collected := watchKey(t, key)

		synctest.Wait()
		pressThenSettle(t, key, collected)
		pressThenSettle(t, key, collected)
		time.Sleep(time.Second)

		for range 3 {
			pressThenSettle(t, key, collected)
			time.Sleep(100 * time.Millisecond)
		}

		if state := collected.last(); state.Text != "" || state.Playing {
			t.Errorf("want the key back to its own Start vote, got %+v", state)
		}

		pressThenSettle(t, key, collected)

		if state := collected.last(); state.Text != "" || state.Playing {
			t.Errorf("a press while the key keeps quiet: want nothing started, got %+v", state)
		}

		time.Sleep(2 * time.Second)
		pressThenSettle(t, key, collected)

		starts := 0

		for _, call := range fake.recorded() {
			if call == "vote "+boardID+` "Vote" votes=3 anyone=false` {
				starts++
			}
		}

		if starts != 2 || len(opener.addresses()) != 1 {
			t.Errorf("want one link opened and a second session only after the quiet, got %v and %v",
				fake.recorded(), opener.addresses())
		}
	})
}

// TestVoting_EndsEvenWhenTheLastTallyFails: a tally that fails just before
// ending does not stop the session ending; the key then shows Ended.
func TestVoting_EndsEvenWhenTheLastTallyFails(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		fake := newBoardFake(nil, false)
		key := votingKeys(t, fake, votingParameters("", 0, false))[0]
		collected := watchKey(t, key)

		synctest.Wait()

		pressError := key.PressWithState(t.Context(), collected.last())
		if pressError != nil {
			t.Fatal(pressError)
		}

		synctest.Wait()

		fake.mutex.Lock()
		fake.voteEnded = true
		fake.mutex.Unlock()

		pressError = key.PressWithState(t.Context(), collected.last())
		if pressError != nil {
			t.Fatal(pressError)
		}

		synctest.Wait()

		if state := collected.last(); state.Text != "Ended" || state.ErrorReason != "" {
			t.Errorf("want Ended, got %+v", state)
		}
	})
}

// TestVoting_ShowsWhyItCannotRead: a tally Mural refuses shows why.
func TestVoting_ShowsWhyItCannotRead(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		fake := newBoardFake(nil, false)
		key := votingKeys(t, fake, votingParameters("", 0, false))[0]
		collected := &published{mutex: sync.Mutex{}, states: nil}

		watchContext, cancel := context.WithCancel(t.Context())
		defer cancel()

		go key.Watch(watchContext, collected.add)

		synctest.Wait()

		pressError := key.PressWithState(t.Context(), collected.last())
		if pressError != nil {
			t.Fatal(pressError)
		}

		fake.mutex.Lock()
		fake.failure = fmt.Errorf("wrapped: %w", murals.ErrNotConnected)
		fake.mutex.Unlock()

		time.Sleep(time.Minute)
		synctest.Wait()

		if state := collected.last(); state.ErrorReason != notConnected {
			t.Errorf("want not_connected, got %+v", state)
		}
	})
}

// TestVoting_AFailedStartLeavesNoSession: a start Mural refuses shows why and
// leaves the key ready to start again.
func TestVoting_AFailedStartLeavesNoSession(t *testing.T) {
	t.Parallel()

	fake := newBoardFake(fmt.Errorf("wrapped: %w", murals.ErrRefused), false)
	key := votingKeys(t, fake, votingParameters("", 0, false))[0]

	failure := key.PressWithState(t.Context(), nothingShown())
	if category := brick.ReasonCategoryOf(failure); category != refusedReason {
		t.Errorf("want refused, got %q", category)
	}

	fake.mutex.Lock()
	fake.failure = nil
	fake.mutex.Unlock()

	pressError := key.PressWithState(t.Context(), nothingShown())
	if pressError != nil {
		t.Fatal(pressError)
	}

	if calls := fake.recorded(); len(calls) != 2 || calls[1] != "vote "+boardID+` "Vote" votes=3 anyone=false` {
		t.Errorf("want a second start, not an end, got %v", calls)
	}
}

// TestVoting_DrawsTheSession: while open the key shows the votes with a check
// box on a coloured background; once ended the top count with a trophy; and
// with no session its own look, labelled Start vote if it has no label.
func TestVoting_DrawsTheSession(t *testing.T) {
	t.Parallel()

	key := votingKeys(t, newBoardFake(nil, false), votingParameters("", 0, false))[0]

	drawn := func(state brick.LiveState) render.Appearance {
		appearance := render.Appearance{
			Label: ownLabel, Icon: "", IconImage: nil, IconMissing: false, BackgroundFromIcon: false,
			Background: noColour(), Status: render.StatusNone, ErrorReason: "", Picture: nil, Badge: "",
			Presses: render.PressCount{Done: 0, Of: 0},
		}

		key.DrawLive(state, &appearance)

		return appearance
	}

	open := drawn(timerShown("3 votes", true, false))
	ended := drawn(timerShown("Top 2", false, false))
	idle := drawn(nothingShown())

	if open.Label != "3 votes" || open.Icon != "checkbox" || open.Background == noColour() {
		t.Errorf("open: want 3 votes, a check box, a coloured key, got %+v", open)
	}

	if ended.Label != "Top 2" || ended.Icon != "trophy" || ended.Background != noColour() {
		t.Errorf("ended: want Top 2 and a trophy, got %+v", ended)
	}

	if idle.Label != ownLabel || idle.Icon != "" {
		t.Errorf("idle: want the key's own look, got %+v", idle)
	}

	if key.DefaultLabel() != "Start vote" {
		t.Errorf("want Start vote as the default label, got %q", key.DefaultLabel())
	}
}

// TestVoting_SharesOneWatchPerBoardAndNeedsMuralsAPI: voting keys for one
// board watch one source, and without the board port a key refuses to
// construct.
func TestVoting_SharesOneWatchPerBoardAndNeedsMuralsAPI(t *testing.T) {
	t.Parallel()

	other := votingParameters("", 0, false)
	other.Link = otherBoardLink

	keys := votingKeys(t, newBoardFake(nil, false), votingParameters("", 0, false), votingParameters("x", 2, true),
		other)

	if keys[0].LiveIdentity() != keys[1].LiveIdentity() || keys[2].LiveIdentity() == keys[0].LiveIdentity() {
		t.Errorf("want one identity per board, got %q, %q and %q",
			keys[0].LiveIdentity(), keys[1].LiveIdentity(), keys[2].LiveIdentity())
	}

	registry := brick.NewRegistry()

	registerError := mural.Register(registry)
	if registerError != nil {
		t.Fatal(registerError)
	}

	kind, _ := registry.Kind(mural.VotingKindName)

	for name, ports := range map[string]brick.Ports{
		"no board":  {URLOpener: &openerFake{mutex: sync.Mutex{}, opened: nil}},
		"no opener": {MuralBoard: newBoardFake(nil, false)},
	} {
		_, constructError := kind.Construct(votingParameters("", 0, false), ports)
		if !errors.Is(constructError, brick.ErrPortMissing) {
			t.Errorf("%s: want the port missing, got %v", name, constructError)
		}
	}
}
