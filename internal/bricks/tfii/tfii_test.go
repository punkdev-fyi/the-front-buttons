package tfii_test

import (
	"errors"
	"slices"
	"testing"

	"github.com/TheScottBot/the-front-buttons/internal/brick"
	"github.com/TheScottBot/the-front-buttons/internal/bricks/tfii"
	"github.com/TheScottBot/the-front-buttons/internal/config"
	"github.com/TheScottBot/the-front-buttons/internal/layout"
	"github.com/TheScottBot/the-front-buttons/internal/presets"
	"github.com/TheScottBot/the-front-buttons/internal/render"
	"github.com/TheScottBot/the-front-buttons/internal/testsupport"
)

// summonLink is the one link tfii's panel answers to, as tfii's specification
// writes it (section 13, The summon link).
const summonLink = "tfii://summon"

// registered returns a registry holding only the tfii kind.
func registered(t *testing.T) *brick.Registry {
	t.Helper()

	registry := brick.NewRegistry()

	registerError := tfii.Register(registry)
	if registerError != nil {
		t.Fatalf("registering: %v", registerError)
	}

	return registry
}

// constructed builds a search key with no parameters but its appearance, over
// a URL opener recording what it is asked to open.
func constructed(t *testing.T, recorder *testsupport.LaunchRecorder) any {
	t.Helper()

	kind, found := registered(t).Kind(tfii.SearchKindName)
	if !found {
		t.Fatalf("want the %s kind registered", tfii.SearchKindName)
	}

	instance, constructError := kind.Construct(kind.Schema().NewParameters(), brick.Ports{
		URLOpener: testsupport.URLOpenerTestDouble{Recorder: recorder},
	})
	if constructError != nil {
		t.Fatalf("constructing: %v", constructError)
	}

	return instance
}

// pressed presses a search key, failing the test if it is not pressable.
func pressed(t *testing.T, recorder *testsupport.LaunchRecorder) error {
	t.Helper()

	pressable, isPressable := constructed(t, recorder).(brick.Pressable)
	if !isPressable {
		t.Fatalf("want %s pressable", tfii.SearchKindName)
	}

	return pressable.Press(t.Context()) //nolint:wrapcheck // the test reads the brick's own error
}

// TestSearch_IsNamedAsAnAppsOwnKey: app specific kinds are named for their
// app, then what they do, as spotify_next and mural_timer are.
func TestSearch_IsNamedAsAnAppsOwnKey(t *testing.T) {
	t.Parallel()

	if tfii.SearchKindName != "tfii_search" {
		t.Fatalf("want the kind named tfii_search, got %q", tfii.SearchKindName)
	}
}

// TestSearch_OpensExactlyTheSummonLinkWhenPressed: a press hands tfii's summon
// link, and nothing else, to the system's link opener, the same port open_url
// opens a discord:// link through on macOS and Windows.
func TestSearch_OpensExactlyTheSummonLinkWhenPressed(t *testing.T) {
	t.Parallel()

	recorder := testsupport.NewLaunchRecorder()

	pressError := pressed(t, recorder)
	if pressError != nil || !slices.Equal(recorder.Launched(), []string{summonLink}) {
		t.Fatalf("want exactly %s opened, got %v (%v)", summonLink, recorder.Launched(), pressError)
	}
}

// TestSearch_HasNoURLField: the link is fixed in code, so the kind's fields
// are the appearance every key shares and nothing more, and a configuration
// cannot turn the key into an opener of any other link.
func TestSearch_HasNoURLField(t *testing.T) {
	t.Parallel()

	kind, _ := registered(t).Kind(tfii.SearchKindName)

	names := make([]string, 0, len(kind.Schema().Fields()))
	for _, field := range kind.Schema().Fields() {
		names = append(names, field.Name)
	}

	if !slices.Equal(names, brick.AppearanceFieldNames()) {
		t.Fatalf("want only the appearance fields %v, got %v", brick.AppearanceFieldNames(), names)
	}
}

