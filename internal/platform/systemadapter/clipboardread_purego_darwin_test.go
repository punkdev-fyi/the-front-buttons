//nolint:testpackage // the clipboard's binding and pasteboard reader are unexported
package systemadapter

import (
	"errors"
	"testing"

	"github.com/TheScottBot/the-front-buttons/internal/platform"
	"github.com/TheScottBot/the-front-buttons/internal/platform/objcbridge"
)

// readableTexts are what a read must give back as it was written: the texts
// a write carries unchanged, other than the empty one, which a read gives as
// no text.
func readableTexts() []string {
	var texts []string

	for written, kept := range clipboardTexts() {
		if written != "" && written == kept {
			texts = append(texts, written)
		}
	}

	return texts
}

func TestPureClipboard_ReadsEachText_FromAPasteboard(t *testing.T) {
	t.Parallel()

	board := newTestPasteboard(t)
	messages, _ := clipboardBinding()

	for _, written := range readableTexts() {
		var (
			writeError, readError error
			got                   string
		)

		objcbridge.WithAutoreleasePool(func() {
			writeError = writePasteboard(messages, board.pasteboard, written)
			got, readError = readPasteboard(messages, board.pasteboard)
		})

		if writeError != nil || readError != nil || got != written {
			t.Errorf("%q: want it read back, got %q (%v, %v)", written, got, writeError, readError)
		}
	}
}

func TestPureClipboard_ReadingAPasteboardWithNoText_SaysItIsEmpty(t *testing.T) {
	t.Parallel()

	board := newTestPasteboard(t)
	messages, _ := clipboardBinding()

	var readError error

	objcbridge.WithAutoreleasePool(func() { _, readError = readPasteboard(messages, board.pasteboard) })

	if !errors.Is(readError, platform.ErrClipboardEmpty) {
		t.Errorf("want the clipboard empty, got %v", readError)
	}
}

func TestPureClipboard_ReadBindingAMissingName_ReportsTheBridgeUnavailable(t *testing.T) {
	t.Parallel()

	names := systemClipboardNames()
	names.stringForType = "stringFor:"

	// The binding fails before any pasteboard is reached, so this reads
	// nothing.
	binding := objcbridge.Bind(func() (clipboardMessages, error) { return bindClipboard(names) })

	_, readError := readClipboard(binding)
	if !errors.Is(readError, ErrBridgeUnavailable) || !errors.Is(readError, objcbridge.ErrBindingFailed) {
		t.Errorf("want ErrBridgeUnavailable for a failed binding, got %v", readError)
	}
}

// TestPureClipboard_ReadsTheClipboardThePersonUses writes each text and reads
// it through the reader. It acts on the desktop, so it runs alone.
//
//nolint:paralleltest // writes the one clipboard the desktop has
func TestPureClipboard_ReadsTheClipboardThePersonUses(t *testing.T) {
	actingAllowed(t)
	restoreClipboardAfterwards(t)

	for _, written := range readableTexts() {
		writeError := newPureClipboardWriter().WriteClipboard(t.Context(), written)
		if writeError != nil {
			t.Fatalf("writing %q: %v", written, writeError)
		}

		got, readError := NewClipboardReader().ReadClipboard(t.Context())
		if readError != nil || got != written {
			t.Errorf("want %q read, got %q (%v)", written, got, readError)
		}
	}
}
