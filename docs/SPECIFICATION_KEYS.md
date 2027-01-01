# The Front Buttons Specification: the keys

Part of the contract in [SPECIFICATION.md](SPECIFICATION.md), which lists every
file and applies the engineering datum. Written on 1 January 2027 from what the
software does. It covers every key kind and preset, except the applications' own
keys, which are in [SPECIFICATION_APP_KEYS.md](SPECIFICATION_APP_KEYS.md).

Every row of a table that follows a **MUST** is normative. The reference in
[BRICKS.md](BRICKS.md) is generated from the software: where it and this file
disagree, this file is the contract and the software is wrong.

## 1. Fields every key has

- **MUST** give every kind and preset these optional fields:

| Field | Accepts |
|---|---|
| `label` | Up to 24 characters |
| `icon` | A bundled icon's name, up to 64 characters |
| `background` | A colour written `#RRGGBB` |
| `icon_file` | A PNG's plain file name, 5 to 128 characters, ending .png, with no folder |

- **MUST** show a kind's own default label, where the sections below give one, on a key
  without a label.

## 2. Links and applications

- **MUST** accept exactly these fields:

| Kind | Field | Required | Accepts |
|---|---|---|---|
| `open_url` | `url` | yes | An https address, or a `discord://` link on discord.com, up to 2,048 characters |
| `open_application` | `application` | yes | 1 to 512 characters: a bundle identifier or name on macOS, an executable path or application user model ID on Windows |
| `open_application` | `use_app_icon` | no | Draws the application's own icon on a background matching its edge |
| `open_application` | `app_screen` | no | Holding the key shows the application's screen |
| `open_application` | `show_notifications` | no | Shows the application's Dock badge |
| `open_application` | `triple_press_to_close` | no | Three quick presses quit the application |
| `open_editor` | none | | |
| `tfii_search` | none | | |

- **MUST NOT** open any scheme but https and `discord://` through `open_url`, nor
  accept an address holding a user name or password.
- **MUST** switch to an application that is already running, restoring a minimised
  window, rather than start a second copy.
- **MUST** find a running application on macOS, to bring it forward or to quit it, by
  whatever `application` holds: its bundle identifier, its name, or its bundle's
  file name, with or without .app.
- **MUST** quit the application on the third quick press, as its own Quit command
  does. The first press still opens it and the second does nothing.
- **MUST**, on Windows, where there is no one way to quit, close the application's own
  windows as their close buttons do. An application that carries on in the
  notification area keeps running.
- **MUST NOT** end a process by force on either system.
- **MUST** open the editor from `open_editor` with a fresh one time login link.
- **MUST** open exactly `tfii://summon` from `tfii_search`, which summons tfii's search
  panel. No configuration can change the link. Without an icon of its own the key
  shows the `tfii` icon.

## 3. Key presses

- **MUST** accept exactly these fields:

| Kind | Field | Required | Accepts |
|---|---|---|---|
| `press_key` | `key` | yes | F13 to F24; macOS has only F13 to F20 |
| `press_shortcut` | `key` | yes | A letter, a digit, F1 to F20, or a named key from the list below |
| `press_shortcut` | `control`, `alt`, `shift`, `command` | no | Each modifier held; `alt` is Option on macOS, and `command` the Windows key on Windows |

- **MUST** accept these named keys: Return, Tab, Space, Escape, Delete, ForwardDelete,
  Left, Right, Up, Down, Home, End, PageUp, PageDown, Minus, Equals, LeftBracket,
  RightBracket, Backslash, Semicolon, Quote, Comma, Period, Slash and Grave.
