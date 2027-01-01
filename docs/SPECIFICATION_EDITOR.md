# The Front Buttons Specification: the editor

Part of the contract in [SPECIFICATION.md](SPECIFICATION.md), which lists every
file and applies the engineering datum. Written on 1 January 2027 from what the
software does. How to use each part is in [EDITOR.md](EDITOR.md).

## 1. Reaching it

- **MUST** listen on 127.0.0.1 only, on port 48080, so the address stays the same. If
  another program holds the port, use any free one and log it. `-editor-port`
  names another, and 0 lets the system choose.
- **MUST** ask every page for a session, given by a login link that works once, within
  two minutes. The session lasts until the browser closes and survives the daemon
  restarting.
- **MUST** refuse a request whose Host or Origin is not the editor's own, a change
  without its token, and a body over 64 KiB.
- **MUST** leave one page open without a session: the one Mural returns to. It acts only
  on a sign in started from the editor within the last ten minutes, once.
- **MUST NOT** show a stored secret, or put the token in a command line.

## 2. Pages and the grid

- **MUST** show one page's grid at a time, with the regular pages and the app screens
  listed apart.
- **MUST** page when the back or forward key on the grid is clicked, and give their colour
  a drawer of its own, opened from under the grid.
- **MUST** zoom out to the pages around the one open, and show every page at once on All
  pages. Keys can be dragged between the pages in both.
- **MUST** show the page dashboard and its world clocks as the deck draws them, ticking,
  with a form for the clocks beneath.
- **MUST** add, rename, reorder, copy and delete pages, and add another screen to an
  application.

## 3. Keys

- **MUST** offer every kind and preset in a searchable drawer, and every key in use in a
  search of its own, which lists at most 50.
- **MUST** mark a kind or field that does not work on the machine the editor runs on, and
  say why, without hiding it.
- **MUST** say what is wrong beside the field when a key is refused, and keep what was
  typed.
- **MUST** move a key dropped on a free tile, copy it with Command, or Ctrl on Windows,
  held, swap it with a key it is dropped on, and remove it in the bin.
- **MUST** select several keys to copy, move, remove or colour together. If any one of them
  cannot land, nothing changes and every tile in the way is named.
- **MUST** offer these groups, each placing several ordinary keys at once from one form,
  whose parts can be put in any order. Sizes are wide by high:

| Offered | Size | Places |
|---|---|---|
| Everywhere | 1x2 | D&D Beyond sheet and Roll20 |
| Everywhere | 1x3 | D&D Beyond sheet, Roll20 and Discord |
| Everywhere | 2x1 | JetBrains previous and next window |
| Everywhere | 2x2 and 4x1 | Spotify's album, play or pause, previous and next |
| A JetBrains IDE's screen | 2x2 and 4x1 | Running, and stepping through code |
| GitKraken's screen | 2x1 and 4x1 | Its tabs, and its terminal |
| Claude's screen | 2x1 | Its sessions |
| ChatGPT's screen | 2x1 and 3x1 | Its chats, and its modes |
| VS Code's screen | 2x1 and 4x1 | Its chat, and its suggestions |

- **MUST** place a group whole or not at all, saying which tile is in the way.
- **MUST** place a group by dragging it from the drawer, or from the keyboard: an empty
  tile's form offers every group that fits from that tile.
- **MUST** mark a group with a key that does not work on the machine the editor runs on,
  as a kind is marked.
- **MUST** undo and redo the last 20 changes, and refuse either when the file has since
  been changed by hand.
- **MUST** list the bundled icons with a search, drawn as they look on a key, and the
  machine's installed applications to choose from.

## 4. Showing the deck

With Render like deck on:

- **MUST** draw every key as the deck draws it, live state included, even for pages the
  deck is not showing.
- **MUST** light a key on the grid while it is held on the deck, and clear it when it is let
  go. Held for two seconds, it blinks for one more, then stops.
- **MUST** let at most four pages follow the deck at once, and refuse a fifth.

With it off:

- **MUST** name each key and its kind in words, and show none of the deck's live state.

## 5. Credentials

- **MUST** store a GitHub token with the one host it may be sent to, and show only its name,
  its host and whether it is stored.
- **MUST** set Mural up in three numbered steps, in the order they are done: make an app in
  Mural, store its client ID and secret, then connect.
- **MUST** say on the page, and in the log, why a Mural sign in failed, without repeating a
  code or a secret.

## 6. Access and appearance

- **MUST** work entirely from the keyboard, every drag included.
- **MUST** keep these shortcuts, and list them on a sheet opened with ?:

| Keys | Does |
|---|---|
| B | Opens the brick drawer |
| / | Opens the search of keys in use |
| - and + | Zoom out and in |
| Arrows, Enter, Delete | Move between tiles, open one, remove its key |
| Command C, X and V | Copy, cut and paste keys |
| Command Z, Shift Command Z | Undo and redo |
| Escape | Clears a search, or closes what is open |

- On Windows, Ctrl takes the place of Command.
- **MUST** offer light and dark with a switch, kept in the browser. Dark takes its page,
  text, rules and two of its accents from the Thyme theme
  ([SPECIFICATION_SYSTEM.md](SPECIFICATION_SYSTEM.md), section 9).
- **MUST** follow the system's setting for reduced motion.

It has not been checked with a screen reader.
