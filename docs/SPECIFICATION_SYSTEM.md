# The Front Buttons Specification: configuration and the system

Part of the contract in [SPECIFICATION.md](SPECIFICATION.md), which lists every
file and applies the engineering datum. Written on 1 January 2027 from what the
software does. It covers the configuration file, how the system's libraries are
called, secrets, the network, the log, installing and the command line.

## 1. System libraries: purego, and no C

This is an implementation detail, held here on purpose. It decides what anyone
needs to build the software, what code runs inside it, and how every macOS
feature reaches the system, and going back on it would undo all three.

- **MUST NOT** hold any C or Objective-C, import `"C"`, or depend on a module that needs
  cgo. hidapi and go-hid, which the first versions used, are gone.
- **MUST** build, test and run with `CGO_ENABLED=0`, so Go is the only tool needed.
  Installed builds are made that way.
- **MUST** call macOS through purego, `github.com/ebitengine/purego`. That covers the deck
  itself, through IOKit, and key presses, the Accessibility check, the clipboard,
  bringing applications forward, quitting them, Dock badges, window cycling and
  application icons.
- **MUST** call Windows through its own DLLs with `golang.org/x/sys/windows`: hid.dll and
  setupapi.dll for the deck. purego is not used there, as Go can already call a
  DLL without C.
- **MUST** keep purego to three packages: `internal/platform/objcbridge`,
  `internal/platform/systemadapter` and `internal/deck/hidtransport`. purego does
  not check a C function's signature, so a mistake there can crash the daemon.
- **MUST** open libraries by their fixed system paths, never from configuration or the
  environment.
- **MUST** find every function, class and selector before first using it, and report the
  feature as unavailable when one is missing, rather than crash.
- **MUST** open the deck for this process alone on macOS.

Checked by: a repository check that refuses `import "C"` in any package, the
linter's rule on where purego may be imported, and a build of both systems with
cgo off.

## 2. Configuration file

- **MUST** read one YAML file for each machine, `config.yaml`, in the person's own
  application support folder on macOS and roaming application data on Windows.
- **MUST** accept exactly these fields:

| Where | Field | Required | Holds |
|---|---|---|---|
| Top | `schema_version` | yes | 1 |
| Top | `pages` | yes | Up to 64 pages |
| Top | `world_clocks` | no | One to four clocks, each a `label` and a `zone` |
| Top | `navigation_background` | no | A colour written `#RRGGBB` |
| Top | `platform_bridge` | no | `purego` only. It does nothing, and is accepted so that older files load |
| Page | `name` | yes | 1 to 24 characters |
| Page | `application` | no | The application the page is a screen of, up to 512 characters |
| Page | `keys` | yes | The page's keys; an empty list for a page with none |
| Key | `row`, `column` | yes | 0 to 3 from the top, 0 to 7 from the left |
| Key | `kind` with `parameters`, or `preset` with `fields` | yes | Exactly one of the two |

- **MUST** refuse a file with any problem as a whole, keep the last good configuration
  running, and say why in the log and the editor, with one of these reasons:
  `too_large`, `malformed`, `unsupported_version`, `unknown_field`, `unknown_kind`,
  `unknown_preset`, `kind_or_preset`, `reserved_position`, `outside_grid`,
  `duplicate_position`, `too_many`, `missing`, `wrong_type`, `out_of_bounds`,
  `bad_format`, `wrong_application`, `unknown_zone`, `duplicate_label` or
  `unknown_bridge`.
- **MUST** refuse a file over 1 MiB, more than one YAML document, anchors, aliases and
  duplicate keys.
- **MUST** notice a saved change within about a second and apply it without a restart.
- **MUST** start with no file, so the first save in the editor can make it.
- **MUST** write the file whole or not at all. A save from the editor drops hand written
  comments.

## 3. Secrets

- **MUST** keep secrets only in the macOS Keychain or Windows Credential Manager, each with
  the one host it may be sent to, and refuse to send it anywhere else.
- **MUST NOT** put a secret in the configuration, the log, a page or a command line.
- **MUST** hold Mural's short lived access token in memory only.
- **MUST NOT** follow a redirect from Mural, which would send the sign in's secrets or
  token wherever it pointed. The key shows `refused`.
- The editor's own token is the one exception to where secrets are kept: it is in a
  file in the state folder that only the person can read, so that `-open-editor`
  can ask the running daemon for a login link. It opens nothing but the editor on
  this machine.

## 4. Network

- **MUST NOT** contact anything but these, and each only for the keys that need it: the
  GitHub API at the host its token is stored for, Mural at `app.mural.co`, and
  Spotify's image server at `i.scdn.co`.
