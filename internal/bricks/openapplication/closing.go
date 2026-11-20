package openapplication

import (
	"context"
	"fmt"
	"time"

	"github.com/TheScottBot/the-front-buttons/internal/brick"
	"github.com/TheScottBot/the-front-buttons/internal/platform"
	"github.com/TheScottBot/the-front-buttons/internal/render"
)

// pressesToClose is the press that quits: the third of a quick run.
const pressesToClose = 3

// quitFailedCategory is what the key shows when the application would not
// quit.
const quitFailedCategory = "quit_failed"

// closing is an open_application key with Triple press to close ticked: its
// first press opens the application, and the third quick one quits it.
type closing struct {
	application string
	opening     brick.Pressable
	quitter     platform.ApplicationQuitter
	run         *brick.PressRun
}

func newClosing(application string, opening brick.Pressable, quitter platform.ApplicationQuitter) *closing {
	return &closing{
		application: application, opening: opening, quitter: quitter, run: brick.NewPressRun(pressesToClose),
	}
}

// Press opens the application on the first of a run of quick presses, quits
// it on the third, and does nothing on the second or on any press while the
// key keeps quiet after a quit.
func (key *closing) Press(pressContext context.Context) error {
	switch key.run.Count(time.Now()) {
	case 1:
		return key.opening.Press(pressContext) //nolint:wrapcheck // the opening brick already says what failed
	case pressesToClose:
		quitError := key.quitter.QuitApplication(pressContext, key.application)
		if quitError != nil {
			return fmt.Errorf("quitting the key's application: %w", brick.Categorised(quitFailedCategory, quitError))
		}
	}

	return nil
}

// PressCount says how many of the three presses have been made and until when
// the next is awaited.
func (key *closing) PressCount(now time.Time) (render.PressCount, time.Time) {
	return key.run.PressCount(now)
}
