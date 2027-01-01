# The Front Buttons Specification: the deck

Part of the contract in [SPECIFICATION.md](SPECIFICATION.md), which lists every
file and applies the engineering datum. Written on 1 January 2027 from what the
software does. It covers the deck, pages, app screens, the page dashboard, how a
press behaves and how a key looks.

Every row of a table that follows a **MUST** is normative.

## 1. Deck connection

- **MUST** drive the Stream Deck XL, the Stream Deck XL V2 and the Stream Deck XL
  V2 module, each a 4 by 8 grid of 96 pixel keys, and ignore every other device.
- **MUST** drive one deck at a time: the first supported one found.
- **MUST** look for a deck once a second. When one appears, set its brightness and
  draw the whole page, without a restart.
- **MUST** treat an unplugged deck as normal. What was held or open on it, such as
  a hold in progress or the dashboard, is forgotten.
- **MUST** log a deck held by another program as busy, and keep trying.
- **MUST** try any failing write three times, an image, the brightness or a reset
  alike, before the deck counts as gone.
- **MUST NOT** let a read in progress delay a write.
- **MUST** blank the deck on a clean stop.

## 2. Pages and paging

- **MUST** hold up to 64 pages, each with a name of 1 to 24 characters.
- **MUST** keep the bottom left and bottom right keys for back and forward on every
  page and app screen. Paging wraps at both ends.
- **MUST** show on each navigation key an arrow, the page count and the name of the
  page it goes to.
- **MUST** draw the navigation keys black unless the configuration names
  `navigation_background`. One colour covers both keys on every page and app
  screen, and the dashboard's paging tiles. Their arrow and words are black or
  white, whichever contrasts better with it.
- **MUST** remember the name of the regular page last shown across restarts, and
  open on it. If no page, or more than one, has that name, open on the first.
- **MUST** stay on the page or app screen being shown, by name, when the
  configuration reloads. If it has gone, or its name is no longer the only one,
  stay at the same place in the order, or the first if there is no such place.

## 3. App screens

An app screen is a page of one application's keys: a page that names an
`application`.

- **MUST** keep the top left key of an app screen for the application's own icon.
  Pressing it returns to the regular pages.
- **MUST NOT** reach an app screen by paging from a regular page.
- **MUST** open the application and show its first screen when an
  `open_application` key with `app_screen` ticked is held for half a second. A
  shorter press only opens the application.
- **MUST** allow an application several screens. Back and forward then page between
  them, wrapping round, and their keys show which one it is, such as 1/2. With
  only one, back and forward leave it for the regular pages.
- **MUST** allow an application's own key kinds only on that application's screens.
- **MUST** bring the application to the front before a key on its screen sends key
  presses, unless it is in front already. If it is not open, send nothing and
  show `not open`. If it will not come forward, send nothing and show
  `not in front`.

## 4. Page dashboard

- **MUST** open the dashboard, in place of the page, when a `page_marker` key is
  held for half a second. A shorter press of a marker does nothing.
- **MUST** lay the dashboard out as follows:

| Row | Holds |
|---|---|
| First | The marker that was held, which goes back; six keys of local time, HHMMSS, a figure to a key; the world icon |
| Second | The regular pages, each by number and name, with the page it was opened from marked |
| Third | The app screens, each by its application's icon and name, marked the same way |
| Fourth | Paging keys in the bottom corners, only when there are more regular pages or app screens than a row holds |

- **MUST** move the second and third rows together, a row's worth at a time, when a
  paging key is pressed, wrapping at both ends. A row that fits stays as it is, and
  one with fewer rows' worth than the other starts again from its first.
- **MUST** open with the page or app screen it was opened from in view.

- **MUST** show a page or app screen when its key is pressed.
- **MUST** switch to the world clocks when the world icon is pressed, and back again
  from the same key.
- **MUST** give each world clock a row: its label, then its HHMMSS. Beneath the
  world icon, the right column holds the local date as YY, MM and DD, each with
  its word, year, month or day.
- **MUST** tick both clocks each second.
- **MUST** keep the dashboard open until a key is pressed, the configuration reloads
  or the deck goes.
- **MUST** draw the clocks in the look of Thyme, the author's clock, with its theme's
  colours ([SPECIFICATION_SYSTEM.md](SPECIFICATION_SYSTEM.md), section 9): pink JetBrains
  Mono figures on navy, each pair drawn towards each other, with a small colon
  after the hours and the minutes. The typeface is named because matching
  Thyme's look is the requirement.

### World clocks

- **MUST** use these clocks when the configuration names none: UTC (UTC), LDN
  (Europe/London), BER (Europe/Berlin) and SAO (America/Sao_Paulo).
- **MUST** accept one to four clocks, each a label of one to four letters or digits,
  unique among them, and a zone of the zone database of at most 64 characters.

## 5. Presses

- **MUST** act when a key goes down, except a key that does something different when
  held, which waits to see whether it is held.
- **MUST** draw a key of a page or app screen pressed, dimmed and a little smaller,
  until it is let go, whatever it does. The dashboard's keys, and the press that
  turns the keys back on after `deck_off`, are not drawn pressed.
- **MUST** show a pink bar filling along the bottom of a key held towards its app
  screen or dashboard, starting after 150 milliseconds so a tap never flashes one.
- **MUST** give up on a press that takes longer than 30 seconds.
- **MUST** keep other keys working while a press is under way.

### Runs of quick presses

Used by triple press to close and by the voting key.

- **MUST** count presses as one run only while each comes within half a second of
  the one before.
- **MUST** show three dots at the top left of the key during a run, one filled for
  each press made.
- **MUST** ignore the key after a completed run until it has been left alone for a
  second and a half.

## 6. How a key looks

- **MUST** draw each key as a rounded tile inset in a black frame, so the XL's offset
  and bowed edges do not show. Legibility is judged on the physical deck at arm's
  length under normal desk lighting.
- **MUST** choose black or white for a label, whichever contrasts better with the
  key's background.
- **MUST** shrink a long label, then shorten it, rather than let it run off the key.
- **MUST** give every status its own shape and word, so none depends on colour:

| Status | Word |
|---|---|
| success | PASSED |
| failure | FAILED |
| in progress | RUNNING |
| queued | QUEUED |
| cancelled | CANCELLED |
| unknown | UNKNOWN |

- **MUST** show an error glyph and the reason on a key whose press or live reading
  failed. The next successful press, or a newer live reading, clears it.
- **MUST** show a crossed box for an icon that is missing or refused.

### Icons

- **MUST** offer the bundled Tabler icons by name, and `tfii`, a neon violet
  interrobang on a dark tile, which keeps its own colours on any background.
- **MUST** accept a PNG of the person's own, by plain file name, from the `icons`
  folder beside the configuration. It may be at most 512 pixels on each side and
  1 MB, and is used instead of `icon`.
- **MUST NOT** read an icon from outside that folder, by name or by symbolic link.

### Badges

- **MUST** draw the badge on an application's Dock icon at the top right of a key with
  `show_notifications` ticked: a red pill with the count, or a red dot for a
  badge with no count. A longer badge is cut to its first eight characters.
- **MUST** read the Dock every two seconds while a key shows a badge, and **MUST NOT**
  read it otherwise. Badges are not available on Windows.
- **MUST** ask for Accessibility when a key shows a badge and macOS has not allowed
  it, and show `permission` on every such key until it is granted. The key still
  opens its application.
