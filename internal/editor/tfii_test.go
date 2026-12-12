package editor_test

import (
	"regexp"
	"strings"
	"testing"

	"github.com/TheScottBot/the-front-buttons/internal/render"
	"github.com/TheScottBot/the-front-buttons/internal/testsupport"
)

// tfiiConfiguration has a tfii search key with no icon of its own, and one
// with a label.
const tfiiConfiguration = `schema_version: 1
pages:
  - name: Work
    keys:
      - row: 0
        column: 0
        kind: tfii_search
      - row: 0
        column: 1
        kind: tfii_search
        parameters:
          label: Search
`

// TestEditor_DrawerOffersTheTfiiSearchKey: the drawer lists tfii's search key
// among the bricks, saying what it does rather than asking for a link.
func TestEditor_DrawerOffersTheTfiiSearchKey(t *testing.T) {
	t.Parallel()

	body := newHarness(t, nil).get(t, firstPagePath).Body.String()

	search := regexp.MustCompile(`(?s)<li draggable="true" data-type="kind:tfii_search">.*?</li>`).FindString(body)
	if search == "" {
		t.Fatal("want tfii_search in the drawer")
	}

	if !strings.Contains(search, "tfii://summon") || strings.Contains(search, "<li>url") {
		t.Errorf("tfii_search: want what it opens said, and no url asked for, got %s", search)
	}
}

// TestEditor_PreviewsTheTfiiSearchKeyWithItsIcon: a search key with no icon
// of its own is previewed with tfii's interrobang, as the deck shows it.
func TestEditor_PreviewsTheTfiiSearchKeyWithItsIcon(t *testing.T) {
	t.Parallel()

	harness := newHarness(t, nil)
	harness.replaceFile(t, tfiiConfiguration)
	renderer := previewRenderer(t)

	for path, appearance := range map[string]render.Appearance{
		"/preview.png?page=0&row=0&column=0": {Icon: render.TfiiIconName},
		"/preview.png?page=0&row=0&column=1": {Label: "Search", Icon: render.TfiiIconName},
	} {
		if !testsupport.SameImage(previewImage(t, harness, path), renderer.Render(appearance)) {
			t.Errorf("%s: want the key previewed as %+v", path, appearance)
		}
	}
}
