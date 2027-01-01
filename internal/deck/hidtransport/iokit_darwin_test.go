package hidtransport //nolint:testpackage // drives the IOKit driver itself, which is unexported

import (
	"errors"
	"testing"

	"github.com/TheScottBot/the-front-buttons/internal/deck"
)

// The IOKit driver's own calls, on the Mac. These only list devices and
// refuse paths no device has, so they need no lock and never open the deck.
// The driver contract (driver_contract_test.go) opens and drives the deck
// through this driver under THE_FRONT_BUTTONS_EXPERIMENT.

const (
	iokitAbsentVendor = 0xFFFE
	anyVendor         = 0
)

func TestIOKit_IsTheSystemDriver(t *testing.T) {
	t.Parallel()

	if _, isIOKit := systemDriver().(*iokitDriver); !isIOKit {
		t.Errorf("want the IOKit driver, got %T", systemDriver())
	}
}

func TestIOKit_FindsEveryFunctionItCalls(t *testing.T) {
	t.Parallel()

	functions, loadError := loadIOKit()
	if loadError != nil || functions == nil {
		t.Fatalf("want IOKit and Core Foundation to hold every function, got %v", loadError)
	}
}

func listWith(t *testing.T, listing driver, vendorID uint16) []deck.Connection {
	t.Helper()

	var listed []deck.Connection

	listError := withDriverLock(func() error {
		var enumerateError error

		listed, enumerateError = listing.enumerate(vendorID)

		return enumerateError
	})
	if listError != nil {
		t.Fatalf("listing vendor %#04x: %v", vendorID, listError)
	}

	return listed
}

func TestIOKit_ListsNothingForAVendorWithNothingAttached(t *testing.T) {
	t.Parallel()

	if listed := listWith(t, &iokitDriver{}, iokitAbsentVendor); len(listed) != 0 {
		t.Errorf("want nothing, got %v", listed)
	}
}

// TestIOKit_ListsPathsInHIDAPIsForm wants every device listed, of any vendor,
// to have a DevSrvsID path that reads back, or none, as hidapi gives.
func TestIOKit_ListsPathsInHIDAPIsForm(t *testing.T) {
	t.Parallel()

	listed := listWith(t, &iokitDriver{}, anyVendor)
	if len(listed) == 0 {
		t.Skip("no HID device is attached to list")
	}

	for _, connection := range listed {
		if connection.Path == "" {
			continue
		}

		entryID, parseError := parseIOKitPath(connection.Path)
		if parseError != nil || iokitPath(entryID) != connection.Path {
			t.Errorf("%+v: want a DevSrvsID path, got %v", connection, parseError)
		}
	}
}

func TestIOKit_RefusesToOpenAPathNoDeviceHas(t *testing.T) {
	t.Parallel()

	for path, want := range map[string]error{
		"no-such-device-path":                  errNotIOKitPath,
		"IOService:/AppleACPIPlatformExpert":   errNotIOKitPath,
		"DevSrvsID:18446744073709551615":       errNoService,
		"DevSrvsID:" + "123456789012345678901": errNotIOKitPath,
	} {
		var opened handle

		openError := withDriverLock(func() error {
			var pathError error

			opened, pathError = (&iokitDriver{}).open(path)

			return pathError
		})
		if opened != nil {
			_ = withDriverLock(opened.close)
		}

		if !errors.Is(openError, want) {
			t.Errorf("%q: want %v, got %v", path, want, openError)
		}
	}
}

// TestIOKit_SeizesTheDevice wants devices opened with
// kIOHIDOptionsTypeSeizeDevice (1, from IOHIDKeys.h), so no other program
// takes the deck while the daemon has it.
func TestIOKit_SeizesTheDevice(t *testing.T) {
	t.Parallel()

	const seizeDevice = 1

	if deviceOpenOptions != seizeDevice {
		t.Errorf("want kIOHIDOptionsTypeSeizeDevice (1), got %d", deviceOpenOptions)
	}
}
