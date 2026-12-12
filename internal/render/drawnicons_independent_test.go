package render_test

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/TheScottBot/the-front-buttons/internal/render"
)

// previewDirectoryVariable names a directory the icon previews are written to,
// when set, so a person can compare them with tfii's tray icon by eye.
const previewDirectoryVariable = "TFB_TFII_PREVIEW_DIR"

// The XL's framing, as cmd builds the deck's renderer (internal/deck/model.go):
// a 96 pixel key with an 82 pixel content square.
const (
	xlKeyPixels     = 96
	xlContentPixels = 82
	xlContentLeft   = 8
	xlContentTop    = 9
	xlContentBulge  = 1.5
	xlContentCorner = 6
)

// brightThreshold splits the violets, and their blended edges, from the tile.
const brightThreshold = 0x85

// independentKeySizes covers the renderer's whole range, the XL's content
// square and key, and sizes other Stream Decks use.
func independentKeySizes() []int {
	return []int{48, 64, 72, 80, 82, 96, 100, 120, 144, 200, 256, 512}
}

// neighbourSteps are the four steps to a pixel's edge neighbours.
func neighbourSteps() []image.Point {
	return []image.Point{{X: 1, Y: 0}, {X: -1, Y: 0}, {X: 0, Y: 1}, {X: 0, Y: -1}}
}

// pixelGrid is a rendered key read once into colours, row by row.
type pixelGrid [][]color.RGBA

func gridOf(key image.Image) pixelGrid {
	bounds := key.Bounds()
	grid := make(pixelGrid, bounds.Dy())

	for row := range grid {
		grid[row] = make([]color.RGBA, bounds.Dx())

		for column := range grid[row] {
			grid[row][column], _ = color.RGBAModel.Convert(key.At(bounds.Min.X+column, bounds.Min.Y+row)).(color.RGBA)
		}
	}

	return grid
}

func (grid pixelGrid) contains(point image.Point) bool {
	return point.Y >= 0 && point.X >= 0 && point.Y < len(grid) && point.X < len(grid[0])
}

func (grid pixelGrid) bright(point image.Point) bool {
	pixel := grid[point.Y][point.X]

	return pixel.R > brightThreshold && pixel.B > brightThreshold
}

// region is one 4 connected set of pixels: its bounds and which colours of
// tfii's it holds exactly.
type region struct {
	bounds       image.Rectangle
	holdsOutline bool
	holdsInk     bool
}

// fill gathers the region of pixels sharing start's brightness, marking each
// in seen.
func (grid pixelGrid) fill(start image.Point, seen map[image.Point]bool) region {
	wantBright := grid.bright(start)
	found := region{
		bounds: image.Rectangle{Min: start, Max: start.Add(image.Point{X: 1, Y: 1})}, holdsOutline: false, holdsInk: false,
	}
	pending := []image.Point{start}
	seen[start] = true

	for len(pending) > 0 {
		current := pending[len(pending)-1]
		pending = pending[:len(pending)-1]
		found.bounds = found.bounds.Union(image.Rectangle{Min: current, Max: current.Add(image.Point{X: 1, Y: 1})})
		found.holdsOutline = found.holdsOutline || grid[current.Y][current.X] == tfiiOutline
		found.holdsInk = found.holdsInk || grid[current.Y][current.X] == tfiiInk

		for _, step := range neighbourSteps() {
			next := current.Add(step)
			if grid.contains(next) && !seen[next] && grid.bright(next) == wantBright {
				seen[next] = true
				pending = append(pending, next)
			}
		}
	}

	return found
}

// glyphRegions returns the bright regions holding the interrobang's colour.
// A region holding both the ink and the outline is the glyph touching the
// outline, and is reported. Faint blended corners of a one pixel outline at
// the smallest sizes may split the outline into several regions; they hold
// no ink, so they are left out.
func (grid pixelGrid) glyphRegions(t *testing.T, name string) []region {
	t.Helper()

	seen := map[image.Point]bool{}

	var glyph []region

	for row := range grid {
		for column := range grid[row] {
			point := image.Point{X: column, Y: row}
			if seen[point] || !grid.bright(point) {
				continue
			}

			found := grid.fill(point, seen)
			if found.holdsInk && found.holdsOutline {
				t.Errorf("%s: want the glyph apart from the outline", name)
			}

			if found.holdsInk {
				glyph = append(glyph, found)
			}
		}
	}

	return glyph
}

