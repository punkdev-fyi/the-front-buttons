package hidtransport

import "github.com/TheScottBot/the-front-buttons/internal/deck"

// RetryTransient exposes the write retry rule to the external tests.
func RetryTransient(call func() error) error { return retryTransient(call) }

// WriteAttempts is how many times a write is tried.
const WriteAttempts = writeAttempts

// ErrHandleGone is what every handle call returns once its device is removed.
var ErrHandleGone = errHandleGone

// NewWatcherOver returns a watcher driving fake in place of the system's driver.
func NewWatcherOver(fake *FakeDriver) *Watcher { return &Watcher{driver: fake} }

// TestDriver lets the external tests drive a driver directly, holding the
// process wide lock where the watcher would.
type TestDriver struct {
	inner driver
}

// AsTestDriver wraps the fake for the driver contract.
func (fake *FakeDriver) AsTestDriver() TestDriver { return TestDriver{inner: fake} }

// SystemDriver wraps this system's own driver.
func SystemDriver() TestDriver { return TestDriver{inner: systemDriver()} }

// Enumerate lists the devices of one vendor.
func (wrapped TestDriver) Enumerate(vendorID uint16) ([]deck.Connection, error) {
	var listed []deck.Connection

	listError := withDriverLock(func() error {
		var enumerateError error

		listed, enumerateError = wrapped.inner.enumerate(vendorID)

		return enumerateError
	})

	return listed, listError
}

// Open opens a listed path.
func (wrapped TestDriver) Open(path string) (TestHandle, error) {
	var opened handle

	openError := withDriverLock(func() error {
		var pathError error

		opened, pathError = wrapped.inner.open(path)

		return pathError
	})

	return TestHandle{inner: opened}, openError
}

// TestHandle lets the external tests drive an open handle directly.
type TestHandle struct {
	inner handle
}

// Write sends one output report.
func (wrapped TestHandle) Write(report []byte) error { return wrapped.inner.write(report) }

// SendFeature sends one feature report.
func (wrapped TestHandle) SendFeature(report []byte) error { return wrapped.inner.sendFeature(report) }

// GetFeature reads one feature report.
func (wrapped TestHandle) GetFeature(reportID byte, length int) ([]byte, error) {
	return wrapped.inner.getFeature(reportID, length)
}

// ReadWithoutWaiting takes a waiting input report, if any.
func (wrapped TestHandle) ReadWithoutWaiting(buffer []byte) (int, error) {
	return wrapped.inner.readWithoutWaiting(buffer)
}

// Close releases the handle, holding the process wide lock.
func (wrapped TestHandle) Close() error { return withDriverLock(wrapped.inner.close) }
