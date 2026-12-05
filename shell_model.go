package fui

import "github.com/egoist/mygo/ui"

// PaneNode is one node of a NavigationView's pane: an item, an expander,
// a header, a separator or an empty slot.
type PaneNode interface{ paneNode() }

// PaneItem is a pane row that chooses a page.
type PaneItem struct {
	Key      string
	Title    string
	URL      string
	Icon     *ui.SVG
	Badge    int
	Disabled bool
}

func (PaneItem) paneNode() {}

// PaneItemExpander is a pane row that holds more nodes and opens.
type PaneItemExpander struct {
	Key      string
	Title    string
	Icon     *ui.SVG
	Expanded *bool
	Children []PaneNode
}

func (PaneItemExpander) paneNode() {}

// PaneItemHeader is a caption above a group of rows.
type PaneItemHeader struct {
	Key   string
	Title string
}

func (PaneItemHeader) paneNode() {}

// PaneItemSeparator is a line between rows.
type PaneItemSeparator struct {
	// Space is the room above and below the line, 8 when zero.
	Space float32
}

func (PaneItemSeparator) paneNode() {}

// PaneItemEmpty is a gap in the pane.
type PaneItemEmpty struct{}

func (PaneItemEmpty) paneNode() {}

// NavigationState is what a NavigationView shows and which row it has
// chosen.
type NavigationState struct {
	Items   []PaneNode
	Footer  []PaneNode
	Current string
	// Compact collapses the pane to icons.
	Compact bool
}

// DisplayMode is how wide a NavigationView draws its pane.
type DisplayMode int

const (
	// DisplayExpanded shows the pane with labels, 240 wide.
	DisplayExpanded DisplayMode = iota
	// DisplayCompact shows icon rows only, 48 wide.
	DisplayCompact
)

// WindowProps describe a Fluent window's chrome and size. The zero value
// is a light 960x640 window with its own minimize, maximize and close
// buttons.
type WindowProps struct {
	Title      string
	Width      float32
	Height     float32
	MinWidth   float32
	MinHeight  float32
	Icon       *ui.SVG
	Dark       bool
	StayOnTop  bool
	AutoCenter bool
	Loading    bool
	Background ui.Color
	// HideMinimize, HideMaximize and HideClose leave the matching button
	// off the app bar, as a dialog does.
	HideMinimize bool
	HideMaximize bool
	HideClose    bool
	// HideDark leaves the light and dark toggle off the app bar.
	HideDark bool
	// ShowStayOnTop adds the pin that keeps the window above the others.
	ShowStayOnTop bool
	// ContentPadding is the room around the content under the app bar, 0
	// for none.
	ContentPadding float32
}

// PageProps describe a page's heading and actions.
type PageProps struct {
	Title    string
	Subtitle string
	Actions  func()
}
