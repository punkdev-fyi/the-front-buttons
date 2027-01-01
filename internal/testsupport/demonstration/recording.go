package demonstration

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/binary"
	"image"
	"image/jpeg"
	"log/slog"
	"testing"
	"testing/synctest"
	"time"

	"github.com/TheScottBot/the-front-buttons/internal/brick"
	"github.com/TheScottBot/the-front-buttons/internal/bricks/allbricks"
	"github.com/TheScottBot/the-front-buttons/internal/config"
	"github.com/TheScottBot/the-front-buttons/internal/daemon"
	"github.com/TheScottBot/the-front-buttons/internal/deck"
	"github.com/TheScottBot/the-front-buttons/internal/diagnostics"
	"github.com/TheScottBot/the-front-buttons/internal/presets"
	"github.com/TheScottBot/the-front-buttons/internal/render"
	"github.com/TheScottBot/the-front-buttons/internal/render/tablericons"
	"github.com/TheScottBot/the-front-buttons/internal/testsupport"
)

//go:embed demonstration.yaml
var configurationFile []byte

// The keys the story presses, counted from the top left along each row: the
// application's key, and the page marker, where the application's icon is on its
// own keys.
const (
	HeldKey   = 11
	MarkerKey = 0
	noKey     = -1
)

// The daemon runs on a clock the test moves, so the story takes as long in the
// animation as it would on a deck. sampling is how often the deck is looked at,
// as often as a held key's bar is redrawn.
const (
	sampling     = 50 * time.Millisecond
	settling     = 3 * time.Second
	pollInterval = time.Second
	readTimeout  = 10 * time.Millisecond
	brightness   = 100
)

// Where a picture's report holds its length, page and bytes.
const (
	reportCommand = 1
	reportKey     = 2
	reportIsLast  = 3
	reportLength  = 4
)

// Moment is what the deck showed for a while, what was touched and what is
// said of it.
type Moment struct {
	Keys    []*image.RGBA
	Touched int
	Caption string
	Lasts   time.Duration
}

// Recording is the story as the deck showed it, and the applications opened.
type Recording struct {
	Moments  []Moment
	Launched []string
}

// Record runs the daemon through the story against a deck that is not there.
func Record(t *testing.T) Recording {
	t.Helper()

	var recording Recording

	synctest.Test(t, func(t *testing.T) {
		recording = play(t)
	})

	return recording
}

// play holds the application's key until the deck shows its keys and presses its
// icon to go back, then does the same with the page marker and the dashboard.
//
//nolint:mnd // the story: each number is how long a part of it lasts, said once
func play(t *testing.T) Recording {
	t.Helper()

	model := deck.Models()[0]
	device := testsupport.NewDeckDeviceTestDouble(model)
	launches := testsupport.NewLaunchRecorder()

	// The dashboard shows the local time, so the story is told at the same one
	// wherever it is made.
	morning := time.Date(2027, time.January, 4, 9, 41, 0, 0, time.Local) //nolint:gosmopolitan // what the dashboard shows
	time.Sleep(time.Until(morning))

	stop := startDaemon(t, model, device, launches)
	stage := &stage{
		device: device, model: model, read: 0, payloads: map[int][]byte{},
		keys: make([]*image.RGBA, model.Rows*model.Columns), moments: nil,
	}

	time.Sleep(settling)

	const (
		holding   = "Hold an app's key"
		switched  = "The deck changes to that app's keys"
		returning = "Press its icon, top left, to go back"
		marking   = "Hold the page key"
		zoomed    = "Every page and app at once"
		leaving   = "Press it again to go back"
	)

	stage.show(t, 1600*time.Millisecond, noKey, "Your main page")
	stage.show(t, 700*time.Millisecond, noKey, holding)
	device.PressKeys(HeldKey)
	stage.show(t, 500*time.Millisecond, HeldKey, holding)
	stage.show(t, 300*time.Millisecond, HeldKey, switched)
	device.PressKeys()
	stage.show(t, 2100*time.Millisecond, noKey, switched)
	stage.show(t, 700*time.Millisecond, noKey, returning)
	// The deck goes back the moment a top left key is pressed, so the touch is
	// shown resting on it first.
	stage.show(t, 400*time.Millisecond, MarkerKey, returning)
	device.PressKeys(MarkerKey)
	stage.show(t, 200*time.Millisecond, MarkerKey, returning)
	device.PressKeys()
	stage.show(t, 1300*time.Millisecond, noKey, marking)
	device.PressKeys(MarkerKey)
	stage.show(t, 500*time.Millisecond, MarkerKey, marking)
	stage.show(t, 300*time.Millisecond, MarkerKey, zoomed)
	device.PressKeys()
	stage.show(t, 2600*time.Millisecond, noKey, zoomed)
	stage.show(t, 700*time.Millisecond, noKey, leaving)
	stage.show(t, 400*time.Millisecond, MarkerKey, leaving)
	device.PressKeys(MarkerKey)
	stage.show(t, 200*time.Millisecond, MarkerKey, leaving)
	device.PressKeys()
	stage.show(t, 1300*time.Millisecond, noKey, "And you are back")
	stop()

	return Recording{Moments: stage.moments, Launched: launches.Launched()}
}

