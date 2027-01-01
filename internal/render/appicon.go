package render

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"slices"
)

// The application's icon is the banner's mark, nine keys with three lit, on
// the tile tfii's icon uses (SPECIFICATION_SYSTEM.md, section 8). A key is a
// fifth of the side, with a line and a gap of a twenty fifth between, all in
// whole pixels so they stay sharp when small.
const (
	appIconColumns      = 3
	appIconKeyShare     = 0.2
	appIconLineShare    = 0.04
	appIconCornerRadius = 0.22
	appIconSmallestEven = 32
)

// appIconLit are the keys drawn lit, counted from nought along each row.
//
//nolint:gochecknoglobals // a fixed table, built once
var appIconLit = map[int]bool{1: true, 5: true, 6: true}

// appIconPictures are the pictures macOS looks for in an icon file, by the
// name the format gives each, with its size in pixels. The names ending 11 to
// 14 are the ones for displays with two pixels to the point. The two smallest
// are raw colour: macOS shows noise for a PNG of those.
//
//nolint:gochecknoglobals // a fixed table, built once
var appIconPictures = []struct {
	name   string
	size   int
	encode func(picture *image.RGBA) ([]byte, error)
}{
	{"ic04", 16, rawIconPicture},
	{"ic05", 32, rawIconPicture},
	{"ic07", 128, pngIconPicture},
	{"ic08", 256, pngIconPicture},
	{"ic09", 512, pngIconPicture},
	{"ic10", 1024, pngIconPicture},
	{"ic11", 32, pngIconPicture},
	{"ic12", 64, pngIconPicture},
	{"ic13", 256, pngIconPicture},
	{"ic14", 512, pngIconPicture},
}

// AppIconKeys gives where each key of the icon is drawn at a size in pixels,
// along each row from the top left.
func AppIconKeys(size int) []image.Rectangle {
	side := float64(size)
	gap := appIconLine(size)
	key := int(math.Round(side * appIconKeyShare))

	// An even key puts the keys exactly in the middle; at the smallest size
	// there is no pixel to spare for it.
	if size >= appIconSmallestEven {
		key += key % 2 //nolint:mnd // even
	}

	first := (size - appIconColumns*key - (appIconColumns-1)*gap) / 2 //nolint:mnd // half
	keys := make([]image.Rectangle, 0, appIconColumns*appIconColumns)

	for index := range appIconColumns * appIconColumns {
		left := first + index%appIconColumns*(key+gap)
		top := first + index/appIconColumns*(key+gap)
		keys = append(keys, image.Rect(left, top, left+key, top+key))
	}

	return keys
}

// appIconLine is the width of a key's outline, and of the gap between keys.
func appIconLine(size int) int {
	return max(1, int(math.Round(float64(size)*appIconLineShare)))
}

// AppIcon draws the application's icon at a size in pixels.
func AppIcon(size int) *image.RGBA {
	icon := image.NewRGBA(image.Rect(0, 0, size, size))
	drawThymeTile(glyphBox{destination: icon, left: 0, top: 0, size: float32(size)})

	line := appIconLine(size)

	for index, key := range AppIconKeys(size) {
		box := glyphBox{
			destination: icon,
			left:        float32(key.Min.X),
			top:         float32(key.Min.Y),
			size:        float32(key.Dx()),
		}

		edge := box.newRasterizer()
		box.roundedSquare(edge, 0, appIconCornerRadius)
		box.fill(edge, rgb(thymeTextPacked))

		if appIconLit[index] {
			continue
		}

		inset := float64(line) / float64(key.Dx())
		middle := box.newRasterizer()
		box.roundedSquare(middle, inset, math.Max(0, appIconCornerRadius-inset))
		box.fill(middle, rgb(thymePanelPacked))
	}

	return icon
}

// AppIconFile gives the icon as the file macOS reads, holding a picture drawn
// afresh at each size. The format is the four letters icns and the whole
// length, then for each picture its name, its length with these eight bytes,
// and the picture.
func AppIconFile() ([]byte, error) {
	var pictures bytes.Buffer

	for _, picture := range appIconPictures {
		encoded, encodeError := picture.encode(AppIcon(picture.size))
		if encodeError != nil {
			return nil, fmt.Errorf("drawing the icon at %d pixels: %w", picture.size, encodeError)
		}

		pictures.Write(iconFilePart(picture.name, encoded))
	}

	return iconFilePart("icns", pictures.Bytes()), nil
}

// iconFilePart gives a name, the length including both, and the content.
func iconFilePart(name string, content []byte) []byte {
	const headerBytes = 8

	part := make([]byte, 0, headerBytes+len(content))
	part = append(part, name...)
	part = binary.BigEndian.AppendUint32(part, uint32(headerBytes+len(content))) //nolint:gosec // a small picture

	return append(part, content...)
}

func pngIconPicture(picture *image.RGBA) ([]byte, error) {
	var encoded bytes.Buffer

	encodeError := png.Encode(&encoded, picture)
	if encodeError != nil {
		return nil, fmt.Errorf("encoding as PNG: %w", encodeError)
	}

	return encoded.Bytes(), nil
}

// rawIconPicture gives the letters ARGB and then the opacity, red, green and
// blue of every pixel in turn, in runs of up to 128 bytes, each after a byte
// one less than its length. The format can pack repeats too, which pictures
// this small do not need.
func rawIconPicture(picture *image.RGBA) ([]byte, error) {
	const longestRun = 128

	pixels := picture.Bounds().Dx() * picture.Bounds().Dy()
	channels := [4][]byte{}

	for index := range pixels {
		width := picture.Bounds().Dx()
		// The format keeps colour apart from opacity, as NRGBA does.
		pixel, _ := color.NRGBAModel.Convert(picture.At(index%width, index/width)).(color.NRGBA)

		for channel, value := range [4]byte{pixel.A, pixel.R, pixel.G, pixel.B} {
			channels[channel] = append(channels[channel], value)
		}
	}

	encoded := []byte("ARGB")

	for _, channel := range channels {
		for run := range slices.Chunk(channel, longestRun) {
			encoded = append(encoded, byte(len(run)-1)) //nolint:gosec // a run is at most 128
			encoded = append(encoded, run...)
		}
	}

	return encoded, nil
}
