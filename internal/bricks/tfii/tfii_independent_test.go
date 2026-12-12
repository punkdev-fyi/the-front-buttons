package tfii_test

import (
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/TheScottBot/the-front-buttons/internal/brick"
	"github.com/TheScottBot/the-front-buttons/internal/bricks/allbricks"
	"github.com/TheScottBot/the-front-buttons/internal/bricks/openurl"
	"github.com/TheScottBot/the-front-buttons/internal/bricks/tfii"
	"github.com/TheScottBot/the-front-buttons/internal/config"
	"github.com/TheScottBot/the-front-buttons/internal/layout"
	"github.com/TheScottBot/the-front-buttons/internal/presets"
	"github.com/TheScottBot/the-front-buttons/internal/testsupport"
)

// fullDecoder is the decoder the daemon builds: every kind and every built in
// preset, on the XL's grid.
func fullDecoder(t *testing.T) config.Decoder {
	t.Helper()

	registry := brick.NewRegistry()

	registerError := allbricks.Register(registry)
	if registerError != nil {
		t.Fatalf("registering every kind: %v", registerError)
	}

	presetTable, presetError := presets.BuiltIn(registry)
	if presetError != nil {
		t.Fatalf("building the preset table: %v", presetError)
	}

	grid, gridError := layout.NewGrid(4, 8)
	if gridError != nil {
		t.Fatalf("building the grid: %v", gridError)
	}

	return config.NewDecoder(registry, presetTable, grid)
}

// keyFile is a whole file whose one key is the text given, indented as a key's
// entries are.
func keyFile(keyEntries string) []byte {
	return []byte("schema_version: 1\npages:\n  - name: Work\n    keys:\n      - row: 0\n        column: 0\n" +
		keyEntries)
}

// TestSearchIndependent_RefusesEverySmuggledLink: no spelling of a link under a
// search key's parameters, nor any other way of giving the key a target, is
// accepted; each file is refused whole.
func TestSearchIndependent_RefusesEverySmuggledLink(t *testing.T) {
	t.Parallel()

	decoder := fullDecoder(t)

	const (
		kindLine    = "        kind: tfii_search\n"
		withFields  = kindLine + "        parameters:\n"
		otherLink   = "https://example.test/"
		fieldIndent = "          "
	)

	for name, entries := range map[string]string{
		"url":                    withFields + fieldIndent + "url: " + otherLink + "\n",
		"url as the tfii scheme": withFields + fieldIndent + "url: tfii://summon/evil\n",
		"upper case URL":         withFields + fieldIndent + "URL: " + otherLink + "\n",
		"title case Url":         withFields + fieldIndent + "Url: " + otherLink + "\n",
		"quoted url":             withFields + fieldIndent + "\"url\": " + otherLink + "\n",
		"url with a space":       withFields + fieldIndent + "\"url \": " + otherLink + "\n",
		"explicit string tag":    withFields + fieldIndent + "!!str url: " + otherLink + "\n",
		"json flow mapping":      kindLine + "        parameters: {\"label\": \"S\", \"url\": \"" + otherLink + "\"}\n",
		"link":                   withFields + fieldIndent + "link: tfii://summon?x=1\n",
		"target":                 withFields + fieldIndent + "target: file:///etc/passwd\n",
		"application":            withFields + fieldIndent + "application: Terminal\n",
		"merge key":              withFields + fieldIndent + "<<: {url: " + otherLink + "}\n",
		"complex key":            withFields + fieldIndent + "? [url]\n" + fieldIndent + ": " + otherLink + "\n",
		"duplicate label":        withFields + fieldIndent + "label: A\n" + fieldIndent + "label: B\n",
		"duplicate kind": kindLine + "        kind: open_url\n        parameters:\n" +
			fieldIndent + "url: " + otherLink + "\n",
		"url beside the parameters": kindLine + "        url: " + otherLink + "\n",
		"fields on a kind key":      kindLine + "        fields:\n" + fieldIndent + "url: " + otherLink + "\n",
		"parameters as a link":      kindLine + "        parameters: " + summonLink + "\n",
		"parameters as a list":      withFields + fieldIndent + "- url: " + otherLink + "\n",
		"kind in capitals":          "        kind: TFII_SEARCH\n",
		"kind with a space":         "        kind: \"tfii_search \"\n",
		"preset named as the kind":  "        preset: tfii_search\n",
		"preset and kind both":      kindLine + "        preset: discord_channel\n",
		"icon file as a link":       withFields + fieldIndent + "icon_file: tfii://summon.png\n",
		"icon as a link":            withFields + fieldIndent + "icon: " + summonLink + "\n",
		"anchor and alias": kindLine + "        parameters: &link\n" + fieldIndent + "label: S\n" +
			"      - row: 0\n        column: 1\n" + kindLine + "        parameters: *link\n",
	} {
		_, decodeError := decoder.Decode(keyFile(entries))
		if _, isRejection := errors.AsType[*config.RejectionError](decodeError); !isRejection {
			t.Errorf("%s: want the file refused, got %v", name, decodeError)
		}
	}
}

