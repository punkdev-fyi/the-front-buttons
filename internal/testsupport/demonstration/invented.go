package demonstration

import (
	"context"
	"errors"
	"fmt"
	"image"
	"image/color"

	"github.com/TheScottBot/the-front-buttons/internal/pipeline"
	"github.com/TheScottBot/the-front-buttons/internal/platform"
	"github.com/TheScottBot/the-front-buttons/internal/render/tablericons"
)

// HeldApplication is the invented application whose key is held.
const HeldApplication = "com.example.teapot"

// The sizes the invented pictures are drawn at, in pixels.
const (
	iconPixels      = 128
	iconGlyphPixels = 92
	coverPixels     = 192
)

var errNotInvented = errors.New("not one of the demonstration's")

// inventedApplication is an application's icon: a glyph on its colour.
type inventedApplication struct {
	glyph  string
	colour uint32
}

//nolint:mnd // a table of colours, each said once
func inventedApplications() map[string]inventedApplication {
	return map[string]inventedApplication{
		"com.example.mossmail": {glyph: "mail", colour: 0x2f7d5b},
		"com.example.pondchat": {glyph: "message-circle", colour: 0x1f6585},
		"com.example.inkpot":   {glyph: "feather", colour: 0x6a4bb0},
		"com.example.crumbly":  {glyph: "cookie", colour: 0x8a5a1f},
		HeldApplication:        {glyph: "teapot", colour: 0xa8431f},
	}
}

func inventedBadges() map[string]string {
	return map[string]string{"com.example.mossmail": "3", "com.example.pondchat": "12"}
}

// inventedIcons draws the invented applications' icons.
type inventedIcons struct {
	glyphs *tablericons.IconSet
}

func (icons inventedIcons) Icon(_ context.Context, identifier string) (image.Image, error) {
	application, found := inventedApplications()[identifier]
	if !found {
		return nil, fmt.Errorf("the icon of %s: %w", identifier, errNotInvented)
	}

	mask, drawn := icons.glyphs.IconMask(application.glyph, iconGlyphPixels)
	if !drawn {
		return nil, fmt.Errorf("the glyph %s: %w", application.glyph, errNotInvented)
	}

	icon := image.NewRGBA(image.Rect(0, 0, iconPixels, iconPixels))
	fillRectangle(icon, icon.Bounds(), packed(application.colour))

	bounds := mask.Bounds()
	offset := icon.Bounds().Size().Sub(bounds.Size()).Div(halves)
	drawMask(icon, bounds.Sub(bounds.Min).Add(offset), mask, color.RGBA{R: opaque, G: opaque, B: opaque, A: opaque})

	return icon, nil
}

// inventedRuns answers for the invented repositories, always the same.
type inventedRuns struct{}

func (inventedRuns) LatestRun(_ context.Context, query pipeline.Query) (pipeline.Result, error) {
	states := map[string]pipeline.State{
		"moss-and-fern/kettle":   pipeline.StateSuccess,
		"moss-and-fern/saucer":   pipeline.StateInProgress,
		"moss-and-fern/teaspoon": pipeline.StateFailure,
	}

	state, found := states[query.Repository]
	if !found {
		return pipeline.Result{}, fmt.Errorf("the runs of %s: %w", query.Repository, errNotInvented)
	}

	return pipeline.Result{
		Run: pipeline.Run{State: state, TargetURL: "https://runs.example"}, PollAfter: 0, FromCache: false,
	}, nil
}

// inventedPlayer is a music player that plays one invented record throughout.
type inventedPlayer struct{}

func (inventedPlayer) NowPlaying(context.Context) (platform.NowPlaying, error) {
	return platform.NowPlaying{Running: true, Playing: true, Artwork: inventedCover()}, nil
}

func (inventedPlayer) PlayPause(context.Context) error { return errNotInvented }
func (inventedPlayer) Previous(context.Context) error  { return errNotInvented }
func (inventedPlayer) Next(context.Context) error      { return errNotInvented }
func (inventedPlayer) Show(context.Context) error      { return errNotInvented }

// inventedCover is the record's cover: a low sun over two hills.
//
//nolint:mnd // a drawing: each number is a place, a size or a colour, said once
func inventedCover() image.Image {
	cover := image.NewRGBA(image.Rect(0, 0, coverPixels, coverPixels))
	fillRectangle(cover, cover.Bounds(), packed(0xf2a65a))
	fillCircle(cover, 118, 84, 42, packed(0xfbe8b8))
	fillCircle(cover, 40, 236, 120, packed(0xb5485d))
	fillCircle(cover, 168, 268, 124, packed(0x5d2e5f))

	return cover
}

// inventedKeyboard takes the shortcuts the keys would send. None is pressed.
type inventedKeyboard struct{}

func (inventedKeyboard) PressShortcut(context.Context, platform.Shortcut) error {
	return errNotInvented
}

func (inventedKeyboard) DescribeShortcut(platform.Shortcut) string { return "" }

func (inventedKeyboard) ForThisPlatform(pair platform.ShortcutPair) platform.Shortcut {
	return pair.Mac
}
