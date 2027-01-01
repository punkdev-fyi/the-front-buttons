package hidtransport //nolint:testpackage // reads the driver's unexported state: its lengths, its pending read

import (
	"os"
	"strings"
	"testing"

	"github.com/TheScottBot/the-front-buttons/internal/deck"
)

// The Windows driver's own calls, on Windows. The first tests need no device;
// those that open the deck run only with THE_FRONT_BUTTONS_EXPERIMENT=1, a
// deck attached and nothing else holding it. The driver contract
// (driver_contract_test.go) also runs against this driver under the same
// variable.

const (
	winhidExperimentVariable = "THE_FRONT_BUTTONS_EXPERIMENT"
	winhidAbsentVendor       = 0xFFFE
	winhidInterfaceClass     = "{4d1e55b2-f16f-11cf-88cb-001111000030}"
	winhidAbsentPath         = `\\?\hid#vid_fffe&pid_fffe#no-such-device#` + winhidInterfaceClass
)

func TestWinHID_IsTheSystemDriver(t *testing.T) {
	t.Parallel()

	if _, isWinHID := systemDriver().(*winhidDriver); !isWinHID {
		t.Errorf("want the Windows driver, got %T", systemDriver())
	}
}

func TestWinHID_FindsEveryFunctionItCalls(t *testing.T) {
	t.Parallel()

	procs, loadError := loadWinHIDProcs()
	if loadError != nil || procs == nil {
		t.Fatalf("want hid.dll and setupapi.dll to hold every function, got %v", loadError)
	}
}

//nolint:paralleltest // enumeration holds the process wide driver lock
func TestWinHID_EnumeratesNothingForAVendorWithNothingAttached(t *testing.T) {
	var listed []deck.Connection

	listError := withDriverLock(func() error {
		var enumerateError error

		listed, enumerateError = (&winhidDriver{}).enumerate(winhidAbsentVendor)

		return enumerateError
	})
	if listError != nil || len(listed) != 0 {
		t.Errorf("want nothing and no error, got %v (%v)", listed, listError)
	}
}

//nolint:paralleltest // opening holds the process wide driver lock
func TestWinHID_RefusesToOpenAnAbsentPath(t *testing.T) {
	openError := withDriverLock(func() error {
		opened, pathError := (&winhidDriver{}).open(winhidAbsentPath)
		if pathError == nil {
			_ = opened.close()
		}

		return pathError
	})
	if openError == nil {
		t.Error("want an error opening an absent path")
	}
}

// openWinHIDDeck skips unless experiments were asked for, and otherwise opens
// the first attached deck through this driver, closing it when the test ends.
func openWinHIDDeck(t *testing.T) (deck.Connection, deck.Model, *winhidHandle) {
	t.Helper()

	if os.Getenv(winhidExperimentVariable) != "1" {
		t.Skipf("set %s=1 with a deck attached and nothing else holding it", winhidExperimentVariable)
	}

	driver := &winhidDriver{}

	var connections []deck.Connection

	listError := withDriverLock(func() error {
		var enumerateError error

		connections, enumerateError = driver.enumerate(elgatoVendorID)

		return enumerateError
	})

	supported := deck.SupportedConnections(connections)
	if listError != nil || len(supported) == 0 {
		t.Fatalf("want an attached deck, found %d (%v)", len(supported), listError)
	}

	model, _ := deck.LookupModel(supported[0].VendorID, supported[0].ProductID)

	var opened handle

	openError := withDriverLock(func() error {
		var pathError error

		opened, pathError = driver.open(supported[0].Path)

		return pathError
	})
	if openError != nil {
		t.Fatalf("opening %q: %v", supported[0].Path, openError)
	}

	winhid, isWinHID := opened.(*winhidHandle)
	if !isWinHID {
		t.Fatalf("want a Windows handle, got %T", opened)
	}

	t.Cleanup(func() {
		closeError := withDriverLock(winhid.close)
		if closeError != nil {
			t.Errorf("closing: %v", closeError)
		}
	})

	return supported[0], model, winhid
}

//nolint:paralleltest // drives the one physical deck
func TestWinHID_OnTheDeck_PathIsAHIDInterfacePath(t *testing.T) {
	connection, _, _ := openWinHIDDeck(t)

	lower := strings.ToLower(connection.Path)
	if !strings.HasPrefix(lower, `\\?\hid#vid_0fd9&pid_`) || !strings.HasSuffix(lower, winhidInterfaceClass) {
		t.Errorf("want a HID interface path, as hidapi lists, got %q", connection.Path)
	}
}

//nolint:paralleltest // drives the one physical deck
func TestWinHID_OnTheDeck_ReportLengthsMatchTheModel(t *testing.T) {
	_, model, opened := openWinHIDDeck(t)

	want := reportLengths{
		input:   model.Protocol.InputReportLength,
		output:  model.Protocol.OutputReportLength,
		feature: model.Protocol.FeatureReportLength,
	}
	if opened.lengths != want {
		t.Errorf("want HidP_GetCaps to give the model's lengths %+v, got %+v", want, opened.lengths)
	}
}

//nolint:paralleltest // drives the one physical deck
func TestWinHID_OnTheDeck_SerialFeatureReportStartsWithItsID(t *testing.T) {
	_, model, opened := openWinHIDDeck(t)

	protocol := model.Protocol

	report, getError := opened.getFeature(protocol.SerialFeatureID, protocol.FeatureReportLength)
	if getError != nil || len(report) != protocol.FeatureReportLength || report[0] != protocol.SerialFeatureID {
		t.Fatalf("want %d bytes starting with %#x, got %v (%v)",
			protocol.FeatureReportLength, protocol.SerialFeatureID, report, getError)
	}

	serial, decodeError := deck.DecodeSerialNumber(model, report)
	if decodeError != nil || serial == "" {
		t.Errorf("want the serial number decoded, got %q (%v)", serial, decodeError)
	}
}

//nolint:paralleltest // drives the one physical deck
func TestWinHID_OnTheDeck_ReadKeepsOneReadPendingWithNoKeyPressed(t *testing.T) {
	_, model, opened := openWinHIDDeck(t)

	for range 3 {
		readLength, readError := opened.readWithoutWaiting(make([]byte, model.Protocol.InputReportLength))
		if readLength != 0 || readError != nil {
			t.Fatalf("want 0 and no error with no key pressed, got %d (%v)", readLength, readError)
		}
	}

	if !opened.pending {
		t.Error("want the read left pending")
	}
}
