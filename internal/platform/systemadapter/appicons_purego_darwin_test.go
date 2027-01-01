//nolint:testpackage // reaches the unexported adapters
package systemadapter

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/png"
	"testing"

	"github.com/ebitengine/purego/objc"

	"github.com/TheScottBot/the-front-buttons/internal/platform"
	"github.com/TheScottBot/the-front-buttons/internal/platform/objcbridge"
)

// iconAnswer is what a read gave for one application: the icon, or the
// kind of error it reported.
type iconAnswer struct {
	icon image.Image
	kind string
}

// The kinds of answer an icon read can give.
const (
	iconKindRead        = "read"
	iconKindNotFound    = "application not found"
	iconKindUnavailable = "bridge unavailable"
	iconKindOther       = "other error"
)

// installedIconTargets name applications every Mac has, in each of the three
// ways an identifier can name one: by bundle identifier, by name (which goes
// through fullPathForApplication:) and by path.
func installedIconTargets() []string {
	return []string{
		finderBundleID, "com.apple.Safari", "com.apple.systempreferences", "com.apple.TextEdit",
		safariApplicationName, "Calculator", "/Applications/Safari.app",
		"/System/Applications/Calculator.app", "/System/Library/CoreServices/Finder.app",
	}
}

// missingIconTargets name nothing installed, in each of the three ways, and
// one name that is not valid UTF-8.
func missingIconTargets() []string {
	return []string{
		"com.example.no-such-application", "No Such Application Anywhere",
		"/Applications/No Such Application.app", "Caf\xe9 Cr\xe8me",
		"/System/Applications/Calculator.app/Contents/Info.plist",
	}
}

// safariApplicationName is Safari by name, the way open -a takes it.
const safariApplicationName = "Safari"

// finderBundleID names Finder by bundle identifier.
const finderBundleID = "com.apple.finder"

// errIconTestBinding stands for a binding that failed.
var errIconTestBinding = errors.New("no class NSWorkspace")

func readIcon(t *testing.T, identifier string) iconAnswer {
	t.Helper()

	icon, iconError := NewApplicationIcons().Icon(t.Context(), identifier)

	switch {
	case iconError == nil:
		return iconAnswer{icon: icon, kind: iconKindRead}
	case errors.Is(iconError, platform.ErrApplicationNotFound):
		return iconAnswer{icon: nil, kind: iconKindNotFound}
	case errors.Is(iconError, ErrBridgeUnavailable):
		return iconAnswer{icon: nil, kind: iconKindUnavailable}
	default:
		t.Logf("%q: %v", identifier, iconError)

		return iconAnswer{icon: nil, kind: iconKindOther}
	}
}

// TestPureApplicationIcons_ReadsInstalledApplications_AtTheIconSize runs
// AppKit for real against applications every Mac has: each gives a picture of
// the icon size with something visible in it.
func TestPureApplicationIcons_ReadsInstalledApplications_AtTheIconSize(t *testing.T) {
	t.Parallel()

	for _, identifier := range installedIconTargets() {
		answer := readIcon(t, identifier)
		if answer.kind != iconKindRead {
			t.Errorf("%q: want an icon, got %s", identifier, answer.kind)

			continue
		}

		bounds := answer.icon.Bounds()
		if bounds.Dx() != ApplicationIconPixels || bounds.Dy() != ApplicationIconPixels {
			t.Errorf("%q: want %d pixels square, got %v", identifier, ApplicationIconPixels, bounds)
		}

		centre := bounds.Min.Add(bounds.Size().Div(2))
		if _, _, _, alpha := answer.icon.At(centre.X, centre.Y).RGBA(); alpha == 0 {
			t.Errorf("%q: want something drawn at the icon's centre", identifier)
		}
	}
}

func TestPureApplicationIcons_ReportsNotFound_ForApplicationsNotInstalled(t *testing.T) {
	t.Parallel()

	for _, identifier := range missingIconTargets() {
		if answer := readIcon(t, identifier); answer.kind != iconKindNotFound {
			t.Errorf("%q: want %s, got %s", identifier, iconKindNotFound, answer.kind)
		}
	}
}

func TestPureIconLookup_AnswersBridgeUnavailable_WhenBindingFails(t *testing.T) {
	t.Parallel()

	for name, bind := range map[string]func() (*iconCalls, error){
		"error": objcbridge.Bind(func() (*iconCalls, error) {
			return nil, errIconTestBinding
		}),
		"panic": objcbridge.Bind(func() (*iconCalls, error) {
			panic("purego: missing function")
		}),
	} {
		request := IconRequest{Target: finderBundleID, By: ByBundleIdentifier}

		content, lookupError := iconLookupThrough(bind)(t.Context(), request)
		if !errors.Is(lookupError, ErrBridgeUnavailable) || !errors.Is(lookupError, objcbridge.ErrBindingFailed) {
			t.Errorf("%s: want ErrBridgeUnavailable wrapping ErrBindingFailed, got %v", name, lookupError)
		}

		if content != nil {
			t.Errorf("%s: want no bytes, got %d", name, len(content))
		}
	}
}

func TestLoadIconCalls_BindsEveryClassAndSelector(t *testing.T) {
	t.Parallel()

	calls, bindError := loadIconCalls()
	if bindError != nil {
		t.Fatalf("want every class and selector bound, got %v", bindError)
	}

	for _, class := range []objc.ID{
		calls.workspaceClass, calls.fileManagerClass, calls.bitmapClass, calls.contextClass,
		calls.dictionaryClass, calls.deviceRGB,
	} {
		if class == 0 {
			t.Errorf("want every class and the colour space name bound, got %+v", calls)
		}
	}

	for _, wanted := range calls.selectors() {
		if *wanted.target == 0 {
			t.Errorf("want %s bound", wanted.name)
		}
	}

	if space := objcbridge.GoStringFromNS(calls.deviceRGB); space != "NSDeviceRGBColorSpace" {
		t.Errorf("want the device RGB colour space name, got %q", space)
	}
}

// TestPureIconLookup_GivesAPNGOfTheIconSize reads the lookup's bytes
// directly: a PNG, ApplicationIconPixels square, with an alpha channel.
func TestPureIconLookup_GivesAPNGOfTheIconSize(t *testing.T) {
	t.Parallel()

	content, lookupError := iconLookupThrough(bindIconCalls)(t.Context(),
		IconRequest{Target: finderBundleID, By: ByBundleIdentifier})
	if lookupError != nil {
		t.Fatalf("want Finder's icon, got %v", lookupError)
	}

	header, decodeError := png.DecodeConfig(bytes.NewReader(content))
	if decodeError != nil {
		t.Fatalf("want a PNG, got %v", decodeError)
	}

	if header.Width != ApplicationIconPixels || header.Height != ApplicationIconPixels {
		t.Errorf("want %d pixels square, got %d by %d", ApplicationIconPixels, header.Width, header.Height)
	}

	if header.ColorModel != color.NRGBAModel && header.ColorModel != color.NRGBA64Model {
		t.Errorf("want non premultiplied RGBA with alpha, got %T", header.ColorModel)
	}
}
