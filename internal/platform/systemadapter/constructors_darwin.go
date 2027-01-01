package systemadapter

import (
	"context"

	"github.com/TheScottBot/the-front-buttons/internal/platform"
)

// The macOS constructors. Every adapter calls macOS through purego, with no C
// compiler in the build.

// NewApplicationIcons returns this machine's ApplicationIcons.
//
//nolint:ireturn // the adapter behind the port is unexported
func NewApplicationIcons() platform.ApplicationIcons { return newPureApplicationIcons() }

// NewApplicationActivator returns this machine's ApplicationActivator.
//
//nolint:ireturn // the adapter behind the port is unexported
func NewApplicationActivator() platform.ApplicationActivator { return newPureApplicationActivator() }

// NewApplicationBadges returns this machine's ApplicationBadges. Refused for
// want of Accessibility, it calls ask, the key presser's RequestAccessibility.
//
//nolint:ireturn // the adapter behind the port is unexported
func NewApplicationBadges(ask func()) platform.ApplicationBadges {
	return newPureApplicationBadges(ask)
}

// NewWindowCycler returns this machine's WindowCycler. A refusal calls ask, the
// key presser's RequestAccessibility, so both share one prompt and one restart.
//
//nolint:ireturn // the adapter behind the port is unexported
func NewWindowCycler(ask func()) platform.WindowCycler { return newPureWindowCycler(ask) }

// NewKeyPresser returns this machine's key presser. After a press is refused
// for want of Accessibility, it waits for the permission and calls granted once
// it arrives, so the daemon can restart itself to use it.
//
//nolint:ireturn // the adapter behind the port is unexported
func NewKeyPresser(watchContext context.Context, granted func()) AskingKeyPresser {
	return newPureKeyPresser(watchContext, granted)
}

// AccessibilityTrusted reports whether macOS trusts this process for
// Accessibility, as it decided when the process started.
func AccessibilityTrusted() bool { return pureAccessibilityTrusted() }

// NewClipboardWriter returns this machine's ClipboardWriter.
//
//nolint:ireturn // the adapter behind the port is unexported
func NewClipboardWriter() platform.ClipboardWriter { return newPureClipboardWriter() }

// NewClipboardReader returns this machine's ClipboardReader.
//
//nolint:ireturn // the adapter behind the port is unexported
func NewClipboardReader() platform.ClipboardReader { return newPureClipboardWriter() }

// NewApplicationQuitter returns this machine's ApplicationQuitter.
//
//nolint:ireturn // the adapter behind the port is unexported
func NewApplicationQuitter() platform.ApplicationQuitter { return newPureApplicationQuitter() }