// startDaemon starts the real daemon on the invented configuration, with the
// deck attached, and returns what stops it.
func startDaemon(
	t *testing.T, model deck.Model, device *testsupport.DeckDeviceTestDouble, launches *testsupport.LaunchRecorder,
) func() {
	t.Helper()

	registry := brick.NewRegistry()
	noError(t, allbricks.Register(registry))

	icons, iconsError := tablericons.Load()
	noError(t, iconsError)

	// The frame that evens out the deck's own domed keys is left off: there are
	// none here.
	renderer, rendererError := render.NewRenderer(model.Protocol.KeyPixels, icons)
	noError(t, rendererError)

	watcher := testsupport.NewDeckWatcherTestDouble()
	watcher.Attach("drawn", device)

	badges := testsupport.NewBadgesTestDouble()
	badges.Show(inventedBadges())

	// The name the invented repositories' keys give; nothing is signed in to.
	credentials := testsupport.NewCredentialStoreTestDouble()
	noError(t, credentials.WriteCredential("invented", "invented"))

	// Read only once the daemon has stopped.
	warnings := &bytes.Buffer{}
	logger := slog.New(slog.NewTextHandler(warnings,
		&slog.HandlerOptions{AddSource: false, Level: slog.LevelWarn, ReplaceAttr: nil}))

	var ports brick.Ports

	ports.ApplicationLauncher = testsupport.ApplicationLauncherTestDouble{Recorder: launches}
	ports.URLOpener = testsupport.URLOpenerTestDouble{Recorder: launches}
	ports.ShortcutPresser = inventedKeyboard{}
	ports.PipelineProvider = inventedRuns{}
	ports.MediaPlayer = inventedPlayer{}

	runner := daemon.New(daemon.Options{
		Watcher: watcher, Renderer: renderer, Registry: registry, Ports: ports,
		Logger: logger, PollInterval: pollInterval, ReadTimeout: readTimeout,
		Brightness: brightness, Counters: diagnostics.NewCounters(),
		CredentialStore: credentials,
		IconFiles:       nil, AppIcons: inventedIcons{glyphs: icons}, Activator: nil, Badges: badges,
		Mirror: nil, PageMemory: nil,
	})

	configurations := make(chan config.Configuration, 1)
	configurations <- inventedConfiguration(t, model, registry)

	runContext, cancel := context.WithCancel(t.Context())
	done := make(chan error, 1)

	go func() { done <- runner.Run(runContext, configurations) }()

	return func() {
		cancel()
		noError(t, <-done)

		if warnings.Len() != 0 {
			t.Fatalf("want every key drawn with nothing wrong, got:\n%s", warnings)
		}
	}
}

// inventedConfiguration reads the demonstration's file as the program would.
func inventedConfiguration(t *testing.T, model deck.Model, registry *brick.Registry) config.Configuration {
	t.Helper()

	grid, gridError := model.Grid()
	noError(t, gridError)

	presetTable, presetsError := presets.BuiltIn(registry)
	noError(t, presetsError)

	configuration, decodeError := config.NewDecoder(registry, presetTable, grid).Decode(configurationFile)
	noError(t, decodeError)

	return configuration
}

func noError(t *testing.T, failure error) {
	t.Helper()

	if failure != nil {
		t.Fatal(failure)
	}
}

// stage watches the deck and keeps what it showed.
type stage struct {
	device   *testsupport.DeckDeviceTestDouble
	model    deck.Model
	read     int
	payloads map[int][]byte
	keys     []*image.RGBA
	moments  []Moment
}

// show lets time pass, looking at the deck as it goes. A look that finds
// nothing new makes the moment before it last longer.
func (stage *stage) show(t *testing.T, lasts time.Duration, touched int, caption string) {
	t.Helper()

	for shown := time.Duration(0); shown < lasts; shown += sampling {
		synctest.Wait()

		changed := stage.look(t)
		last := len(stage.moments) - 1

		if changed || last < 0 || stage.moments[last].Touched != touched || stage.moments[last].Caption != caption {
			stage.moments = append(stage.moments, Moment{
				Keys: append([]*image.RGBA(nil), stage.keys...), Touched: touched, Caption: caption, Lasts: 0,
			})
			last++
		}

		time.Sleep(sampling)

		stage.moments[last].Lasts += sampling
	}
}

// look takes in every picture sent to the deck since the last look, and says
// whether any key looks different.
func (stage *stage) look(t *testing.T) bool {
	t.Helper()

	writes := stage.device.Writes()
	protocol := stage.model.Protocol
	changed := false

	for _, report := range writes[stage.read:] {
		if report[0] != protocol.ImageReportID || report[reportCommand] != protocol.ImageCommand {
			continue
		}

		key := int(report[reportKey])
		length := int(binary.LittleEndian.Uint16(report[reportLength:]))
		start := protocol.ImageHeaderLength
		stage.payloads[key] = append(stage.payloads[key], report[start:start+length]...)

		if report[reportIsLast] == 1 {
			picture := upright(t, stage.payloads[key])
			stage.payloads[key] = nil
			changed = changed || stage.keys[key] == nil || !bytes.Equal(stage.keys[key].Pix, picture.Pix)
			stage.keys[key] = picture
		}
	}

	stage.read = len(writes)

	return changed
}

// upright turns a picture sent to the deck the right way up: the deck is sent
// every picture upside down.
func upright(t *testing.T, payload []byte) *image.RGBA {
	t.Helper()

	sent, decodeError := jpeg.Decode(bytes.NewReader(payload))
	noError(t, decodeError)

	bounds := sent.Bounds()
	turned := image.NewRGBA(image.Rect(0, 0, bounds.Dx(), bounds.Dy()))

	for row := range bounds.Dy() {
		for column := range bounds.Dx() {
			turned.Set(column, row, sent.At(bounds.Max.X-1-column, bounds.Max.Y-1-row))
		}
	}

	return turned
}
