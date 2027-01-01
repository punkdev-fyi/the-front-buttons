package render

import (
	"image"
	"image/color"
	"math"
	"slices"

	"golang.org/x/image/vector"
)

// circleSegments is how many straight edges approximate a circle; at key sizes
// more are invisible.
const circleSegments = 48

// glyphBox is the square a status glyph is drawn in, with shapes given in unit
// coordinates from 0 to 1 across it.
type glyphBox struct {
	destination *image.RGBA
	left        float32
	top         float32
	size        float32
}

func (box glyphBox) point(unitX float64, unitY float64) (float32, float32) {
	return box.left + float32(unitX)*box.size, box.top + float32(unitY)*box.size
}

func (box glyphBox) newRasterizer() *vector.Rasterizer {
	bounds := box.destination.Bounds()

	return vector.NewRasterizer(bounds.Dx(), bounds.Dy())
}

func (box glyphBox) fill(rasterizer *vector.Rasterizer, colour color.RGBA) {
	rasterizer.Draw(box.destination, box.destination.Bounds(), image.NewUniform(colour), image.Point{X: 0, Y: 0})
}

// polygon adds a solid closed polygon through unit points given as x, y pairs.
func (box glyphBox) polygon(rasterizer *vector.Rasterizer, unitPoints ...float64) {
	box.windPolygon(rasterizer, true, unitPoints)
}

// windPolygon adds a polygon wound one way for a solid shape and the other way
// for a hole. Overlapping solid shapes must share a winding, or the rasteriser
// subtracts one from the other and leaves a seam where they overlap, which is
// what the first TE4 contact sheet showed where a stroke met its round end.
func (box glyphBox) windPolygon(rasterizer *vector.Rasterizer, solid bool, unitPoints []float64) {
	if (signedArea(unitPoints) > 0) != solid {
		unitPoints = reversedPoints(unitPoints)
	}

	startX, startY := box.point(unitPoints[0], unitPoints[1])
	rasterizer.MoveTo(startX, startY)

	for pointIndex := 2; pointIndex+1 < len(unitPoints); pointIndex += 2 {
		pointX, pointY := box.point(unitPoints[pointIndex], unitPoints[pointIndex+1])
		rasterizer.LineTo(pointX, pointY)
	}

	rasterizer.ClosePath()
}

// circle adds a circle; clockwise true makes it solid, false makes it a hole
// when it lies inside another shape.
func (box glyphBox) circle(rasterizer *vector.Rasterizer, centreX, centreY, radius float64, clockwise bool) {
	unitPoints := make([]float64, 0, circleSegments*2)

	for segment := range circleSegments {
		angle := 2 * math.Pi * float64(segment) / circleSegments
		if !clockwise {
			angle = -angle
		}

		unitPoints = append(unitPoints, centreX+radius*math.Cos(angle), centreY+radius*math.Sin(angle))
	}

	box.windPolygon(rasterizer, clockwise, unitPoints)
}

// signedArea is the shoelace area of a polygon given as x, y pairs; its sign is
// the polygon's winding.
func signedArea(unitPoints []float64) float64 {
	area := 0.0
	pointCount := len(unitPoints) / 2

	for pointIndex := range pointCount {
		nextIndex := (pointIndex + 1) % pointCount
		area += unitPoints[2*pointIndex]*unitPoints[2*nextIndex+1] - unitPoints[2*nextIndex]*unitPoints[2*pointIndex+1]
	}

	return area / 2
}

func reversedPoints(unitPoints []float64) []float64 {
	reversed := make([]float64, 0, len(unitPoints))
	for pointIndex := len(unitPoints) - 2; pointIndex >= 0; pointIndex -= 2 {
		reversed = append(reversed, unitPoints[pointIndex], unitPoints[pointIndex+1])
	}

	return reversed
}

// stroke adds a thick line between two unit points with round ends.
func (box glyphBox) stroke(rasterizer *vector.Rasterizer, fromX, fromY, toX, toY, thickness float64) {
	length := math.Hypot(toX-fromX, toY-fromY)
	normalX := -(toY - fromY) / length * thickness / 2
	normalY := (toX - fromX) / length * thickness / 2

	box.polygon(rasterizer,
		fromX+normalX, fromY+normalY, toX+normalX, toY+normalY,
		toX-normalX, toY-normalY, fromX-normalX, fromY-normalY)
	box.circle(rasterizer, fromX, fromY, thickness/2, true)
	box.circle(rasterizer, toX, toY, thickness/2, true)
}

