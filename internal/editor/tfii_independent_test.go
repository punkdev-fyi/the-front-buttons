package editor_test

import (
	"net/http"
	"net/url"
	"os"
	"strings"
	"testing"

	"github.com/TheScottBot/the-front-buttons/internal/brick"
	"github.com/TheScottBot/the-front-buttons/internal/bricks/tfii"
	"github.com/TheScottBot/the-front-buttons/internal/config"
	"github.com/TheScottBot/the-front-buttons/internal/editor"
	"github.com/TheScottBot/the-front-buttons/internal/layout"
	"github.com/TheScottBot/the-front-buttons/internal/presets"
	"github.com/TheScottBot/the-front-buttons/internal/render"
	"github.com/TheScottBot/the-front-buttons/internal/testsupport"
)

// bundledHarness is the editor harness with its gallery fed as cmd feeds it:
// the font's names and the drawn icons'.
func bundledHarness(t *testing.T) *editorHarness {
	t.Helper()

	harness := newHarness(t, nil)

	registry := harnessRegistry(t, nil)

	presetTable, presetError := presets.BuiltIn(registry)
	if presetError != nil {
		t.Fatal(presetError)
	}

	grid, gridError := layout.NewGrid(4, 8)
	if gridError != nil {
		t.Fatal(gridError)
	}

	options := harnessOptions(harness, harness.store, registry, presetTable, grid, previewRenderer(t),
		editor.ShortcutPlatformMac)
	options.Icons = render.BundledIcons{Font: galleryIcons{}}
	harness.handler = editor.NewHandler(options)

	return harness
}

// TestEditorIndependent_GalleryListsAndDrawsTheTfiiIcon: the Icons page lists
// tfii among the font's icons, a search finds it, and its picture is the drawn
// icon, not the missing marker.
func TestEditorIndependent_GalleryListsAndDrawsTheTfiiIcon(t *testing.T) {
	t.Parallel()

	harness := bundledHarness(t)

	if body := harness.get(t, "/icons").Body.String(); !strings.Contains(body, "name=tfii") {
		t.Errorf("want the gallery to list tfii, got:\n%s", body)
	}

	if body := harness.get(t, "/icons?q=tfii").Body.String(); !strings.Contains(body, "name=tfii") ||
		strings.Contains(body, "name=sword") {
		t.Errorf("want a search for tfii to find it alone, got:\n%s", body)
	}

	want := previewRenderer(t).Render(render.Appearance{Icon: render.TfiiIconName})
	if !testsupport.SameImage(previewImage(t, harness, "/icon.png?name=tfii"), want) {
		t.Error("want the gallery's tfii picture to be the drawn icon")
	}

	if response := harness.get(t, "/icon.png?name=TFII"); response.Code != http.StatusNotFound {
		t.Errorf("want a near name not found, got %d", response.Code)
	}
}

// TestEditorIndependent_SavesNoLinkForASearchKey: a form for a search key that
// also posts a url saves the key with its appearance only; nothing about the
// link reaches the file.
func TestEditorIndependent_SavesNoLinkForASearchKey(t *testing.T) {
	t.Parallel()

	harness := newHarness(t, nil)

	response := harness.post(t, "/key", url.Values{
		pageField: {"0"}, rowField: {"1"}, columnField: {"0"}, typeField: {"kind:" + tfii.SearchKindName},
		labelField: {"Find"}, "field.url": {"https://smuggled.test/"}, "url": {"https://smuggled.test/"},
	})
	if response.Code != http.StatusSeeOther {
		t.Fatalf("want the key saved, got %d: %s", response.Code, response.Body.String())
	}

	saved, readError := os.ReadFile(harness.configPath)
	if readError != nil {
		t.Fatal(readError)
	}

	if strings.Contains(string(saved), "smuggled.test") {
		t.Fatalf("want no link saved, got:\n%s", saved)
	}

	var found bool

	for _, key := range harness.onDisk(t).Pages[0].Keys {
		if key.Kind == tfii.SearchKindName {
			found = true

			if appearance, _ := brick.AppearanceOf(key.Parameters); appearance.Label != "Find" {
				t.Errorf("want the label saved, got %+v", appearance)
			}
		}
	}

	if !found {
		t.Fatal("want the search key saved")
	}
}

// TestEditorIndependent_PreviewsAnIconOfTheKeysOwn: a search key given an icon
// or icon file of its own is previewed with that, not tfii's.
func TestEditorIndependent_PreviewsAnIconOfTheKeysOwn(t *testing.T) {
	t.Parallel()

	harness := newHarness(t, nil)
	harness.replaceFile(t, `schema_version: 1
pages:
  - name: Work
    keys:
      - row: 0
        column: 0
        kind: tfii_search
        parameters:
          icon: sword
`)

	tfiiKey := previewRenderer(t).Render(render.Appearance{Icon: render.TfiiIconName})
	if testsupport.SameImage(previewImage(t, harness, "/preview.png?page=0&row=0&column=0"), tfiiKey) {
		t.Error("want the key's own icon previewed, got tfii's")
	}
}

// TestEditorIndependent_StoredConfigurationSurvivesTheEditor: a file holding a
// search key loads in the editor and the page shows it.
func TestEditorIndependent_StoredConfigurationSurvivesTheEditor(t *testing.T) {
	t.Parallel()

	harness := newHarness(t, nil)
	harness.replaceFile(t, tfiiConfiguration)

	if _, isRejection := any(harness.store.LastRejection()).(*config.RejectionError); isRejection {
		t.Fatalf("want the file accepted, got %v", harness.store.LastRejection())
	}

	if response := harness.get(t, firstPagePath); response.Code != http.StatusOK {
		t.Fatalf("want the page shown, got %d", response.Code)
	}
}
