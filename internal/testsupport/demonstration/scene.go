package demonstration

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"math"

	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/gomedium"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

// The drawn deck's measurements, in pixels. Each key is shown at the size the
// program draws it.
const (
	deckColumns  = 8
	deckRows     = 4
	keyPixels    = 96
	keyGap       = 16
	keyRadius    = 10
	deckMargin   = 30
	deckPadding  = 34
	deckRadius   = 30
	deckWidth    = deckColumns*keyPixels + (deckColumns-1)*keyGap + 2*deckPadding
	deckHeight   = deckRows*keyPixels + (deckRows-1)*keyGap + 2*deckPadding
	stripHeight  = 62
	sceneWidth   = deckWidth + 2*deckMargin
	sceneHeight  = deckHeight + 2*deckMargin + stripHeight
	captionSize  = 25
	captionLine  = 40
	touchRadius  = 25
	touchLine    = 3
	dotsPerInch  = 72
	opaque       = 0xff
	halves       = 2
	redShift     = 16
	greenShift   = 8
	touchOpacity = 0x40
)

// The drawn deck's colours, as 0xRRGGBB.
const (
	deskColour    = 0x3b3f63
	edgeColour    = 0x08090d
	deckColour    = 0x1a1b22
	stripColour   = 0x12131c
	captionColour = 0xf894f8
)

func packed(colour uint32) color.RGBA {
	return color.RGBA{
		R: uint8(colour >> redShift & opaque),
		G: uint8(colour >> greenShift & opaque),
		B: uint8(colour & opaque),
		A: opaque,
	}
}

//nolint:ireturn // the font library gives its faces as an interface
func captionFace() (font.Face, error) {
	parsed, parseError := opentype.Parse(gomedium.TTF)
	if parseError != nil {
		return nil, fmt.Errorf("reading the caption's font: %w", parseError)
	}

	face, faceError := opentype.NewFace(parsed, &opentype.FaceOptions{
		Size: captionSize, DPI: dotsPerInch, Hinting: font.HintingFull,
	})
	if faceError != nil {
		return nil, fmt.Errorf("sizing the caption's font: %w", faceError)
	}

	return face, nil
}

// drawDeck draws what never changes: the deck without its keys, and the
// strip the caption goes on.
func drawDeck() *image.RGBA {
	scene := image.NewRGBA(image.Rect(0, 0, sceneWidth, sceneHeight))
	fillRectangle(scene, scene.Bounds(), packed(deskColour))

	body := image.Rect(deckMargin, deckMargin, deckMargin+deckWidth, deckMargin+deckHeight)
	fillRounded(scene, body, deckRadius, image.NewUniform(packed(edgeColour)))
	fillRounded(scene, body.Inset(touchLine), deckRadius-touchLine, image.NewUniform(packed(deckColour)))
	fillRectangle(scene, image.Rect(0, sceneHeight-stripHeight, sceneWidth, sceneHeight), packed(stripColour))

	return scene
}

// drawScene draws a moment's keys, the touch and the caption on a copy of the
// deck.
func drawScene(deckAlone *image.RGBA, moment Moment, face font.Face) *image.RGBA {
	scene := image.NewRGBA(deckAlone.Bounds())
	copy(scene.Pix, deckAlone.Pix)

	for key, picture := range moment.Keys {
		fillRounded(scene, keyPlace(key), keyRadius, picture)
	}

	if moment.Touched != noKey {
		place := keyPlace(moment.Touched)
		middle := place.Min.Add(image.Pt(keyPixels, keyPixels).Div(halves))
		edge := color.RGBA{R: opaque, G: opaque, B: opaque, A: opaque}
		inside := color.RGBA{R: touchOpacity, G: touchOpacity, B: touchOpacity, A: touchOpacity}
		fillCircle(scene, middle.X, middle.Y, touchRadius, inside)
		strokeCircle(scene, middle, touchRadius, touchLine, edge)
	}

	writer := font.Drawer{
		Dst: scene, Src: image.NewUniform(packed(captionColour)), Face: face,
		Dot: fixed.P(deckMargin, sceneHeight-stripHeight+captionLine),
	}
	writer.DrawString(moment.Caption)

	return scene
}

// keyPlace is where a key is, counted from the top left along each row.
func keyPlace(key int) image.Rectangle {
	corner := image.Pt(
		deckMargin+deckPadding+key%deckColumns*(keyPixels+keyGap),
		deckMargin+deckPadding+key/deckColumns*(keyPixels+keyGap),
	)

	return image.Rectangle{Min: corner, Max: corner.Add(image.Pt(keyPixels, keyPixels))}
}

// shape is a mask with soft edges: how far a point is inside it, in pixels.
type shape struct {
	area   image.Rectangle
	inside func(x float64, y float64) float64
}

func (shape) ColorModel() color.Model       { return color.AlphaModel }
func (shape shape) Bounds() image.Rectangle { return shape.area }
func (shape shape) At(x int, y int) color.Color {
	const half = 0.5

	coverage := min(max(shape.inside(float64(x)+half, float64(y)+half)+half, 0), 1)

	return color.Alpha{A: uint8(math.Round(coverage * opaque))}
}

func fillRounded(destination *image.RGBA, area image.Rectangle, radius float64, source image.Image) {
	middleX, middleY := float64(area.Min.X+area.Max.X)/halves, float64(area.Min.Y+area.Max.Y)/halves
	straightX, straightY := float64(area.Dx())/halves-radius, float64(area.Dy())/halves-radius
	mask := shape{area: area, inside: func(x float64, y float64) float64 {
		beyondX, beyondY := math.Abs(x-middleX)-straightX, math.Abs(y-middleY)-straightY
		outside := math.Hypot(max(beyondX, 0), max(beyondY, 0)) + min(max(beyondX, beyondY), 0)

		return radius - outside
	}}
	drawThrough(destination, mask, source)
}

func fillCircle(destination *image.RGBA, x int, y int, radius int, colour color.RGBA) {
	area := image.Rect(x-radius-1, y-radius-1, x+radius+1, y+radius+1)
	mask := shape{area: area, inside: func(pointX float64, pointY float64) float64 {
		return float64(radius) - math.Hypot(pointX-float64(x), pointY-float64(y))
	}}
	drawThrough(destination, mask, image.NewUniform(colour))
}

func strokeCircle(destination *image.RGBA, middle image.Point, radius int, width float64, colour color.RGBA) {
	reach := radius + int(width)
	area := image.Rect(middle.X-reach, middle.Y-reach, middle.X+reach, middle.Y+reach)
	mask := shape{area: area, inside: func(x float64, y float64) float64 {
		return width/halves - math.Abs(math.Hypot(x-float64(middle.X), y-float64(middle.Y))-float64(radius))
	}}
	drawThrough(destination, mask, image.NewUniform(colour))
}

func fillRectangle(destination draw.Image, area image.Rectangle, colour color.RGBA) {
	draw.Draw(destination, area, image.NewUniform(colour), image.Pt(0, 0), draw.Src)
}

func drawMask(destination draw.Image, area image.Rectangle, mask image.Image, colour color.RGBA) {
	draw.DrawMask(destination, area, image.NewUniform(colour), image.Pt(0, 0), mask, mask.Bounds().Min, draw.Over)
}

// drawThrough draws a source through a shape, the source's top left at the
// shape's.
func drawThrough(destination *image.RGBA, mask shape, source image.Image) {
	draw.DrawMask(destination, mask.area, source, source.Bounds().Min, mask, mask.area.Min, draw.Over)
}
