package systemadapter

import (
	"errors"

	"github.com/TheScottBot/the-front-buttons/internal/platform"
)

// ErrBridgeUnavailable reports a macOS adapter that could not find a class,
// selector or function it calls through purego.
var ErrBridgeUnavailable = errors.New("the system's library could not be called")

// AskingKeyPresser is what NewKeyPresser returns: a KeyPresser and
// ShortcutPresser that can ask for the Accessibility permission it needs, so
// the window keys share its prompt and its restart.
type AskingKeyPresser interface {
	platform.KeyPresser
	platform.ShortcutPresser
	RequestAccessibility()
}
