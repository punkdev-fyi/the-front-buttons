# The Front Buttons Specification: applications' own keys

Part of the contract in [SPECIFICATION.md](SPECIFICATION.md), which lists every
file and applies the engineering datum. Written on 1 January 2027 from what the
software does. It covers the keys offered on an application's own screen. App
screens themselves are in [SPECIFICATION_DECK.md](SPECIFICATION_DECK.md).

Every row of a table that follows a **MUST** is normative.

## 1. Rules for all of them

- **MUST** press the shortcut the application's default keymap gives the command on the
  system the key runs on. The shortcuts are listed because they are the
  behaviour: a key that presses anything else does the wrong thing.
- **MUST** take only the fields every key has, and show the label below where the key has
  none of its own.
- **MUST** refuse the configuration where one of these keys is on a page that is not a
  screen of its application.

A shortcut that no longer matches the application's own default is a bug, mended
in both this file and the software.

## 2. JetBrains IDEs

- **MUST** offer one set of keys to every IDE below, each IDE with its own screens, and to
  its early access build where there is one: IntelliJ IDEA, PyCharm, GoLand,
  WebStorm, PhpStorm, Rider, CLion, RubyMine, DataGrip, DataSpell, RustRover,
  Aqua, Writerside and Android Studio.
- **MUST** press these shortcuts:

| Key | Label | macOS | Windows |
|---|---|---|---|
| `jetbrains_run` | Run | Control + R | Shift + F10 |
| `jetbrains_run_choose` | Run... | Control + Option + R | Alt + Shift + F10 |
| `jetbrains_rerun` | Rerun | Command + R | Ctrl + F5 |
| `jetbrains_stop` | Stop | Command + F2 | Ctrl + F2 |
| `jetbrains_build` | Build | Command + F9 | Ctrl + F9 |
| `jetbrains_debug` | Debug | Control + D | Shift + F9 |
| `jetbrains_toggle_breakpoint` | Breakpoint | Command + F8 | Ctrl + F8 |
| `jetbrains_step_over` | Step over | F8 | F8 |
| `jetbrains_step_into` | Step into | F7 | F7 |
| `jetbrains_step_out` | Step out | Shift + F8 | Shift + F8 |
| `jetbrains_resume` | Resume | Option + Command + R | F9 |
| `jetbrains_run_to_cursor` | To cursor | Option + F9 | Alt + F9 |
| `jetbrains_evaluate` | Evaluate | Option + F8 | Alt + F8 |
| `jetbrains_run_tests` | Run tests | Control + Shift + R | Ctrl + Shift + F10 |
| `jetbrains_find_action` | Find action | Shift + Command + A | Ctrl + Shift + A |
| `jetbrains_go_to_file` | Go to file | Shift + Command + O | Ctrl + Shift + N |
| `jetbrains_go_to_symbol` | Go to symbol | Option + Command + O | Ctrl + Alt + Shift + N |
| `jetbrains_recent_files` | Recent files | Command + E | Ctrl + E |
| `jetbrains_back` | Back | Command + [ | Ctrl + Alt + Left arrow |
| `jetbrains_forward` | Forward | Command + ] | Ctrl + Alt + Right arrow |
| `jetbrains_go_to_declaration` | Declaration | Command + B | Ctrl + B |
| `jetbrains_go_to_implementation` | Implementation | Option + Command + B | Ctrl + Alt + B |
| `jetbrains_find_usages` | Usages | Option + F7 | Alt + F7 |
| `jetbrains_file_structure` | Structure | Command + F12 | Ctrl + F12 |
| `jetbrains_next_error` | Next error | F2 | F2 |
| `jetbrains_previous_error` | Previous error | Shift + F2 | Shift + F2 |
| `jetbrains_show_intentions` | Intentions | Option + Return | Alt + Return |
| `jetbrains_reformat` | Reformat | Option + Command + L | Ctrl + Alt + L |
| `jetbrains_optimise_imports` | Imports | Control + Option + O | Ctrl + Alt + O |
| `jetbrains_comment_line` | Comment | Command + / | Ctrl + / |
| `jetbrains_duplicate_line` | Duplicate | Command + D | Ctrl + D |
| `jetbrains_delete_line` | Delete line | Command + Delete | Ctrl + Y |
| `jetbrains_move_line_up` | Line up | Shift + Command + Up arrow | Ctrl + Shift + Up arrow |
| `jetbrains_move_line_down` | Line down | Shift + Command + Down arrow | Ctrl + Shift + Down arrow |
| `jetbrains_refactor_this` | Refactor | Control + T | Ctrl + Alt + Shift + T |
| `jetbrains_rename` | Rename | Shift + F6 | Shift + F6 |
| `jetbrains_extract_method` | Extract method | Option + Command + M | Ctrl + Alt + M |
| `jetbrains_extract_variable` | Extract variable | Option + Command + V | Ctrl + Alt + V |
| `jetbrains_inline` | Inline | Option + Command + N | Ctrl + Alt + N |
| `jetbrains_commit` | Commit | Command + K | Ctrl + K |
| `jetbrains_push` | Push | Shift + Command + K | Ctrl + Shift + K |
| `jetbrains_update_project` | Pull | Command + T | Ctrl + T |
| `jetbrains_rollback` | Rollback | Option + Command + Z | Ctrl + Alt + Z |
| `jetbrains_terminal` | Terminal | Option + F12 | Alt + F12 |
| `jetbrains_project_window` | Project | Command + 1 | Alt + 1 |
| `jetbrains_run_window` | Run window | Command + 4 | Alt + 4 |
| `jetbrains_debug_window` | Debug window | Command + 5 | Alt + 5 |
| `jetbrains_problems_window` | Problems | Command + 6 | Alt + 6 |
| `jetbrains_git_window` | Git | Command + 9 | Alt + 9 |
| `jetbrains_hide_tool_windows` | Hide windows | Shift + Command + F12 | Ctrl + Shift + F12 |

