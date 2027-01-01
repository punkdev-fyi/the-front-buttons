package editor

import (
	"strings"

	"github.com/TheScottBot/the-front-buttons/internal/brick"
)

// What does not run on the machine the editor runs on: a kind its brick marks
// as not running on this platform is marked in the drawer and the type list,
// with why first in what the drawer says of it, and its key form says so above
// its fields; a field marked so is marked beside it. Nothing is hidden, so a
// key already in the file can still be seen and changed.

// platformName names a platform as a sentence does.
func platformName(platform string) string {
	if platform == brick.PlatformWindows {
		return "Windows"
	}

	return "a Mac"
}

// notHere is why a kind does not run on this machine, or nothing where it
// runs.
func (pages *pageHandlers) notHere(kindName string) string {
	return pages.options.Registry.NotOn(kindName, pages.options.Platform)
}

// markNotHere marks a type choice for a kind that does not run on this
// machine: after its label, and with why before what it does.
func (pages *pageHandlers) markNotHere(option typeOption, kindName string) typeOption {
	reason := pages.notHere(kindName)
	if reason == "" {
		return option
	}

	option.Label += " (not on " + platformName(pages.options.Platform) + ")"
	option.About = "Not available on " + platformName(pages.options.Platform) + ": " + reason + " " + option.About

	return option
}

// groupNotHere is why a group does not run on this machine: the reason of its
// first part that does not, or nothing where every part runs.
func (pages *pageHandlers) groupNotHere(parts []string) string {
	known := pages.groupParts()

	for _, partName := range parts {
		kindName, isKind := strings.CutPrefix(known[partName].choice, kindChoicePrefix)
		if !isKind {
			continue
		}

		if note := pages.notHereNote(kindName); note != "" {
			return note
		}
	}

	return ""
}

// markGroupNotHere marks a group that does not run on this machine as a type
// choice is marked: after its label, and with why.
func (pages *pageHandlers) markGroupNotHere(view appGroupView, parts []string) appGroupView {
	view.About = pages.groupNotHere(parts)
	if view.About != "" {
		view.Label += " (not on " + platformName(pages.options.Platform) + ")"
	}

	return view
}

// notHereNote is what a key form says above its fields when its kind does not
// run on this machine, or nothing.
func (pages *pageHandlers) notHereNote(kindName string) string {
	reason := pages.notHere(kindName)
	if reason == "" {
		return ""
	}

	return "Not available on " + platformName(pages.options.Platform) + ": " + reason
}

// markFieldsNotHere marks each field that does nothing on this machine.
func markFieldsNotHere(views []fieldView, platform string) {
	for index := range views {
		for _, notOn := range views[index].NotOn {
			if notOn == platform {
				views[index].NotHere = "Not available on " + platformName(platform) + "."
			}
		}
	}
}
