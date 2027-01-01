package demonstration

import (
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/gif"
	"math"
	"os"
	"slices"
	"time"
)

// paletteSize is the most colours a GIF's picture can have.
const paletteSize = 256

// bytesPerPixel is how many bytes a drawn pixel takes.
const bytesPerPixel = 4

// gifTick is what a GIF counts its delays in.
const gifTick = 10 * time.Millisecond

// Write draws the moments and writes them to a file as an animation that
// repeats without end.
func Write(path string, moments []Moment) error {
	face, faceError := captionFace()
	if faceError != nil {
		return faceError
	}

	deckAlone := drawDeck()

	scenes := make([]*image.RGBA, 0, len(moments))
	for _, moment := range moments {
		scenes = append(scenes, drawScene(deckAlone, moment, face))
	}

	animation := animate(scenes, moments)

	file, createError := os.Create(path) //nolint:gosec // the path scripts/record-demo.sh gives
	if createError != nil {
		return fmt.Errorf("creating the animation: %w", createError)
	}

	writeError := errors.Join(gif.EncodeAll(file, animation), file.Close())
	if writeError != nil {
		return fmt.Errorf("writing the animation: %w", writeError)
	}

	return nil
}

// animate gives every picture one palette, so nothing flickers, and keeps of
// each only the part that differs from the one before.
func animate(scenes []*image.RGBA, moments []Moment) *gif.GIF {
	palette := choosePalette(scenes)
	nearest := map[color.RGBA]uint8{}
	animation := &gif.GIF{
		Image: nil, Delay: nil, LoopCount: 0, Disposal: nil, BackgroundIndex: 0,
		Config: image.Config{ColorModel: palette, Width: sceneWidth, Height: sceneHeight},
	}

	for index, scene := range scenes {
		area := scene.Bounds()
		if index > 0 {
			area = changedArea(scenes[index-1], scene)
		}

		animation.Image = append(animation.Image, reduce(scene, area, palette, nearest))
		animation.Delay = append(animation.Delay, int(moments[index].Lasts/gifTick))
		animation.Disposal = append(animation.Disposal, gif.DisposalNone)
	}

	return animation
}

// changedArea is the smallest rectangle holding every difference, and one
// pixel when there is none, as a GIF's picture cannot be empty.
func changedArea(before *image.RGBA, after *image.RGBA) image.Rectangle {
	area := image.Rect(0, 0, 0, 0)
	bounds := after.Bounds()

	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			if before.RGBAAt(x, y) != after.RGBAAt(x, y) {
				area = area.Union(image.Rect(x, y, x+1, y+1))
			}
		}
	}

	if area.Empty() {
		return image.Rect(0, 0, 1, 1)
	}

	return area
}

// reduce draws part of a scene in the palette's colours, remembering the
// nearest to each colour met.
func reduce(
	scene *image.RGBA, area image.Rectangle, palette color.Palette, nearest map[color.RGBA]uint8,
) *image.Paletted {
	reduced := image.NewPaletted(area, palette)

	for row := area.Min.Y; row < area.Max.Y; row++ {
		for column := area.Min.X; column < area.Max.X; column++ {
			colour := scene.RGBAAt(column, row)

			index, known := nearest[colour]
			if !known {
				index = uint8(palette.Index(colour)) //nolint:gosec // a palette holds at most 256
				nearest[colour] = index
			}

			reduced.SetColorIndex(column, row, index)
		}
	}

	return reduced
}

// counted is a colour and how many pixels are drawn in it.
type counted struct {
	channels [3]float64
	count    float64
}

// group is colours that will share one of the palette's, the channel they are
// spread over most, and by how much.
type group struct {
	colours []counted
	means   [3]float64
	widest  int
	spread  float64
}

// choosePalette starts with every colour in one group and keeps splitting the
// most spread out group in two, at its average, until there are enough; each
// group gives its average.
func choosePalette(scenes []*image.RGBA) color.Palette {
	groups := []group{newGroup(countColours(scenes))}

	for len(groups) < paletteSize {
		index := 0

		for candidate := range groups {
			if groups[candidate].spread > groups[index].spread {
				index = candidate
			}
		}

		widest := groups[index]
		if widest.spread == 0 {
			break
		}

		var lower, upper []counted

		for _, colour := range widest.colours {
			if colour.channels[widest.widest] <= widest.means[widest.widest] {
				lower = append(lower, colour)
			} else {
				upper = append(upper, colour)
			}
		}

		groups[index] = newGroup(lower)
		groups = append(groups, newGroup(upper))
	}

	palette := make(color.Palette, 0, len(groups))

	for _, chosen := range groups {
		palette = append(palette, color.RGBA{
			R: uint8(math.Round(chosen.means[0])), G: uint8(math.Round(chosen.means[1])),
			B: uint8(math.Round(chosen.means[2])), A: opaque,
		})
	}

	return palette
}

// newGroup measures how far its colours are spread: the squared distance from
// the average, over every pixel.
func newGroup(colours []counted) group {
	measured := group{colours: colours, means: [3]float64{}, widest: 0, spread: 0}

	for channel := range measured.means {
		total, pixels := 0.0, 0.0
		for _, colour := range colours {
			total += colour.channels[channel] * colour.count
			pixels += colour.count
		}

		mean := total / pixels
		measured.means[channel] = mean

		spread := 0.0
		for _, colour := range colours {
			spread += (colour.channels[channel] - mean) * (colour.channels[channel] - mean) * colour.count
		}

		if spread > measured.spread && len(colours) > 1 {
			measured.widest, measured.spread = channel, spread
		}
	}

	return measured
}

// countColours counts the pixels of every colour in the scenes, in the order of
// the colours, so the same scenes always give the same palette.
func countColours(scenes []*image.RGBA) []counted {
	pixels := map[color.RGBA]int{}

	for _, scene := range scenes {
		for start := 0; start < len(scene.Pix); start += bytesPerPixel {
			pixels[color.RGBA{
				R: scene.Pix[start], G: scene.Pix[start+1], B: scene.Pix[start+2], A: opaque,
			}]++
		}
	}

	colours := make([]counted, 0, len(pixels))
	for colour, count := range pixels {
		colours = append(colours, counted{
			channels: [3]float64{float64(colour.R), float64(colour.G), float64(colour.B)}, count: float64(count),
		})
	}

	slices.SortFunc(colours, func(first counted, second counted) int {
		return slices.Compare(first.channels[:], second.channels[:])
	})

	return colours
}
