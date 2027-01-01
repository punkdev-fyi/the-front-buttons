// Package hidtransport is the HID adapter behind the DeckDevice and DeckWatcher
// ports.
//
// Watcher holds the transport's own logic: the process wide lock, the write
// retry, the unlocked read poll, the enumeration panic recovery and the busy
// against disconnected decision. Below it sits a small driver interface with one
// driver for each system: IOKit called through purego on macOS, and hid.dll on
// Windows. Neither needs a C compiler. Their comments name hidapi where they
// follow its behaviour, which the first decks were driven with.
package hidtransport
