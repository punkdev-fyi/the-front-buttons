package muralapi

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"

	"github.com/TheScottBot/the-front-buttons/internal/murals"
)

// The widgets' address, under a mural's own, as Mural documents it: a page of
// a board's widgets, of the types asked for and inside the parent asked for,
// with a token for the next page.
const widgetsPath = "/widgets"

// The widget types asked for, as Mural names them in its filter.
const (
	areasFilter       = "areas"
	stickyNotesFilter = "sticky notes"
)

// widgetPagesMax limits the pages followed when listing widgets, so a next
// token that never ends cannot keep a key reading.
const widgetPagesMax = 50

// widgetsAnswer is one page of widgets: each one's ID and title, as much as
// the keys need, and the token for the next page, empty on the last.
type widgetsAnswer struct {
	Value []struct {
		ID    string `json:"id"`
		Title string `json:"title"`
	} `json:"value"`
	Next string `json:"next"`
}

// FindArea finds the first area on a board whose title matches, ignoring
// case and the spaces around it, and gives back its ID.
func (client *Client) FindArea(boardContext context.Context, muralID string, title string) (string, error) {
	wanted := strings.TrimSpace(title)
	found := ""

	listError := client.listWidgets(boardContext, muralID, areasFilter, "", func(page widgetsAnswer) bool {
		for _, area := range page.Value {
			if strings.EqualFold(strings.TrimSpace(area.Title), wanted) {
				found = area.ID

				return false
			}
		}

		return true
	})
	if listError != nil {
		return "", listError
	}

	if found == "" {
		return "", fmt.Errorf("%w: %q", murals.ErrNoArea, wanted)
	}

	return found, nil
}

// CountStickyNotes counts the sticky notes on a board, or in one area when
// areaID is not empty.
func (client *Client) CountStickyNotes(boardContext context.Context, muralID string, areaID string) (int, error) {
	count := 0

	listError := client.listWidgets(boardContext, muralID, stickyNotesFilter, areaID, func(page widgetsAnswer) bool {
		count += len(page.Value)

		return true
	})
	if listError != nil {
		return 0, listError
	}

	return count, nil
}

// listWidgets reads a board's widgets of one type, inside a parent if one is
// given, page by page, handing each page to take until it reports false or
// the pages run out.
func (client *Client) listWidgets(
	listContext context.Context, muralID string, widgetType string, parentID string, take func(widgetsAnswer) bool,
) error {
	next := ""

	for range widgetPagesMax {
		query := url.Values{"limit": {strconv.Itoa(resultsPageSize)}, "type": {widgetType}}
		if parentID != "" {
			query.Set("parentId", parentID)
		}

		if next != "" {
			query.Set("next", next)
		}

		// Mural's filter names hold spaces, written %20 as an address's
		// query has them rather than as a form's plus.
		path := muralsPath + muralID + widgetsPath + "?" + strings.ReplaceAll(query.Encode(), "+", "%20")

		answer, callError := client.call(listContext, http.MethodGet, path, muralID, nil)
		if callError != nil {
			return callError
		}

		var page widgetsAnswer

		decodeError := json.Unmarshal(answer, &page)
		if decodeError != nil {
			return fmt.Errorf("%w: the answer is not widgets", murals.ErrUnreachable)
		}

		if !take(page) || page.Next == "" {
			return nil
		}

		next = page.Next
	}

	return nil
}

// stickyNotePath is the address sticky notes are added at, under a mural's
// own, as Mural documents it: a post of an array of notes.
const stickyNotePath = "/widgets/sticky-note"

// stickyNoteShape is the shape every added note takes.
const stickyNoteShape = "rectangle"

// stickyNoteBody is one sticky note as adding posts it: plain text, so
// nothing in it is read as markup, at a place inside its area.
type stickyNoteBody struct {
	Shape    string `json:"shape"`
	Text     string `json:"text"`
	X        int    `json:"x"`
	Y        int    `json:"y"`
	ParentID string `json:"parentId"`
}

// AddStickyNote adds one sticky note to an area of a board.
func (client *Client) AddStickyNote(boardContext context.Context, muralID string, note murals.StickyNote) error {
	_, callError := client.call(boardContext, http.MethodPost, muralsPath+muralID+stickyNotePath, muralID,
		[]stickyNoteBody{{Shape: stickyNoteShape, Text: note.Text, X: note.X, Y: note.Y, ParentID: note.AreaID}})

	return callError
}

// areaPath is the address areas are made at, under a mural's own, as Mural
// documents it.
const areaPath = "/widgets/area"

// A made area's place and size: the board's top left corner, which the person
// can move it from, and room for five rows of five notes.
const (
	madeAreaSide = 790
)

// areaBody is an area as making it posts it.
type areaBody struct {
	Title  string `json:"title"`
	X      int    `json:"x"`
	Y      int    `json:"y"`
	Width  int    `json:"width"`
	Height int    `json:"height"`
}

// areaAnswer is the area Mural made.
type areaAnswer struct {
	Value struct {
		ID string `json:"id"`
	} `json:"value"`
}

// CreateArea makes an area with a title at the board's top left corner and
// gives back its ID.
func (client *Client) CreateArea(boardContext context.Context, muralID string, title string) (string, error) {
	answer, callError := client.call(boardContext, http.MethodPost, muralsPath+muralID+areaPath, muralID,
		areaBody{Title: strings.TrimSpace(title), X: 0, Y: 0, Width: madeAreaSide, Height: madeAreaSide})
	if callError != nil {
		return "", callError
	}

	var made areaAnswer

	decodeError := json.Unmarshal(answer, &made)
	if decodeError != nil || made.Value.ID == "" {
		return "", fmt.Errorf("%w: the answer is not an area", murals.ErrUnreachable)
	}

	return made.Value.ID, nil
}

// widgetPath is the address of one widget, under a mural's own.
const widgetPath = "/widgets/"

// widgetIDPattern is the shape of a widget's ID, as Mural gives it, checked
// before it goes into an address.
var widgetIDPattern = regexp.MustCompile(`^[A-Za-z0-9_.:-]{1,128}$`)

// widgetAnswer is one widget as Mural gives it: the link that opens the board
// at it.
type widgetAnswer struct {
	Value struct {
		ViewLink string `json:"viewLink"`
	} `json:"value"`
}

// WidgetLink gives the link that opens a board at one of its widgets, as Mural
// gives it, and only a link to Mural itself.
func (client *Client) WidgetLink(boardContext context.Context, muralID string, widgetID string) (string, error) {
	if !widgetIDPattern.MatchString(widgetID) {
		return "", fmt.Errorf("%w: not a widget ID", murals.ErrNotFound)
	}

	answer, callError := client.call(boardContext, http.MethodGet, muralsPath+muralID+widgetPath+widgetID, muralID, nil)
	if callError != nil {
		return "", callError
	}

	var widget widgetAnswer

	decodeError := json.Unmarshal(answer, &widget)
	if decodeError != nil {
		return "", fmt.Errorf("%w: the answer is not a widget", murals.ErrUnreachable)
	}

	link, parseError := url.Parse(widget.Value.ViewLink)
	if parseError != nil || link.Scheme != "https" || link.Host != murals.Host {
		return "", fmt.Errorf("%w: the widget's link is not Mural's", murals.ErrUnreachable)
	}

	return link.String(), nil
}
