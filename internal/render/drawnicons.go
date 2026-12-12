package render

import "slices"

// TfiiIconName names tfii's icon: an interrobang on a dark rounded tile, as
// tfii's own tray icon is drawn (tfii's specification, section 13, Tray
// icon), for tfii's search key.
const TfiiIconName = "tfii"

// drawnIcons are the bundled icons drawn here, in their own colours, rather
// than read from the icon font as a mask in the key's foreground colour: an
// application's own icon keeps its colours, as the author's other apps draw
// it. Each is drawn in a square, given as a glyph box.
//
//nolint:gochecknoglobals // a fixed table, built once
var drawnIcons = map[string]func(box glyphBox){TfiiIconName: drawTfiiIcon}

// DrawnIconNames lists the icons the renderer draws itself, sorted.
func DrawnIconNames() []string {
	names := make([]string, 0, len(drawnIcons))
	for name := range drawnIcons {
		names = append(names, name)
	}

	slices.Sort(names)

	return names
}

// IconCatalogue lists icon names. The editor declares the same interface for
// its gallery; it cannot be shared from there, since the editor imports this
// package.
type IconCatalogue interface {
	Names() []string
}

// BundledIcons lists every icon a key can name: the icon font's and those the
// renderer draws itself, for the editor's gallery.
type BundledIcons struct {
	Font IconCatalogue
}

// Names returns the font's icon names followed by the drawn icons' names,
// each once, so a name the font happened to share would not be listed twice.
func (bundled BundledIcons) Names() []string {
	names := make([]string, 0)
	listed := make(map[string]bool)

	for _, name := range append(slices.Clone(bundled.Font.Names()), DrawnIconNames()...) {
		if !listed[name] {
			listed[name] = true
			names = append(names, name)
		}
	}

	return names
}