// TestSearch_RefusesAConfigurationGivingItAURL: a url written under the key's
// parameters is refused as any unknown field is, so the file is refused whole
// rather than the link quietly ignored.
func TestSearch_RefusesAConfigurationGivingItAURL(t *testing.T) {
	t.Parallel()

	registry := registered(t)

	presetTable, presetError := presets.NewTable(registry)
	if presetError != nil {
		t.Fatalf("building an empty preset table: %v", presetError)
	}

	grid, gridError := layout.NewGrid(4, 8)
	if gridError != nil {
		t.Fatalf("building the grid: %v", gridError)
	}

	decoder := config.NewDecoder(registry, presetTable, grid)
	keyWith := func(parameters string) []byte {
		return []byte("schema_version: 1\npages:\n  - name: Work\n    keys:\n      - row: 0\n        column: 0\n" +
			"        kind: tfii_search\n        parameters:\n" + parameters)
	}

	_, acceptedError := decoder.Decode(keyWith("          label: Search\n"))
	if acceptedError != nil {
		t.Fatalf("want a key with only a label accepted, got %v", acceptedError)
	}

	_, decodeError := decoder.Decode(keyWith("          url: https://example.test/\n"))

	rejection, isRejection := errors.AsType[*config.RejectionError](decodeError)
	if !isRejection {
		t.Fatalf("want the url refused, got %v", decodeError)
	}

	if len(rejection.Problems) != 1 || rejection.Problems[0].Reason != config.ReasonUnknownField {
		t.Fatalf("want one unknown field problem, got %+v", rejection.Problems)
	}
}

// TestSearch_ShowsOpenFailedOnTheKey_WhenNothingAnswersTheLink: with tfii not
// installed nothing answers the link, and the key shows the failure by its
// reason category, as any key whose link will not open does.
func TestSearch_ShowsOpenFailedOnTheKey_WhenNothingAnswersTheLink(t *testing.T) {
	t.Parallel()

	recorder := testsupport.NewLaunchRecorder()
	recorder.FailNext()

	pressError := pressed(t, recorder)
	if category := brick.ReasonCategoryOf(pressError); category != "open_failed" {
		t.Fatalf("want the open_failed category, got %q (%v)", category, pressError)
	}
}

// TestSearch_RefusesToConstructWithoutAURLOpener: a key with no way to open
// its link refuses to be built rather than doing nothing when pressed.
func TestSearch_RefusesToConstructWithoutAURLOpener(t *testing.T) {
	t.Parallel()

	kind, _ := registered(t).Kind(tfii.SearchKindName)

	_, constructError := kind.Construct(kind.Schema().NewParameters(), brick.Ports{URLOpener: nil})
	if !errors.Is(constructError, brick.ErrPortMissing) {
		t.Fatalf("want ErrPortMissing, got %v", constructError)
	}
}

// TestSearch_ShowsTheTfiiIconUntilGivenOneOfItsOwn: a key with no icon of its
// own shows tfii's interrobang, named once in the registry, which the deck and
// the editor both read; it is not a placeholder for live state.
func TestSearch_ShowsTheTfiiIconUntilGivenOneOfItsOwn(t *testing.T) {
	t.Parallel()

	registry := registered(t)
	instance := constructed(t, testsupport.NewLaunchRecorder())

	if icon := registry.FallbackIcon(tfii.SearchKindName, instance, 1); icon != render.TfiiIconName {
		t.Fatalf("want the %s icon, got %q", render.TfiiIconName, icon)
	}

	if placeholder := registry.PlaceholderIcon(tfii.SearchKindName); placeholder != "" {
		t.Fatalf("want no live placeholder, got %q", placeholder)
	}
}

// TestSearch_SaysWhatItDoesInTheEditor: the drawer says what the key does,
// since it asks for nothing beyond its appearance.
func TestSearch_SaysWhatItDoesInTheEditor(t *testing.T) {
	t.Parallel()

	if description := registered(t).Description(tfii.SearchKindName); description == "" {
		t.Fatal("want a description for the editor's drawer")
	}
}
