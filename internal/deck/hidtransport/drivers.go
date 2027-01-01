package hidtransport

import (
	"errors"

	"github.com/TheScottBot/the-front-buttons/internal/deck"
)

// errHandleGone is returned by every handle call after the device is removed;
// Watcher reports it as deck.ErrDisconnected.
var errHandleGone = errors.New("device removed")

// driver is what a HID driver provides. Watcher keeps the process wide lock,
// the write retry, the read poll, the panic recovery and the busy against
// disconnected decision above it, so a driver holds none of them: enumerate,
// open and a handle's close are only ever called holding the lock.
type driver interface {
	// enumerate lists the attached devices of one vendor, every product.
	enumerate(vendorID uint16) ([]deck.Connection, error)
	open(path string) (handle, error)
}

// handle is one open device. Watcher serialises the calls on each handle.
type handle interface {
	write(report []byte) error
	sendFeature(report []byte) error
	// getFeature reads feature report reportID into length bytes, the first
	// being the ID, and returns the bytes read.
	getFeature(reportID byte, length int) ([]byte, error)
	// readWithoutWaiting returns 0, nil when no report waits.
	readWithoutWaiting(buffer []byte) (int, error)
	close() error
}