// inkWidth counts the bright pixels of a row within some columns.
func (grid pixelGrid) inkWidth(row int, columns image.Rectangle) int {
	width := 0

	for column := columns.Min.X; column < columns.Max.X; column++ {
		if grid.bright(image.Point{X: column, Y: row}) {
			width++
		}
	}

	return width
}

// checkInterrobangShape checks one rendered tfii icon: a mark of hook and bar
// and a dot apart from it beneath; the bar rising alone above the hook; and the
// hook's bowl open on the left, its counter reaching the space beside the dot.
func checkInterrobangShape(t *testing.T, name string, key image.Image) {
	t.Helper()

	grid := gridOf(key)

	glyph := grid.glyphRegions(t, name)
	if len(glyph) != 2 {
		t.Errorf("%s: want the mark and the dot apart, got %d glyph regions", name, len(glyph))

		return
	}

	mark, dot := glyph[0].bounds, glyph[1].bounds
	if mark.Dy() < dot.Dy() {
		mark, dot = dot, mark
	}

	if dot.Min.Y <= mark.Max.Y || dot.Min.X < mark.Min.X || dot.Max.X > mark.Max.X {
		t.Errorf("%s: want the dot beneath the mark, dot %v, mark %v", name, dot, mark)
	}

	// The mark's top row is the bar alone, no wider than the dot and a blended
	// pixel either side; lower down the hook is much wider.
	if top := grid.inkWidth(mark.Min.Y, mark); top > dot.Dx()+2 {
		t.Errorf("%s: want the bar alone at the top, %d wide against a %d dot", name, top, dot.Dx())
	}

	if crown := grid.inkWidth(mark.Min.Y+mark.Dy()/4, mark); crown < 3*dot.Dx() {
		t.Errorf("%s: want the hook much wider than the bar, %d against a %d dot", name, crown, dot.Dx())
	}

	checkHookOpenOnTheLeft(t, name, grid, mark, dot)
}

// checkHookOpenOnTheLeft finds the dark counter just left of the bar inside
// the hook, a third of the way down the mark, and checks it joins, through
// dark pixels, the space beside the dot: the hook's free end leaves a gap, so
// the bowl never closes.
func checkHookOpenOnTheLeft(t *testing.T, name string, grid pixelGrid, mark image.Rectangle, dot image.Rectangle) {
	t.Helper()

	row := mark.Min.Y + mark.Dy()/3
	counter := image.Point{X: -1, Y: row}

	for column := dot.Min.X - 1; column > mark.Min.X; column-- {
		if !grid.bright(image.Point{X: column, Y: row}) {
			counter.X = column

			break
		}
	}

	if counter.X < 0 {
		t.Errorf("%s: want a counter left of the bar on row %d", name, row)

		return
	}

	reached := map[image.Point]bool{}
	grid.fill(counter, reached)

	if beside := (image.Point{X: dot.Min.X - 2, Y: (dot.Min.Y + dot.Max.Y) / 2}); !reached[beside] {
		t.Errorf("%s: want the hook open on the left, its counter joined to the space beside the dot", name)
	}
}

// checkTfiiColours checks the tile, outline and interrobang are each drawn in
// their exact colour.
func checkTfiiColours(t *testing.T, name string, key image.Image) {
	t.Helper()

	for colourName, colour := range map[string]color.RGBA{
		"tile": tfiiTile, "outline": tfiiOutline, "interrobang": tfiiInk,
	} {
		if countPixels(key, key.Bounds(), func(pixel color.RGBA) bool { return pixel == colour }) == 0 {
			t.Errorf("%s: want the %s in %v", name, colourName, colour)
		}
	}
}