// The status glyphs. Each is a different shape, so statuses are told apart with
// no colour at all (datum 0.16), and a different word is drawn beneath.

const glyphStrokeThickness = 0.16

func drawSuccessGlyph(box glyphBox, colour color.RGBA) {
	rasterizer := box.newRasterizer()
	box.stroke(rasterizer, 0.14, 0.52, 0.40, 0.78, glyphStrokeThickness)
	box.stroke(rasterizer, 0.40, 0.78, 0.88, 0.22, glyphStrokeThickness)
	box.fill(rasterizer, colour)
}

func drawFailureGlyph(box glyphBox, colour color.RGBA) {
	rasterizer := box.newRasterizer()
	box.stroke(rasterizer, 0.18, 0.18, 0.82, 0.82, glyphStrokeThickness)
	box.stroke(rasterizer, 0.82, 0.18, 0.18, 0.82, glyphStrokeThickness)
	box.fill(rasterizer, colour)
}

func drawInProgressGlyph(box glyphBox, colour color.RGBA) {
	rasterizer := box.newRasterizer()
	for _, centreX := range []float64{0.17, 0.50, 0.83} {
		box.circle(rasterizer, centreX, 0.5, 0.13, true)
	}

	box.fill(rasterizer, colour)
}

func drawQueuedGlyph(box glyphBox, colour color.RGBA) {
	rasterizer := box.newRasterizer()
	box.polygon(rasterizer, 0.18, 0.10, 0.82, 0.10, 0.50, 0.50)
	box.polygon(rasterizer, 0.50, 0.50, 0.82, 0.90, 0.18, 0.90)
	box.fill(rasterizer, colour)
}

func drawCancelledGlyph(box glyphBox, colour color.RGBA) {
	rasterizer := box.newRasterizer()
	box.circle(rasterizer, 0.5, 0.5, 0.44, true)
	box.circle(rasterizer, 0.5, 0.5, 0.30, false)
	box.stroke(rasterizer, 0.22, 0.22, 0.78, 0.78, glyphStrokeThickness*0.85)
	box.fill(rasterizer, colour)
}

func drawErrorGlyph(box glyphBox, colour color.RGBA, background color.RGBA) {
	rasterizer := box.newRasterizer()
	box.polygon(rasterizer, 0.50, 0.06, 0.96, 0.92, 0.04, 0.92)
	box.fill(rasterizer, colour)

	mark := box.newRasterizer()
	box.polygon(mark, 0.45, 0.32, 0.55, 0.32, 0.53, 0.64, 0.47, 0.64)
	box.circle(mark, 0.5, 0.78, 0.06, true)
	box.fill(mark, background)
}

func drawMissingIconGlyph(box glyphBox, colour color.RGBA) {
	rasterizer := box.newRasterizer()
	box.polygon(rasterizer, 0.10, 0.10, 0.90, 0.10, 0.90, 0.90, 0.10, 0.90)
	box.windPolygon(rasterizer, false, []float64{0.18, 0.18, 0.18, 0.82, 0.82, 0.82, 0.82, 0.18})
	box.stroke(rasterizer, 0.18, 0.82, 0.82, 0.18, glyphStrokeThickness*0.5)
	box.fill(rasterizer, colour)
}

func drawChevronGlyph(box glyphBox, colour color.RGBA, pointsLeft bool) {
	rasterizer := box.newRasterizer()
	tipX, tailX := 0.28, 0.72

	if !pointsLeft {
		tipX, tailX = tailX, tipX
	}

	box.stroke(rasterizer, tailX, 0.12, tipX, 0.5, glyphStrokeThickness)
	box.stroke(rasterizer, tipX, 0.5, tailX, 0.88, glyphStrokeThickness)
	box.fill(rasterizer, colour)
}