// TestSearchIndependent_ParametersHoldNoLink: the parameters type itself has no
// field a link could be decoded into, at any depth, whatever its tag.
func TestSearchIndependent_ParametersHoldNoLink(t *testing.T) {
	t.Parallel()

	var visit func(structType reflect.Type)

	visit = func(structType reflect.Type) {
		for field := range structType.Fields() {
			if field.Type.Kind() == reflect.Struct {
				visit(field.Type)

				continue
			}

			lowered := strings.ToLower(field.Name + " " + string(field.Tag))
			for _, linkWord := range []string{"url", "link", "target", "scheme", "address"} {
				if strings.Contains(lowered, linkWord) {
					t.Errorf("want no link field, got %s `%s`", field.Name, field.Tag)
				}
			}
		}
	}

	visit(reflect.TypeFor[tfii.Parameters]())
}

// TestSearchIndependent_NoPresetExpandsIntoIt: no built in preset targets the
// search key, and none can expand into the tfii scheme through open_url.
func TestSearchIndependent_NoPresetExpandsIntoIt(t *testing.T) {
	t.Parallel()

	registry := brick.NewRegistry()

	registerError := allbricks.Register(registry)
	if registerError != nil {
		t.Fatal(registerError)
	}

	presetTable, presetError := presets.BuiltIn(registry)
	if presetError != nil {
		t.Fatal(presetError)
	}

	for _, presetName := range presetTable.Names() {
		row, _ := presetTable.Row(presetName)
		if row.TargetKind() == tfii.SearchKindName {
			t.Errorf("want no preset expanding into %s, got %s", tfii.SearchKindName, presetName)
		}
	}

	// A Teams chat preset fed a person shaped like a tfii link is either
	// refused or escaped into an https link, never the tfii scheme.
	configuration, decodeError := fullDecoder(t).Decode(keyFile(
		"        preset: teams_chat\n        fields:\n          participants: \"tfii://summon\"\n"))
	if decodeError == nil {
		parameters, _ := configuration.Pages[0].Keys[0].Parameters.(*openurl.Parameters)
		if parameters == nil || !strings.HasPrefix(parameters.URL, "https://") {
			t.Errorf("want an https link from the preset, got %+v", parameters)
		}
	}
}

// TestSearchIndependent_OpenURLStillRefusesTheTfiiScheme: open_url's schemes
// are unchanged, so no spelling of the tfii link, nor any other new scheme,
// is accepted by it; https and discord:// still are.
func TestSearchIndependent_OpenURLStillRefusesTheTfiiScheme(t *testing.T) {
	t.Parallel()

	decoder := fullDecoder(t)
	openURLKey := func(link string) []byte {
		return keyFile("        kind: open_url\n        parameters:\n          url: \"" + link + "\"\n")
	}

	for _, link := range []string{
		summonLink, "TFII://summon", "Tfii://summon", "tfii:summon", "tfii:///summon",
		"tfii://summon/", " tfii://summon", "tfii://summon ", "tfii%3A//summon", "tfii://discord.com",
		"discord://summon", "discord://discord.com@tfii", "file:///tmp/x", "javascript:alert(1)",
		"http://example.test/", "x-tfii://summon", "tfii+https://summon",
	} {
		_, decodeError := decoder.Decode(openURLKey(link))
		if _, isRejection := errors.AsType[*config.RejectionError](decodeError); !isRejection {
			t.Errorf("open_url %q: want refused, got %v", link, decodeError)
		}
	}

	for _, link := range []string{"https://example.test/", "discord://discord.com/channels/1/2"} {
		_, decodeError := decoder.Decode(openURLKey(link))
		if decodeError != nil {
			t.Errorf("open_url %q: want accepted, got %v", link, decodeError)
		}
	}
}

// TestSearchIndependent_EveryPressOpensTheSummonLink: repeated presses each open
// exactly the summon link, the same each time, and nothing else.
func TestSearchIndependent_EveryPressOpensTheSummonLink(t *testing.T) {
	t.Parallel()

	recorder := testsupport.NewLaunchRecorder()

	pressable, _ := constructed(t, recorder).(brick.Pressable)

	const pressCount = 25

	for range pressCount {
		pressError := pressable.Press(t.Context())
		if pressError != nil {
			t.Fatalf("want each press to open the link, got %v", pressError)
		}
	}

	if want := slices.Repeat([]string{summonLink}, pressCount); !slices.Equal(recorder.Launched(), want) {
		t.Fatalf("want %d summons, got %v", pressCount, recorder.Launched())
	}
}

