package brick_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/TheScottBot/the-front-buttons/internal/brick"
)

func TestAppearanceOf_ReadsTheEmbeddedAppearance(t *testing.T) {
	t.Parallel()

	want := brick.Appearance{Label: docsLabel, Icon: "brand-github", Background: "#102030", IconFile: ""}
	parameters := &sampleParameters{
		Appearance: want, Address: sampleAddress, Count: 1, Enabled: true, Interval: 0, Credential: "",
	}

	appearance, found := brick.AppearanceOf(parameters)
	if !found || appearance != want {
		t.Fatalf("want %+v, got %+v (%v)", want, appearance, found)
	}
}

func TestAppearanceOf_ReportsParametersWithoutAnAppearance(t *testing.T) {
	t.Parallel()

	var valueNotPointer sampleParameters

	for _, parameters := range []any{nil, "text", &missingDescription{Address: ""}, valueNotPointer} {
		if _, found := brick.AppearanceOf(parameters); found {
			t.Errorf("want no appearance found in %T", parameters)
		}
	}
}

// networkTestDoubleError names its own reason category.
type networkTestDoubleError struct{}

func (networkTestDoubleError) Error() string          { return "the network is down" }
func (networkTestDoubleError) ReasonCategory() string { return "network" }

// errUncategorised is a plain error with no category of its own.
var errUncategorised = errors.New("anything")

func TestReasonCategoryOf_UsesTheErrorsOwnCategory_EvenWhenWrapped(t *testing.T) {
	t.Parallel()

	wrapped := fmt.Errorf("pressing: %w", networkTestDoubleError{})

	if category := brick.ReasonCategoryOf(wrapped); category != "network" {
		t.Fatalf("want network, got %q", category)
	}
}

func TestReasonCategoryOf_FallsBackToFailed_ForAPlainError(t *testing.T) {
	t.Parallel()

	if category := brick.ReasonCategoryOf(errUncategorised); category != brick.DefaultReasonCategory {
		t.Fatalf("want %q, got %q", brick.DefaultReasonCategory, category)
	}
}

// pageMarkerTestDouble marks its page.
type pageMarkerTestDouble struct{}

func (pageMarkerTestDouble) MarksPage() {}

// TestFallbackIcon_IsTheKindsDefault_WhereItNamesOne: a kind's default icon,
// kept by the registry, shows on a key with none of its own, as a page marker
// shows its page's number; any other kind shows none. The deck and the
// editor both ask the registry, so they agree.
func TestFallbackIcon_IsTheKindsDefault_WhereItNamesOne(t *testing.T) {
	t.Parallel()

	registry := brick.NewRegistry()

	registerError := errors.Join(
		brick.Register(registry, "iconed_thing", constructSampleTestDouble),
		brick.Register(registry, "plain_thing", constructSampleTestDouble),
	)
	if registerError != nil {
		t.Fatal(registerError)
	}

	setError := registry.SetDefaultIcon("iconed_thing", "own-icon")
	if setError != nil {
		t.Fatal(setError)
	}

	if icon := registry.FallbackIcon("iconed_thing", struct{}{}, 2); icon != "own-icon" {
		t.Errorf("want the kind's own icon, got %q", icon)
	}

	if icon := registry.FallbackIcon("plain_thing", struct{}{}, 2); icon != "" {
		t.Errorf("want no icon for a kind naming none, got %q", icon)
	}

	if icon := registry.FallbackIcon("plain_thing", pageMarkerTestDouble{}, 2); icon != brick.PageMarkerIcon(2) {
		t.Errorf("want a page marker's number, got %q", icon)
	}
}