// roundedSquare adds a square with rounded corners, inset from the box's edges
// by inset on every side.
func (box glyphBox) roundedSquare(rasterizer *vector.Rasterizer, inset float64, cornerRadius float64) {
	const cornerSegments = circleSegments / 4

	low, high := inset+cornerRadius, 1-inset-cornerRadius
	corners := [][3]float64{{high, high, 0}, {low, high, math.Pi / 2}, {low, low, math.Pi}, {high, low, 3 * math.Pi / 2}}
	unitPoints := make([]float64, 0, 2*len(corners)*(cornerSegments+1))

	for _, corner := range corners {
		for segment := 0; segment <= cornerSegments; segment++ {
			angle := corner[2] + math.Pi/2*float64(segment)/cornerSegments
			unitPoints = append(unitPoints,
				corner[0]+cornerRadius*math.Cos(angle), corner[1]+cornerRadius*math.Sin(angle))
		}
	}

	box.polygon(rasterizer, unitPoints...)
}

// rectangle adds a solid rectangle between two unit corners.
func (box glyphBox) rectangle(rasterizer *vector.Rasterizer, left, top, right, bottom float64) {
	box.polygon(rasterizer, left, top, right, top, right, bottom, left, bottom)
}

// The tfii icon, as tfii's own tray icon draws it (tfii's specification,
// section 13), so the key and the tray read as one family. The tile's corner
// radius is 22% of its side and its outline a sixteenth, at least one pixel.
// The interrobang's stroke is a tenth of the side, as Thyme's clock hands are;
// it runs from 15% to 85% of the side; the gap either side of the bar inside
// the hook is 12%, never narrower than a stroke; and the hook is seven tenths
// as tall as it is wide, leaving the bar to show alone beneath it.
const (
	tfiiCornerRadius     = 0.22
	tfiiOutlineDivisor   = 16
	tfiiStrokeDivisor    = 10
	tfiiGlyphTop         = 0.15
	tfiiGlyphBottom      = 0.85
	tfiiCounter          = 0.12
	tfiiHookHeightToWide = 0.7
	// The hook's right side stops curving at the direction falling 4 in 7
	// below its centre, about 30 degrees, and a straight neck turns from there
	// into the bar.
	tfiiNeckFall = 4.0
	tfiiNeckRun  = 7.0
)

// drawThymeTile fills the box with the tile tfii's icon and the application's
// own share: near black violet, rounded, and edged in violet.
func drawThymeTile(box glyphBox) {
	sizePixels := math.Round(float64(box.size))
	outline := math.Max(1, math.Round(sizePixels/tfiiOutlineDivisor)) / sizePixels

	edge := box.newRasterizer()
	box.roundedSquare(edge, 0, tfiiCornerRadius)
	box.fill(edge, rgb(thymeOutlinePacked))

	tile := box.newRasterizer()
	box.roundedSquare(tile, outline, tfiiCornerRadius-outline)
	box.fill(tile, rgb(thymePanelPacked))
}

// drawTfiiIcon draws tfii's icon filling the box: a near black violet tile
// edged in violet, and on it a neon violet interrobang drawn as shapes, never
// from a font: a question mark's hook, an exclamation mark's bar that is also
// the question mark's stem, and one dot beneath. The straight strokes are
// measured in whole pixels, so they sit on pixel edges and stay sharp.
func drawTfiiIcon(box glyphBox) {
	sizePixels := math.Round(float64(box.size))
	pixels := func(count float64) float64 { return count / sizePixels }

	drawThymeTile(box)

	strokePixels := math.Max(1, math.Round(sizePixels/tfiiStrokeDivisor))
	stroke := pixels(strokePixels)
	// Half a stroke, at least a pixel: the gap over the dot, how far the bar
	// rises above the hook, and how far the hook's left end reaches below its
	// centre.
	step := pixels(math.Ceil(strokePixels / 2))
	stemLeft := pixels(math.Ceil((sizePixels - strokePixels) / 2))
	stemTop := pixels(math.Round(sizePixels * tfiiGlyphTop))
	dotBottom := pixels(math.Round(sizePixels * tfiiGlyphBottom))
	dotTop := dotBottom - stroke
	counter := math.Max(pixels(math.Round(sizePixels*tfiiCounter)), stroke)

	mark := box.newRasterizer()
	box.rectangle(mark, stemLeft, stemTop, stemLeft+stroke, dotTop-step)
	box.rectangle(mark, stemLeft, dotTop, stemLeft+stroke, dotBottom)
	box.tfiiHook(mark, tfiiHookShape{
		centreX: stemLeft + stroke/2, top: stemTop + step,
		halfWidth: stroke/2 + counter + stroke, stroke: stroke, step: step,
	})
	box.fill(mark, rgb(thymeTextPacked))
}