- **MUST** show the shortcut, as the system it runs on writes it, on a `press_shortcut`
  key without a label. A punctuation key shows its mark, so Command and
  LeftBracket read ⌘[ on macOS.

## 4. The deck itself

- **MUST** accept exactly these fields:

| Kind | Field | Required | Accepts |
|---|---|---|---|
| `brightness` | `level` | yes | 1 to 100 percent |
| `deck_off` | `level` | no | 1 to 100 percent; 20 if left out |
| `page_marker` | `page_number` | no | Ticked, the key shows its page's number in place of its own label and icon |

- **MUST** run the deck at 70 percent brightness unless a key has changed it.
- **MUST** set the deck to `level` on a press of a `brightness` key, and back to the usual
  on a press at the level already set. Without a label the key shows the
  percentage.
- **MUST** turn every other key off and dim the deck on a press of `deck_off`. The next
  press of any key only turns them back on, at the brightness before. Without a
  label the key reads Off.
- **MUST** have a `page_marker` showing its page's number follow that page when pages
  are reordered. On an app screen it shows the screen's name.

## 5. Spotify

- **MUST** behave as follows on macOS, with no fields beyond the common ones:

| Kind | Shows | A press |
|---|---|---|
| `spotify_album` | The current track's art | Brings Spotify forward |
| `spotify_play_pause` | Play or pause, whichever a press will do | Plays or pauses |
| `spotify_previous` | Its own icon and label | Goes to the previous track |
| `spotify_next` | Its own icon and label | Goes to the next track |

- **MUST** read Spotify every second while it runs and every five seconds while it is
  closed.
- **MUST** fetch art only from Spotify's image server, at most 2 MB, within 5 seconds.
- **MUST** ask macOS for the Automation permission to control Spotify when a key first
  needs it, and show `permission` while it is refused.
- **MUST** show `unavailable` on Windows, where these keys do not work.

## 6. GitHub Actions: `pipeline_status`

- **MUST** accept exactly these fields:

| Field | Required | Accepts |
|---|---|---|
| `repository` | yes | `owner/name`, 3 to 140 characters |
| `workflow` | yes | A workflow's file name or numeric ID, up to 255 characters |
| `branch` | yes | The branch to watch, up to 255 characters |
| `credential` | yes | The name of a stored token, up to 59 characters |
| `interval` | no | 30 seconds to an hour; a minute if left out |
| `api_base_url` | no | An https address for GitHub Enterprise; GitHub's own if left out |

- **MUST** show the state of the newest run of that workflow on that branch.
- **MUST** map GitHub's answer as follows, and anything else to unknown:

| Status shown | GitHub's status or conclusion |
|---|---|
| success | success |
| failure | failure, timed out |
| cancelled | cancelled |
| in progress | in progress |
| queued | queued, waiting, requested, pending, action required |

- **MUST** show an active run as a failure as soon as any of its jobs has failed or timed
  out. If the jobs cannot be read, the run's own state stands.
- **MUST** read every 15 seconds while the run is queued or in progress, and at
  `interval` otherwise. A longer wait GitHub asks for is obeyed, and a rate limit
  is waited out for at least a minute.
- **MUST** open the run the key shows when pressed, or show `no_run` before one is known.
- **MUST** share one reading between keys watching the same thing.

## 7. Mural

Every key but `mural_share_link` acts on the one board its `link` names, through
Mural's API, with the person's own sign in. Mural is at `app.mural.co` only.

- **MUST** accept exactly these fields. Every `link` is required and at most 2,048
  characters:

| Kind | Other fields | Default label |
|---|---|---|
| `mural_share_link` | `message`, up to 500 characters | Mural link |
| `mural_start_timer` | `duration`, 1 second to 90 minutes, five minutes if left out; `silent` | Start and the duration, such as Start 5:00 |
| `mural_add_minute` | none | +1:00 |
| `mural_add_half_minute` | none | +0:30 |
| `mural_stop_timer` | none | Stop |
| `mural_pause_timer` | none | Pause |
| `mural_timer` | `duration` and `silent`, as above | Start and the duration |
| `mural_private_mode` | `hide_authors` | Private |
| `mural_voting` | `title`, up to 200 characters, Vote if left out; `votes`, up to 100, three if left out; `anyone_can_end` | Start vote |
| `mural_sticky_count` | `area`, up to 200 characters, the whole board if left out | Stickies |
| `mural_parking_lot` | `area`, required, 1 to 200 characters | Park it |

- **MUST** take any link to a page of Mural for `mural_share_link`, and only a board's own
  address for the rest.

### Sharing a link

- **MUST** put the message, a space and the link on the clipboard, or the link alone
  without a message, then paste it where the person is typing. The text stays on
  the clipboard.

### Timer

- **MUST** start the board's timer, with Mural's sound at the end unless `silent` is
  ticked, add to it, and stop it.
- **MUST** pause a running timer and resume a paused one from `mural_pause_timer`, and
  change nothing and show `no_timer` when none runs.
- **MUST** show on `mural_timer` the time left, with an hourglass while it runs, a pause
  icon while it is paused and a red background in its last minute. A press starts
  the timer when none runs, pauses a running one and resumes a paused one.
- **MUST** read the board every 10 seconds, and count down each second in between.

### Private mode

- **MUST** turn the board's private mode on or off with a press, hiding who wrote what if
  `hide_authors` is ticked. The key shows a closed eye on purple while it is on
  and an open eye while it is off.

### Voting

- **MUST** start a session with one press and end it with the next. While it runs the key
  is green with a check box and shows the votes cast.
- **MUST** count the votes just before ending the session, since Mural gives no results
  afterwards. The key then shows a trophy and the most votes any one item has,
  such as Top 4, or Ended where the count could not be read.
- **MUST** show Ended when the session was ended on the board.
- **MUST** clear a finished session on three quick presses, so the next press starts a new
  one. A single press then changes nothing.
- The key knows only a session it started, while the daemon runs, as Mural cannot
  say which session is running.

### Sticky notes

- **MUST** show how many sticky notes are on the board, or in the area whose title matches
  `area`, ignoring case, counting every 30 seconds and at once on a press. Show
  `no_area` where the board has no such area.
- **MUST** put the clipboard's text on a sticky note in the next free place of a grid five
  notes wide in the parking lot's area, and make the area at the board's top left
  corner if the board has none of that title.
- **MUST NOT** read the clipboard except when a `mural_parking_lot` key is pressed.

### Reading the board

- **MUST** read a board's answer of up to 4 MiB, so a board full of long notes is still
  counted, and treat a longer one as `network`.
- **MUST** read private mode and an open vote every 10 seconds, and again at once after a
  press.
- **MUST** treat a board with no timer, or no private mode session, as idle rather than as
  an error.

## 8. Presets

- **MUST** expand each preset into an `open_url` key, keeping the preset's name and fields
  in the configuration so it can be edited again:

| Preset | Required fields | Opens |
|---|---|---|
| `discord_channel` | `server_id`, `channel_id` | The channel, in the Discord app |
| `teams_chat` | `participants`, comma separated user principal names | A chat with them |
| `teams_chat_by_id` | `chat_id` | That chat |
| `teams_channel` | `channel_id`, `channel_name`, `group_id`, `tenant_id` | A standard channel |
| `teams_private_channel` | The same four | A private channel |
| `teams_shared_channel` | The same four | A channel shared with other organisations |
| `dndbeyond_character` | `character_id` | The character sheet |
| `roll20_campaign` | `campaign_id` | The campaign |

- **MUST** accept digits only for Discord, D&D Beyond and Roll20 IDs, and encode every field
  before it enters a link.

## 9. Reasons a key shows

- **MUST** show one of these on a key that fails, and never fail silently:

| Keys | Reasons |
|---|---|
| Links and applications | `refused`, `open_failed`, `quit_failed` |
| Key presses | `permission`, `unsupported_key`, `key_failed`, `not open`, `not in front` |
| Spotify | `permission`, `unavailable`, `failed` |
| JetBrains windows | `permission`, `no_window`, `unavailable`, `failed` |
| `pipeline_status` | `no_run`, `no_runs`, `credential_missing`, `credential_error`, `credential_host`, `unauthorised`, `forbidden`, `rate_limited`, `not_found`, `server_error`, `unexpected_status`, `network`, `invalid_query`, `response_too_large`, `malformed_response` |
| Mural | `not_set_up`, `not_connected`, `not_found`, `refused`, `network`, `no_timer`, `no_area`, `clipboard_empty`, `clipboard_failed` |
| Any other failure | `failed` |
