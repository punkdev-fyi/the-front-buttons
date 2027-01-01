This is for the lions living in the wiry frames of my peripherals' bodies

![the-front-buttons: A Stream Deck XL, without Elgato's software](docs/banner.svg)

# The Front Buttons

Your Elgato Stream Deck XL, driven straight over USB by one small Go daemon,
with no Elgato software. Set it up from a web editor on your own machine.

<p align="center">
<img src="docs/images/the-front-buttons-demo.gif" alt="A Stream Deck XL shows a main page of apps, links, build results and music. The key for an app called Teapot is held, a pink bar fills along it, and the whole deck changes to Teapot's own keys, such as Run, Debug and Commit. Pressing Teapot's icon, top left, brings the main page back. Then the Page 1 key, top left, is held, and the deck shows the time, every page and every app with keys of its own, until Page 1 is pressed again">
</p>

<p align="center"><em>A demonstration with invented apps, pages, repositories, badges and music, at an
invented time. The keys and what they do are the program's own; the deck around
them, the touch and the captions are drawn.</em></p>

- **Keys that do things:** open sites and apps, send shortcuts, show GitHub
  Actions runs, play Spotify, dim the deck, and more.
- **App screens:** hold an app's key and the deck switches to that app's own
  keys, such as Build and Debug for a JetBrains IDE, sessions for Claude or
  Copilot's suggestions for VS Code. The app's icon, top left, takes you back.
- **Badges:** an app's Dock badge, such as unread messages, shows on its key.
- **Pages:** the bottom corners page back and forward; live keys keep updating
  while hidden.
- **Moves between machines:** dock the deck to another computer and it
  repaints the moment it arrives.

Runs on macOS (Apple silicon), tested on the deck. Windows (amd64) is built and
tested in CI, and runs on a Windows machine with the deck.

## Run it

You need Go 1.27.5 and nothing else: there is no C in the project, so no C
compiler. Close Elgato's own software first.

```bash
CGO_ENABLED=0 go run ./cmd/the-front-buttons
```

To have it start at login on macOS:

```bash
scripts/build-macos.sh
```

```bash
scripts/install-macos.sh ./the-front-buttons
```

Windows, and the macOS permission for key presses, are in
[docs/SETUP.md](docs/SETUP.md).

## Set it up

Press an `open_editor` key on the deck, or run:

```bash
"$HOME/Library/Application Support/the-front-buttons/bin/The Front Buttons.app/Contents/MacOS/the-front-buttons" -open-editor
```

## More

| | |
|---|---|
| [docs/SETUP.md](docs/SETUP.md) | Running, starting at login, macOS permissions and signing |
| [docs/CONFIGURATION.md](docs/CONFIGURATION.md) | The configuration file, app screens, badges, icons, credentials |
| [docs/EDITOR.md](docs/EDITOR.md) | The editor and its sessions |
| [docs/BRICKS.md](docs/BRICKS.md) | Every brick and preset, and their fields |
| [docs/SPECIFICATION.md](docs/SPECIFICATION.md) | The specification: the contract of what it is, and the files that make it up |
| [SECURITY.md](SECURITY.md) | What it does and does not do, and what it trusts |
| [PRIVACY.md](PRIVACY.md) | What it stores and sends |
| [TESTING.md](TESTING.md) | Running the checks, every suite and gate |
| [CHANGELOG.md](CHANGELOG.md) | What has changed |

## Working on it

This runs every check the git hooks run, and needs a POSIX shell, which Git for
Windows includes:

```bash
./build.sh
```

Turn the git hooks on once per clone:

```bash
git config core.hooksPath .githooks
```

They run `build.sh` before each commit and push. They also want commit messages
written as `type(scope): summary` with a short body, refuse attribution lines,
and push only `main` and tags.

### With mise

[mise](https://mise.jdx.dev) is optional. It fetches the right Go and gives each job
one command. Install it with `brew install mise`, then run `mise trust` here once.

| Command | What it does |
|---|---|
| `mise run check` | Every check, then the build |
| `mise run hooks` | Turns on the git hooks |
| `mise run build` | Builds the program, on macOS |
| `mise run install` | Builds it, then installs it on this Mac and starts it, after asking |
| `mise run demo` | Makes the demonstration at the top of this page again |

Each task only calls a script. The linters stay with `tools/go.mod`, which Go reads.
On Windows, use the scripts in [docs/SETUP.md](docs/SETUP.md).

## Where it came from

Written from the project specification, [docs/SPECIFICATION.md](docs/SPECIFICATION.md),
and the author's engineering datum, version 3.1. The Stream Deck protocol is read from the open source
python-elgato-streamdeck library; the commit read, and everything else the work
rests on, is recorded in `docs/evaluation/ACTUAL_CONTRACT_EVALUATION.md`.
Vendored files are listed with their digests in `PROVENANCE.md`.
