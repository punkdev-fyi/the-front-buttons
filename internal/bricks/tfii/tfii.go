// Package tfii is the key for tfii, the author's search panel for finding
// things open on the machine. tfii_search summons its panel by opening the
// one link tfii answers to, tfii://summon (tfii's specification, section 13,
// The summon link), through the same link opener open_url uses, on macOS and
// on Windows.
//
// The link is fixed here rather than taken from configuration: open_url
// accepts only https and discord:// links, and a kind of its own keeps it so,
// since no configuration can turn this key into an opener of any other link.
package tfii

import (
	"errors"
	"fmt"

	"github.com/TheScottBot/the-front-buttons/internal/brick"
	"github.com/TheScottBot/the-front-buttons/internal/bricks/launching"
	"github.com/TheScottBot/the-front-buttons/internal/render"
)

// SearchKindName is the search key's name in configuration.
const SearchKindName = "tfii_search"

// summonLink is the link tfii's panel answers to. It takes nothing else: tfii
// refuses any other host, path, query or fragment.
const summonLink = "tfii://summon"

// description says what the key does, for the editor's drawer.
const description = "Summons tfii's search panel, as its own trigger does, by opening tfii://summon. " +
	"Where tfii is not installed nothing answers the link: on macOS the key shows open_failed; on " +
	"Windows that awaits the author's check, as Windows may show its own prompt to find an app instead."

// Parameters is the search key's one declaration of its parameters: only its
// appearance, as the link it opens is fixed.
type Parameters struct {
	brick.Appearance
}

// Register adds the search key's kind to a registry, with what it does and
// the icon its keys show where they have none of their own.
func Register(registry *brick.Registry) error {
	registerError := brick.Register(registry, SearchKindName, construct)
	if registerError != nil {
		return registerError //nolint:wrapcheck // Register already names the kind
	}

	return errors.Join(
		registry.SetDescription(SearchKindName, description),
		registry.SetDefaultIcon(SearchKindName, render.TfiiIconName),
	)
}

func construct(_ Parameters, ports brick.Ports) (any, error) {
	if ports.URLOpener == nil {
		return nil, fmt.Errorf("%w: %s needs its port", brick.ErrPortMissing, SearchKindName)
	}

	return searchKey{Brick: launching.New(summonLink, ports.URLOpener.OpenURL, "summoning tfii's search panel")}, nil
}

// searchKey opens the summon link when pressed, showing a failure by its
// reason category as open_url does.
type searchKey struct {
	launching.Brick
}