// TestRenderIndependent_TfiiIconHoldsItsShapeAtEverySize: at every key size
// tried, and framed as on the XL, the icon keeps its three colours and its
// shape: an open hook, a bar above it, and a separate dot.
func TestRenderIndependent_TfiiIconHoldsItsShapeAtEverySize(t *testing.T) {
	t.Parallel()

	previewDirectory := os.Getenv(previewDirectoryVariable)

	for _, size := range independentKeySizes() {
		renderer, rendererError := render.NewRenderer(size, iconSetTestDouble{})
		if rendererError != nil {
			t.Fatalf("%d: %v", size, rendererError)
		}

		key := renderer.Render(render.Appearance{Icon: render.TfiiIconName})
		name := strconv.Itoa(size) + " pixels"

		checkTfiiColours(t, name, key)
		checkInterrobangShape(t, name, key)
		writePreview(t, previewDirectory, "tfii_"+strconv.Itoa(size)+".png", key)
	}

	framed, framedError := render.NewFramedRenderer(xlKeyPixels, iconSetTestDouble{}, render.Inset{
		Left: xlContentLeft, Top: xlContentTop, ContentPixels: xlContentPixels,
		Bulge: xlContentBulge, CornerRadius: xlContentCorner,
	})
	if framedError != nil {
		t.Fatal(framedError)
	}

	deckKey := framed.Render(render.Appearance{Icon: render.TfiiIconName})
	checkTfiiColours(t, "framed XL", deckKey)
	checkInterrobangShape(t, "framed XL", deckKey)

	writePreview(t, previewDirectory, "tfii_xl_framed.png", deckKey)
	writePreview(t, previewDirectory, "tfii_xl_labelled.png",
		framed.Render(render.Appearance{Label: "Search", Icon: render.TfiiIconName}))
	writePreview(t, previewDirectory, "tfii_xl_error.png",
		framed.Render(render.Appearance{Icon: render.TfiiIconName, ErrorReason: "open_failed"}))
}

// TestRenderIndependent_TfiiIconKeepsItsColoursOnAnyBackground: a key's own
// background changes the key around the tile, never the tile, outline or mark.
func TestRenderIndependent_TfiiIconKeepsItsColoursOnAnyBackground(t *testing.T) {
	t.Parallel()

	renderer := newTestRenderer(t)
	plain := renderer.Render(render.Appearance{Icon: render.TfiiIconName})

	for _, background := range []color.RGBA{
		{R: 0xff, G: 0xff, B: 0xff, A: 0xff}, tfiiInk, tfiiTile,
	} {
		key := renderer.Render(render.Appearance{Icon: render.TfiiIconName, Background: background})

		for _, colour := range []color.RGBA{tfiiTile, tfiiOutline, tfiiInk} {
			want := countPixels(plain, plain.Bounds(), func(pixel color.RGBA) bool { return pixel == colour })
			got := countPixels(key, key.Bounds(), func(pixel color.RGBA) bool { return pixel == colour })

			if got < want {
				t.Errorf("background %v: want at least %d pixels of %v, got %d", background, want, colour, got)
			}
		}
	}
}

// TestRenderIndependent_OnlyTheExactNameDrawsTheTfiiIcon: the drawn icon is
// found by its exact name only; a near name is a missing icon, never tfii's;
// and an icon image of the key's own wins over the name.
func TestRenderIndependent_OnlyTheExactNameDrawsTheTfiiIcon(t *testing.T) {
	t.Parallel()

	renderer := newTestRenderer(t)
	missing := renderer.Render(render.Appearance{Icon: unknownIconName})
	isOutline := func(pixel color.RGBA) bool { return pixel == tfiiOutline }

	for _, nearName := range []string{"TFII", "Tfii", "tfii ", " tfii", "tfii-search", "tfii_search"} {
		key := renderer.Render(render.Appearance{Icon: nearName})
		if countPixels(key, key.Bounds(), isOutline) != 0 {
			t.Errorf("%q: want no tfii icon drawn", nearName)
		}

		if differingCount(luminanceMask(key, key.Bounds()), luminanceMask(missing, missing.Bounds())) != 0 {
			t.Errorf("%q: want the missing icon marker", nearName)
		}
	}

	ownImage := image.NewUniform(color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff})
	ownPicture := image.NewRGBA(image.Rect(0, 0, 8, 8))

	for row := range 8 {
		for column := range 8 {
			ownPicture.Set(column, row, ownImage.C)
		}
	}

	key := renderer.Render(render.Appearance{Icon: render.TfiiIconName, IconImage: ownPicture})
	if countPixels(key, key.Bounds(), isOutline) != 0 {
		t.Error("want the key's own icon image drawn in place of tfii's")
	}
}

// writePreview writes a key to a directory as a PNG, when a directory is set.
func writePreview(t *testing.T, directory string, fileName string, key image.Image) {
	t.Helper()

	if directory == "" {
		return
	}

	path := filepath.Join(directory, fileName)

	file, createError := os.Create(path) //nolint:gosec // a directory the tester chose
	if createError != nil {
		t.Fatal(createError)
	}

	encodeError := png.Encode(file, key)
	closeError := file.Close()

	if encodeError != nil || closeError != nil {
		t.Fatal(encodeError, closeError)
	}
}