// TestSearchIndependent_RecoversAfterAFailedOpen: a failed open is reported by
// its category, does not stick, and the next press opens the link.
func TestSearchIndependent_RecoversAfterAFailedOpen(t *testing.T) {
	t.Parallel()

	recorder := testsupport.NewLaunchRecorder()
	pressable, _ := constructed(t, recorder).(brick.Pressable)

	recorder.FailNext()

	failed := pressable.Press(t.Context())
	if failed == nil || brick.ReasonCategoryOf(failed) != "open_failed" {
		t.Fatalf("want open_failed, got %v", failed)
	}

	// The error must not hold the link, which the shared launcher keeps out of
	// errors; tfii's is fixed, but the rule is general.
	if strings.Contains(failed.Error(), "tfii://") {
		t.Errorf("want the link kept out of the error, got %v", failed)
	}

	succeeded := pressable.Press(t.Context())
	if succeeded != nil || !slices.Equal(recorder.Launched(), []string{summonLink}) {
		t.Fatalf("want the second press to open the link, got %v and %v", succeeded, recorder.Launched())
	}
}

// TestSearchIndependent_IgnoresWhateverParametersItIsBuiltWith: the link does not
// depend on the parameters, even an appearance full of link shaped text.
func TestSearchIndependent_IgnoresWhateverParametersItIsBuiltWith(t *testing.T) {
	t.Parallel()

	kind, _ := registered(t).Kind(tfii.SearchKindName)
	recorder := testsupport.NewLaunchRecorder()

	parameters := &tfii.Parameters{
		Label: "https://example.test/", Icon: "tfii", Background: "#000000", IconFile: "evil.png",
	}

	instance, constructError := kind.Construct(parameters, brick.Ports{
		URLOpener: testsupport.URLOpenerTestDouble{Recorder: recorder},
	})
	if constructError != nil {
		t.Fatal(constructError)
	}

	pressable, _ := instance.(brick.Pressable)

	pressError := pressable.Press(t.Context())
	if pressError != nil || !slices.Equal(recorder.Launched(), []string{summonLink}) {
		t.Fatalf("want only the summon link, got %v (%v)", recorder.Launched(), pressError)
	}
}

// TestSearchIndependent_KeepsAnIconOfItsOwn: an icon or icon file of the key's
// own is kept in place of tfii's, as for any key.
func TestSearchIndependent_KeepsAnIconOfItsOwn(t *testing.T) {
	t.Parallel()

	configuration, decodeError := fullDecoder(t).Decode(keyFile(
		"        kind: tfii_search\n        parameters:\n          icon: sword\n" +
			"      - row: 0\n        column: 1\n        kind: tfii_search\n        parameters:\n" +
			"          icon_file: tfii.png\n"))
	if decodeError != nil {
		t.Fatalf("want an icon and an icon file named tfii accepted, got %v", decodeError)
	}

	first, _ := brick.AppearanceOf(configuration.Pages[0].Keys[0].Parameters)
	second, _ := brick.AppearanceOf(configuration.Pages[0].Keys[1].Parameters)

	if first.Icon != "sword" || second.IconFile != "tfii.png" {
		t.Fatalf("want the key's own icon kept, got %+v and %+v", first, second)
	}

	// An icon file named tfii without the png suffix is refused, so a user
	// icon can never be mistaken for the drawn icon's name.
	_, refusedError := fullDecoder(t).Decode(keyFile(
		"        kind: tfii_search\n        parameters:\n          icon_file: tfii\n"))
	if _, isRejection := errors.AsType[*config.RejectionError](refusedError); !isRejection {
		t.Errorf("want icon_file tfii refused, got %v", refusedError)
	}
}

// TestSearchIndependent_SurvivesEncodeThenDecode: a saved search key reads back
// unchanged and still names no link.
func TestSearchIndependent_SurvivesEncodeThenDecode(t *testing.T) {
	t.Parallel()

	decoder := fullDecoder(t)

	configuration, decodeError := decoder.Decode(keyFile(
		"        kind: tfii_search\n        parameters:\n          label: Search\n"))
	if decodeError != nil {
		t.Fatal(decodeError)
	}

	encoded, encodeError := decoder.Encode(configuration)
	if encodeError != nil {
		t.Fatal(encodeError)
	}

	if strings.Contains(string(encoded), "url") || strings.Contains(string(encoded), "tfii://") {
		t.Errorf("want no link written for a search key, got:\n%s", encoded)
	}

	again, againError := decoder.Decode(encoded)
	if againError != nil || !reflect.DeepEqual(again, configuration) {
		t.Fatalf("want the key unchanged, got %+v (%v)", again, againError)
	}
}
