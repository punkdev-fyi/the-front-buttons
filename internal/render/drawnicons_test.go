package render_test

import (
	"image/color"
	"slices"
	"testing"

	"github.com/TheScottBot/the-front-buttons/internal/render"
)

// tfii's icon colours, from its Thyme theme (tfii's specification, section 13):
// the tile, its outline and the interrobang.
var (
	tfiiTile    = color.RGBA{R: 0x12, G: 0x13, B: 0x1c, A: 0xff} //nolint:gochecknoglobals // a fixed colour
	tfiiOutline = color.RGBA{R: 0xf5, G: 0x9e, B: 0xf3, A: 0xff} //nolint:gochecknoglobals // a fixed colour
	tfiiInk     = color.RGBA{R: 0xf8, G: 0x94, B: 0xf8, A: 0xff} //nolint:gochecknoglobals // a fixed colour
)

// TestRender_DrawsTheTfiiIconInItsOwnColours: the tfii icon is drawn by the
// renderer itself, not read from the icon font, so it shows even with an icon
// set that does not know it, and in its own colours rather than the key's
// foreground: a dark tile, a violet outline and a neon violet interrobang.
func TestRender_DrawsTheTfiiIconInItsOwnColours(t *testing.T) {
	t.Parallel()

	renderer := newTestRenderer(t)
	key := renderer.Render(render.Appearance{Icon: render.TfiiIconName})
	missing := renderer.Render(render.Appearance{Icon: unknownIconName})

	for name, colour := range map[string]color.RGBA{"tile": tfiiTile, "outline": tfiiOutline, "interrobang": tfiiInk} {
		if countPixels(key, key.Bounds(), func(pixel color.RGBA) bool { return pixel == colour }) == 0 {
			t.Errorf("want the %s drawn in %v", name, colour)
		}
	}

	if differingCount(luminanceMask(key, key.Bounds()), luminanceMask(missing, missing.Bounds())) == 0 {
		t.Error("want the tfii icon, not the missing icon marker")
	}
}

// TestRender_DrawsTheInterrobangAsOneMarkAboveItsDot: the mark is a question
// mark's hook and stem with an exclamation mark's bar through the stem,
// sharing one dot, so down the key's middle there is ink, then the tile, then
// the dot, then the tile again.
func TestRender_DrawsTheInterrobangAsOneMarkAboveItsDot(t *testing.T) {
	t.Parallel()

	key := newTestRenderer(t).Render(render.Appearance{Icon: render.TfiiIconName})
	middle := key.Bounds().Dx() / 2

	var runs []bool

	for y := range key.Bounds().Dy() {
		pixel, _ := color.RGBAModel.Convert(key.At(middle, y)).(color.RGBA)

		switch pixel {
		case tfiiInk, tfiiTile:
			if inked := pixel == tfiiInk; len(runs) == 0 || runs[len(runs)-1] != inked {
				runs = append(runs, inked)
			}
		}
	}

	// From the top: the tile, the bar and stem, the tile, the dot, the tile.
	if want := []bool{false, true, false, true, false}; !slices.Equal(runs, want) {
		t.Fatalf("want the tile, the bar and stem, the tile, the dot and the tile down the middle, got %v", runs)
	}
}

// TestRender_TfiiIconMatchesItsGoldenImage: alone, as the key shows it, and
// over a label.
func TestRender_TfiiIconMatchesItsGoldenImage(t *testing.T) {
	t.Parallel()

	renderer := newTestRenderer(t)

	compareWithGolden(t, "tfii_icon", renderer.Render(render.Appearance{Icon: render.TfiiIconName}))
	compareWithGolden(t, "tfii_icon_with_label",
		renderer.Render(render.Appearance{Label: "Search", Icon: render.TfiiIconName}))
}

// fontIconName is an icon the font test doubles name.
const fontIconName = "sword"

// fontCatalogueTestDouble names two icons, as the icon font would.
type fontCatalogueTestDouble struct{}

func (fontCatalogueTestDouble) Names() []string { return []string{fontIconName, "dragon"} }

// TestBundledIcons_ListsTheFontsIconsAndTheDrawnOnes: the editor's gallery
// lists every icon a key can name, the font's and those drawn here.
func TestBundledIcons_ListsTheFontsIconsAndTheDrawnOnes(t *testing.T) {
	t.Parallel()

	names := render.BundledIcons{Font: fontCatalogueTestDouble{}}.Names()

	for _, want := range []string{fontIconName, "dragon", render.TfiiIconName} {
		if !slices.Contains(names, want) {
			t.Errorf("want %s listed, got %v", want, names)
		}
	}

	if !slices.Contains(render.DrawnIconNames(), render.TfiiIconName) {
		t.Errorf("want %s among the drawn icons, got %v", render.TfiiIconName, render.DrawnIconNames())
	}
}

// repeatingCatalogueTestDouble names an icon twice, and one the renderer
// draws.
type repeatingCatalogueTestDouble struct{}

func (repeatingCatalogueTestDouble) Names() []string {
	return []string{fontIconName, render.TfiiIconName, fontIconName}
}

// TestBundledIcons_ListsEachNameOnce: a name the font repeats, or shares with
// a drawn icon, is listed once, so the gallery never shows it twice.
func TestBundledIcons_ListsEachNameOnce(t *testing.T) {
	t.Parallel()

	names := render.BundledIcons{Font: repeatingCatalogueTestDouble{}}.Names()
	if want := []string{fontIconName, render.TfiiIconName}; !slices.Equal(names, want) {
		t.Fatalf("want %v, got %v", want, names)
	}
}