// tfiiHookShape places the interrobang's hook, in unit coordinates: the outer
// edge's half width, its top, the bar's centre line it is centred on, and the
// stroke and step it is drawn with.
type tfiiHookShape struct {
	centreX   float64
	top       float64
	halfWidth float64
	stroke    float64
	step      float64
}

// tfiiHook adds the hook: the upper part of an elliptical ring centred on the
// bar. On the left it ends a step below the ring's centre, cut flat, so its
// free end points down and to the left with a gap to the bar and no bowl
// closing there. On the right it comes down to about 30 degrees below the
// centre, and a straight neck turns from there into the bar at the hook's
// bottom.
func (box glyphBox) tfiiHook(rasterizer *vector.Rasterizer, hook tfiiHookShape) {
	outerWidth, outerHeight := hook.halfWidth, hook.halfWidth*tfiiHookHeightToWide
	innerWidth, innerHeight := outerWidth-hook.stroke, outerHeight-hook.stroke
	centreY := hook.top + outerHeight

	// The right end lies on one line through the centre for both edges,
	// measured as if the outer edge were a circle.
	rightOuter := 2*math.Pi + math.Atan2(tfiiNeckFall, tfiiNeckRun)
	rightInner := 2*math.Pi + math.Atan2(tfiiNeckFall*outerHeight/innerHeight, tfiiNeckRun*outerWidth/innerWidth)
	// The left end is cut flat, a step below the centre on both edges.
	leftOuter := math.Pi - math.Asin(hook.step/outerHeight)
	leftInner := math.Pi - math.Asin(math.Min(hook.step/innerHeight, 1))

	edgePoints := func(halfWidth, halfHeight, from, to float64) []float64 {
		segments := int(math.Ceil(circleSegments * (to - from) / (2 * math.Pi)))
		points := make([]float64, 0, 2*(segments+1))

		for segment := 0; segment <= segments; segment++ {
			angle := from + (to-from)*float64(segment)/float64(segments)
			points = append(points, hook.centreX+halfWidth*math.Cos(angle), centreY+halfHeight*math.Sin(angle))
		}

		return points
	}

	outer := edgePoints(outerWidth, outerHeight, leftOuter, rightOuter)
	inner := edgePoints(innerWidth, innerHeight, leftInner, rightInner)
	box.polygon(rasterizer, append(slices.Clone(outer), reversedPoints(inner)...)...)

	// The neck runs straight from the ring's right end, taking the whole of
	// its cut edge, to a stroke wide end on the bar's centre at the hook's
	// bottom, where the bar takes over. Starting from the cut edge itself, the
	// neck's sides carry on from the ring's, with no corner of the ring left
	// standing proud of the neck as a notch.
	box.polygon(rasterizer, tfiiNeck(outer, inner, hook.centreX, centreY+outerHeight-hook.stroke/2, hook.stroke)...)
}

// tfiiNeck is the hook's neck as a polygon: from the ring's outer and inner end
// points, the last of each edge's points, to the two corners of a stroke wide
// end centred on the bar, square to the neck, the outer edge meeting the lower
// corner so the sides do not cross.
func tfiiNeck(outer []float64, inner []float64, endX float64, endY float64, stroke float64) []float64 {
	outerEndX, outerEndY := outer[len(outer)-2], outer[len(outer)-1]
	innerEndX, innerEndY := inner[len(inner)-2], inner[len(inner)-1]
	startX, startY := (outerEndX+innerEndX)/2, (outerEndY+innerEndY)/2
	length := math.Hypot(endX-startX, endY-startY)
	acrossX, acrossY := -(endY-startY)/length*stroke/2, (endX-startX)/length*stroke/2

	if acrossY < 0 {
		acrossX, acrossY = -acrossX, -acrossY
	}

	return []float64{
		outerEndX, outerEndY, endX + acrossX, endY + acrossY,
		endX - acrossX, endY - acrossY, innerEndX, innerEndY,
	}
}