Three macOS shortcuts have not been confirmed in an IDE: `jetbrains_rerun`,
`jetbrains_run_tests` and `jetbrains_optimise_imports`.

### Moving between windows

`jetbrains_next_window` and `jetbrains_previous_window` may be on any page.

- **MUST** bring forward the next or previous window across every running IDE listed above,
  Android Studio included, and any other JetBrains application but Toolbox, in a
  stable order, wrapping round.
- **MUST** add up presses made while a change is under way, so a quick burst moves that
  many windows.
- **MUST** show `no_window` when none is open, and `unavailable` on Windows, where these two
  keys do not work.

## 3. GitKraken

- **MUST** press these shortcuts:

| Key | Label | macOS | Windows |
|---|---|---|---|
| `gitkraken_new_tab` | New tab | Command + T | Ctrl + T |
| `gitkraken_close_tab` | Close tab | Command + W | Ctrl + W |
| `gitkraken_reopen_tab` | Reopen tab | Shift + Command + T | Ctrl + Shift + T |
| `gitkraken_next_tab` | Next tab | Control + Tab | Ctrl + Tab |
| `gitkraken_previous_tab` | Previous tab | Control + Shift + Tab | Ctrl + Shift + Tab |
| `gitkraken_tabs_list` | Tabs | Shift + Command + A | Ctrl + Shift + A |
| `gitkraken_new_terminal_tab` | Terminal | Option + Command + N | Ctrl + Shift + N |
| `gitkraken_close_terminal_tab` | Close terminal | Option + Command + W | Ctrl + Shift + W |
| `gitkraken_next_terminal_tab` | Next terminal | Option + Command + Right arrow | Ctrl + Page Down |
| `gitkraken_previous_terminal_tab` | Previous terminal | Option + Command + Left arrow | Ctrl + Page Up |
| `gitkraken_open_in_terminal` | Open in terminal | Option + T | Alt + T |
| `gitkraken_open_in_file_manager` | Show files | Option + O | Alt + O |
| `gitkraken_open_repo` | Open repo | Command + O | Ctrl + O |
| `gitkraken_command_palette` | Palette | Command + P | Ctrl + P |
| `gitkraken_search` | Search | Command + F | Ctrl + F |
| `gitkraken_file_history` | File history | Shift + Command + H | Ctrl + Shift + H |
| `gitkraken_diff_tool` | Diff tool | Command + D | Ctrl + D |
| `gitkraken_fetch_all` | Fetch | Command + L | Ctrl + L |
| `gitkraken_create_branch` | Branch | Command + B | Ctrl + B |
| `gitkraken_stage_all` | Stage all | Shift + Command + S | Ctrl + Shift + S |
| `gitkraken_unstage_all` | Unstage all | Shift + Command + U | Ctrl + Shift + U |
| `gitkraken_commit` | Commit | Command + Return | Ctrl + Return |
| `gitkraken_stage_and_commit` | Stage and commit | Shift + Command + Return | Ctrl + Shift + Return |
| `gitkraken_commit_message` | Message | Shift + Command + M | Ctrl + Shift + M |
| `gitkraken_undo` | Undo | Command + Z | Ctrl + Z |
| `gitkraken_redo` | Redo | Command + Y | Ctrl + Y |
| `gitkraken_toggle_left_panel` | Left panel | Command + J | Ctrl + J |
| `gitkraken_toggle_commit_detail` | Details | Command + K | Ctrl + K |
| `gitkraken_first_commit` | First commit | Command + Up arrow | Ctrl + Home |
| `gitkraken_last_commit` | Last commit | Command + Down arrow | Ctrl + End |
| `gitkraken_zoom_in` | Zoom in | Command + = | Ctrl + = |
| `gitkraken_zoom_out` | Zoom out | Command + - | Ctrl + - |
| `gitkraken_zoom_reset` | Zoom reset | Command + 0 | Ctrl + 0 |
| `gitkraken_full_screen` | Full screen | Control + Command + F | F11 |
| `gitkraken_keyboard_shortcuts` | Shortcuts | Command + / | Ctrl + / |

