package render_test

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/png"
	"testing"

	"github.com/TheScottBot/the-front-buttons/internal/render"
)

// appIconSizes are the sizes in pixels macOS asks an application's icon for.
var appIconSizes = []int{16, 32, 64, 128, 256, 512, 1024} //nolint:gochecknoglobals // a fixed list

// The application's icon uses tfii's colours, so the two read as a pair
// (SPECIFICATION_SYSTEM.md, section 8).
func iconPixel(icon image.Image, x int, y int) color.RGBA {
	pixel, _ := color.RGBAModel.Convert(icon.At(x, y)).(color.RGBA)

	return pixel
}

// TestAppIcon_IsNineKeysWithThreeLitOnARimmedTile reads each size where the
// specification says what is there: the middle of each key, the rim and the
// corner outside it.
func TestAppIcon_IsNineKeysWithThreeLitOnARimmedTile(t *testing.T) {
	t.Parallel()

	for _, size := range appIconSizes {
		icon := render.AppIcon(size)

		if icon.Bounds() != image.Rect(0, 0, size, size) {
			t.Fatalf("%d: want a square of that size, got %v", size, icon.Bounds())
		}

		if got := iconPixel(icon, 0, 0); got.A != 0 {
			t.Errorf("%d: want the corner clear, got %v", size, got)
		}

		if got := iconPixel(icon, size/2, 0); got != tfiiOutline {
			t.Errorf("%d: want the rim at the top, got %v", size, got)
		}

		checkIconKeys(t, icon, size)
	}
}

// checkIconKeys looks at each key's middle, its edge and the tile beside it.
func checkIconKeys(t *testing.T, icon image.Image, size int) {
	t.Helper()

	lit := map[int]bool{1: true, 5: true, 6: true}

	keys := render.AppIconKeys(size)
	if len(keys) != 9 {
		t.Fatalf("%d: want nine keys, got %d", size, len(keys))
	}

	for index, key := range keys {
		want := tfiiTile
		if lit[index] {
			want = tfiiInk
		}

		centre := key.Min.Add(key.Size().Div(2))
		if got := iconPixel(icon, centre.X, centre.Y); got != want {
			t.Errorf("%d: key %d: want %v in its middle, got %v", size, index+1, want, got)
		}

		if got := iconPixel(icon, centre.X, key.Min.Y); got != tfiiInk {
			t.Errorf("%d: key %d: want its edge drawn, got %v", size, index+1, got)
		}

		if got := iconPixel(icon, key.Max.X, centre.Y); got != tfiiTile {
			t.Errorf("%d: key %d: want the tile beside it, got %v", size, index+1, got)
		}
	}
}

// rawIconPictures are the two smallest pictures, which macOS reads as raw
// colour. It shows noise for a PNG there, as iconutil does.
var rawIconPictures = map[string]int{"ic04": 16, "ic05": 32} //nolint:gochecknoglobals // a fixed table

// iconFilePicture reads one picture as macOS does: the two smallest are the
// letters ARGB and then each channel packed in turn, and the rest are PNGs.
func iconFilePicture(t *testing.T, name string, content []byte) image.Image {
	t.Helper()

	if name == "icp4" || name == "icp5" {
		t.Fatalf("%q: macOS shows noise for this one", name)
	}

	size, raw := rawIconPictures[name]
	if !raw {
		picture, pictureError := png.Decode(bytes.NewReader(content))
		if pictureError != nil {
			t.Fatalf("%q: %v", name, pictureError)
		}

		return picture
	}

	if string(content[:4]) != "ARGB" {
		t.Fatalf("%q: want raw colour, got %q", name, content[:4])
	}

	// A count under 128 is followed by that many bytes and one more; any other
	// repeats the next byte, 125 times fewer than the count.
	channels := make([]byte, 0, 4*size*size)

	for rest := content[4:]; len(rest) > 0; {
		count := int(rest[0])
		if count < 0x80 {
			channels = append(channels, rest[1:count+2]...)
			rest = rest[count+2:]
		} else {
			channels = append(channels, bytes.Repeat(rest[1:2], count-125)...)
			rest = rest[2:]
		}
	}

	if len(channels) != 4*size*size {
		t.Fatalf("%q: want four channels of %d, got %d bytes", name, size*size, len(channels))
	}

	picture := image.NewNRGBA(image.Rect(0, 0, size, size))
	for index := range size * size {
		picture.SetNRGBA(index%size, index/size, color.NRGBA{
			A: channels[index],
			R: channels[size*size+index],
			G: channels[2*size*size+index],
			B: channels[3*size*size+index],
		})
	}

	return picture
}

// TestAppIconFile_HoldsEverySizeDrawnAfresh reads the file as macOS does: a
// header giving its length, then a picture for each size.
func TestAppIconFile_HoldsEverySizeDrawnAfresh(t *testing.T) {
	t.Parallel()

	file, fileError := render.AppIconFile()
	if fileError != nil {
		t.Fatal(fileError)
	}

	if string(file[:4]) != "icns" || int(binary.BigEndian.Uint32(file[4:8])) != len(file) {
		t.Fatalf("want an icns header giving the length %d, got %q", len(file), file[:8])
	}

	held := map[int]bool{}

	for rest := file[8:]; len(rest) > 0; {
		length := int(binary.BigEndian.Uint32(rest[4:8]))

		picture := iconFilePicture(t, string(rest[:4]), rest[8:length])
		size := picture.Bounds().Dx()
		held[size] = true

		drawn := render.AppIcon(size)
		for index := range size * size {
			x, y := index%size, index/size
			if got, want := iconPixel(picture, x, y), iconPixel(drawn, x, y); want.A == 0xff && got != want {
				t.Fatalf("%q: at %d, %d: want %v as drawn at %d, got %v", rest[:4], x, y, want, size, got)
			}
		}

		rest = rest[length:]
	}

	for _, size := range appIconSizes {
		if !held[size] {
			t.Errorf("want a picture of %d pixels", size)
		}
	}
}