- **MUST NOT** send telemetry, crash reports or update checks.
- Links a key opens are handed to the system, and the browser or application makes
  the connection.

## 5. Permissions on macOS

- **MUST** ask for Accessibility only when a key needs it, show `permission` until it is
  granted, then restart by itself to use it.
- **MUST NOT** read keystrokes or the contents of windows.
- **MUST** keep the permission across installs signed with the person's own certificate.
- **MUST** say, when macOS asks whether the daemon may control Spotify, what it is for.

## 6. Log and counters

- **MUST** write a log only the person can read, started afresh at 1 MiB with three older
  files kept.
- **MUST** write the log to standard error as well only when run from a terminal, or when
  the log file cannot be opened. The login agent sends standard error to
  `launchd.log`, which is then left for what a crash prints, readable by the person
  alone and emptied at a start that finds it over 1 MiB.
- **MUST** record state changes, key kinds and positions, reasons, application
  identifiers and the badges shown, icon file names, credential names, the editor's
  own address, and the paths of the configuration file and state folder.
- **MUST NOT** record an address a key opens, an ID from a link or preset, a secret or what
  a key typed.
- **MUST** count key presses, key errors, deck connections, disconnections and busy spells,
  GitHub requests and its remaining rate limit, refused editor requests, icons that
  could not be drawn, and configuration reloads by result: accepted, rejected or
  unreadable.

## 7. Installing and running

- **MUST** install without administrator rights or a driver, and start at login.
- **MUST** restart after a failure, and not after a clean stop. macOS restarts it at once.
  Windows tries again each minute, up to ten times. Not yet checked on a Windows
  machine.
- **MUST** have the install scripts take the start up definition from the program itself, so
  it is written once.
- **MUST** install on macOS as an application, The Front Buttons, so that it has its name
  and its icon wherever macOS lists it, such as Privacy and Security. It **MUST NOT**
  appear in the Dock or have a menu bar.
- **MUST** have the program write that application itself, its name, identifier, version
  and icon, so each is written once.
- **MUST** put the new application in place only once it is complete and signed, and
  remove the bare program that earlier installs left.
- **MUST** refuse to install a Windows build that would keep a console window open.
- **MUST** leave the configuration, log and secrets in place when uninstalled.
- **MUST** accept these options:

| Option | Does |
|---|---|
| `-config` | Uses another configuration file |
| `-open-editor` | Asks the running daemon for a login link and opens it |
| `-editor-port` | Names the editor's port |
| `-stop` | Blanks the deck and stops the daemon, on Windows |
| `-print-launch-agent`, `-print-scheduled-task`, `-user` | Print the start up definitions the install scripts use |
| `-write-application` | Writes the macOS application, holding this program, to a folder that does not exist yet |
| `-print-name` | Prints the product's name |
| `-accessibility-check` | Exits 0 if macOS trusts the program for Accessibility, 1 if not |

## 8. The application's icon

- **MUST** be the product's mark as the banner draws it: nine keys, three by three, with
  the second, sixth and seventh lit and the rest in outline, in `#F894F8`.
- **MUST** sit on a rounded tile of `#12131C` with a rim of `#F59EF3`, and be clear outside
  the tile. tfii's icon is made the same way, so the two read as a pair.
- **MUST** be drawn afresh at each size macOS asks for, from 16 to 1024 pixels, rather
  than scaled from one picture, so that its edges stay sharp.

## 9. The Thyme theme

The colours shared with Thyme, tfii and the other punkdev tools come from one place,
[thyme-theme](https://github.com/punkdev-fyi/thyme-theme), so they cannot drift apart.

- **MUST** take them from the Go module `github.com/punkdev-fyi/thyme-theme`, package
  `thyme`, at version 1.1.0. The version is named because the theme's own
  specification asks every tool that uses it to say which it uses.
- **MUST** use `PanelFill`, `PrimaryText` and `OutlineColour` for the clock keys, tfii's icon
  and the application's icon, `DimText` for the clocks' labels, and `SecondaryText` for
  the date.
- **MUST** hold the editor's dark look to the same module:

| Role | From the theme |
|---|---|
| `page` | `PanelFill` |
| `text` | `PrimaryText` |
| `rule` | `OutlineColour` |
| `accent` | `DividerColour` |
| `on-block-accent-2` | `DimText` |

- The editor's other dark colours, and its light look, are its own and not part of
  the theme.
- **MUST NOT** fetch the theme while running. It is built in, and the module's checksum is
  checked when it is downloaded to build.

Checked by: a test that reads the editor's stylesheet against the module.