On Windows, `gitkraken_reopen_tab` and `gitkraken_open_repo` have not been
confirmed.

## 4. Claude

- **MUST** press these shortcuts:

| Key | Label | macOS | Windows |
|---|---|---|---|
| `claude_new_session` | New session | Command + N | Ctrl + N |
| `claude_previous_session` | Previous | Shift + Command + [ | Ctrl + Shift + [ |
| `claude_next_session` | Next | Shift + Command + ] | Ctrl + Shift + ] |
| `claude_close_session` | Close | Command + W | Ctrl + W |
| `claude_reopen_session` | Reopen | Shift + Command + T | Ctrl + Shift + T |
| `claude_back` | Back | Command + [ | Ctrl + [ |
| `claude_forward` | Forward | Command + ] | Ctrl + ] |
| `claude_stop` | Stop | Escape | Escape |
| `claude_terminal` | Terminal | Control + ` | Ctrl + ` |
| `claude_diff` | Diff | Shift + Command + D | Ctrl + Shift + D |
| `claude_browser` | Browser | Shift + Command + B | Ctrl + Shift + B |
| `claude_side_chat` | Side chat | Command + ; | Ctrl + ; |
| `claude_view_mode` | View | Control + O | Ctrl + O |
| `claude_permission_mode` | Permissions | Shift + Command + M | Ctrl + Shift + M |
| `claude_model` | Model | Shift + Command + I | Ctrl + Shift + I |
| `claude_effort` | Effort | Shift + Command + E | Ctrl + Shift + E |
| `claude_command_palette` | Commands | Command + K | Ctrl + K |
| `claude_search` | Search | Shift + Command + K | Ctrl + Shift + K |
| `claude_toggle_sidebar` | Sidebar | Command + B | Ctrl + B |
| `claude_close_pane` | Close pane | Command + \ | Ctrl + \ |
| `claude_open_folder` | Open folder | Shift + Command + O | Ctrl + Shift + O |
| `claude_settings` | Settings | Command + , | Ctrl + , |
| `claude_keyboard_shortcuts` | Shortcuts | Command + / | Ctrl + / |

On Windows, `claude_back` and `claude_forward` have not been confirmed.

## 5. ChatGPT

- **MUST** press these shortcuts:

| Key | Label | macOS | Windows |
|---|---|---|---|
| `chatgpt_new_chat` | New chat | Command + N | Ctrl + N |
| `chatgpt_temporary_chat` | Temporary | Shift + Command + N | Ctrl + Shift + N |
| `chatgpt_previous_chat` | Previous chat | Option + Command + [ | Ctrl + Alt + [ |
| `chatgpt_next_chat` | Next chat | Option + Command + ] | Ctrl + Alt + ] |
| `chatgpt_needs_attention` | Needs me | Option + Command + A | Ctrl + Alt + A |
| `chatgpt_pin_chat` | Pin | Option + Command + P | Ctrl + Alt + P |
| `chatgpt_mark_unread` | Unread | Shift + Command + U | Ctrl + Shift + U |
| `chatgpt_archive_chat` | Archive | Shift + Command + A | Ctrl + Shift + A |
| `chatgpt_side_chat` | Side chat | Option + Command + S | Ctrl + Alt + S |
| `chatgpt_copy_last_code` | Copy code | Shift + Command + ; | Ctrl + Shift + ; |
| `chatgpt_find` | Find | Command + F | Ctrl + F |
| `chatgpt_chat_mode` | Chat | Control + 1 | Alt + 1 |
| `chatgpt_work_mode` | Work | Control + 2 | Alt + 2 |
| `chatgpt_codex_mode` | Codex | Control + 3 | Alt + 3 |
| `chatgpt_new_tab` | New tab | Command + T | Ctrl + T |
| `chatgpt_previous_tab` | Previous tab | Shift + Command + [ | Ctrl + Shift + [ |
| `chatgpt_next_tab` | Next tab | Shift + Command + ] | Ctrl + Shift + ] |
| `chatgpt_reopen_tab` | Reopen tab | Shift + Command + T | Ctrl + Shift + T |
| `chatgpt_close_other_tabs` | Close others | Option + Command + W | Ctrl + Alt + W |
| `chatgpt_back` | Back | Command + [ | Ctrl + [ |
| `chatgpt_toggle_sidebar` | Sidebar | Command + B | Ctrl + B |
| `chatgpt_toggle_bottom_panel` | Bottom panel | Command + J | Ctrl + J |
| `chatgpt_toggle_review_panel` | Review panel | Option + Command + B | Ctrl + Alt + B |
| `chatgpt_toggle_file_tree` | Files | Shift + Command + E | Ctrl + Shift + E |
| `chatgpt_terminal` | Terminal | Control + ` | Ctrl + ` |
| `chatgpt_review` | Review | Control + Shift + G | Ctrl + Shift + G |
| `chatgpt_open_folder` | Open folder | Command + O | Ctrl + O |
| `chatgpt_settings` | Settings | Command + , | Ctrl + , |
| `chatgpt_keyboard_shortcuts` | Shortcuts | Command + / | Ctrl + / |

## 6. VS Code

- **MUST** offer these in VS Code and VS Code Insiders, and press these shortcuts:

| Key | Label | macOS | Windows |
|---|---|---|---|
| `vscode_chat` | Chat | Control + Command + I | Ctrl + Alt + I |
| `vscode_inline_chat` | Inline chat | Command + I | Ctrl + I |
| `vscode_quick_chat` | Quick chat | Option + Shift + Command + L | Ctrl + Alt + Shift + L |
| `vscode_agent` | Agent | Shift + Command + I | Ctrl + Shift + I |
| `vscode_model_picker` | Model | Option + Command + . | Ctrl + Alt + . |
| `vscode_changes` | Changes | Option + Command + B | Ctrl + Alt + B |
| `vscode_previous_suggestion` | Previous | Option + [ | Alt + [ |
| `vscode_next_suggestion` | Next | Option + ] | Alt + ] |
| `vscode_suggest` | Suggest | Option + \ | Alt + \ |
| `vscode_accept` | Accept | Tab | Tab |
| `vscode_accept_word` | Accept word | Command + Right arrow | Ctrl + Right arrow |
| `vscode_dismiss` | Dismiss | Escape | Escape |
| `vscode_more_suggestions` | More | Control + Return | Ctrl + Return |
| `vscode_command_palette` | Commands | Shift + Command + P | Ctrl + Shift + P |
| `vscode_quick_open` | Open file | Command + P | Ctrl + P |
| `vscode_toggle_sidebar` | Sidebar | Command + B | Ctrl + B |
| `vscode_terminal` | Terminal | Control + ` | Ctrl + ` |
