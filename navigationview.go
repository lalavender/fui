package fui

import "github.com/egoist/mygo/ui"

// Metrics of the navigation pane.
const (
	navigationPaneWidth    = 240
	navigationCompactWidth = 48
	navigationRowHeight    = 40
	navigationIndent       = 12
)

// NavigationViewProps change what a NavigationView shows around its pane.
// The zero value is a 240 DIP pane titled by its rows, with no footer and
// no logo.
type NavigationViewProps struct {
	// Logo shows above the rows, at the left of the title.
	Logo *ui.SVG
	// Title names the app at the top of the pane.
	Title string
	// PaneWidth is the width of the pane, 240 when zero.
	PaneWidth float32
	// Footer nodes show under the rows, as the account of a sidebar. Nil
	// shows the state's own Footer instead.
	Footer []PaneNode
	// OnSelect runs when a row is chosen, with its key and its URL.
	OnSelect func(key, url string)
	// Content builds the page beside the pane.
	Content func(*Context)
	// Header builds a band under the title, above the rows, as a search
	// field of the app's own.
	Header func(*Context)
}

// NavigationView creates the Fluent navigation of s: a pane on the left
// with a header, the rows of s.Items and the nodes of the footer, and the
// page props.Content builds in the room that is left, which scrolls.
//
// The pane is 240 DIPs wide, or 48 in s.Compact, where the rows show their
// icons alone with a tooltip. A click on a row sets s.Current to its key
// and reports it to OnSelect; an expander opens and closes through its
// Expanded pointer, or through state of its own when that pointer is nil.
// Headers, separators and empty nodes group the rows. Rows take the
// keyboard focus, Up and Down move between them, and Enter chooses.
func NavigationView(c *Context, s *NavigationState, p ...NavigationViewProps) ui.Element {
	props := NavigationViewProps{}
	if len(p) > 0 {
		props = p[0]
	}
	if s == nil {
		s = &NavigationState{}
	}
	t := c.Theme
	footer := props.Footer
	if footer == nil {
		footer = s.Footer
	}
	width := float32(navigationPaneWidth)
	if s.Compact {
		width = navigationCompactWidth
	} else if props.PaneWidth > 0 {
		width = props.PaneWidth
	}
	row := ui.Row(c.Context).FillWidth().FillHeight().AlignItems(ui.Stretch)
	row.Children(func() {
		pane := ui.Column(c.Context).Width(width).FillHeight().Shrink(0).
			Background(t.C.NeutralBackground1).
			BorderWidth(0, 1, 0, 0).BorderColor(t.C.NeutralStroke2)
		pane.Children(func() {
			navigationHeader(c, s, props)
			if props.Header != nil {
				props.Header(c)
			}
			scroll := ui.Scroll(c.Context).Grow(1).Shrink(1)
			scroll.Children(func() {
				rows := ui.Column(c.Context).FillWidth().
					Role(ui.RoleNavigation).
					Label(firstNonEmpty(props.Title, "Navigation")).
					FocusGroup(ui.Vertical)
				rows.Children(func() {
					navigationNodes(c, s, s.Items, 0, props.OnSelect)
					ui.Spacer(c.Context)
					navigationNodes(c, s, footer, 0, props.OnSelect)
				})
			})
		})
		content := ui.Scroll(c.Context).Grow(1).Shrink(1).FillHeight().
			Scrollbars(true)
		content.Children(func() {
			column := ui.Column(c.Context).FillWidth().AlignItems(ui.Stretch)
			column.Children(func() {
				if props.Content != nil {
					props.Content(c)
				}
			})
		})
	})
	return row
}

// navigationHeader builds the 48 DIP band over the rows: the button that
// folds the pane, the logo and the title, which compact mode leaves out.
func navigationHeader(c *Context, s *NavigationState, p NavigationViewProps) {
	t := c.Theme
	header := ui.Row(c.Context).Height(48).FillWidth().Shrink(0).Gap(8).
		AlignItems(ui.Center)
	if !s.Compact {
		header.Padding(0, 12)
	}
	header.Children(func() {
		button := ui.ButtonBase(c.Context).Size(32, 32).Padding(0).Gap(0).
			Radius(t.R.Medium).Label("Toggle navigation")
		if s.Compact {
			button.Width(navigationCompactWidth)
		}
		if button.Hovered() {
			button.Background(t.C.NeutralBackground3)
		}
		if button.Clicked() {
			s.Compact = !s.Compact
		}
		button.Children(func() {
			ui.Icon(c.Context, MenuIcon).FontSize(16).
				TextColor(t.C.NeutralForeground1)
		})
		if s.Compact {
			return
		}
		if p.Logo != nil {
			ui.Icon(c.Context, p.Logo).FontSize(20).
				TextColor(t.C.BrandForeground1)
		}
		if p.Title != "" {
			t.T.Body1Strong.Apply(ui.Text(c.Context, p.Title)).SingleLine().
				TextColor(t.C.NeutralForeground1).Grow(1)
		}
	})
}

// navigationNodes builds one level of the pane's tree, indenting children
// by the room the rows above them take.
func navigationNodes(c *Context, s *NavigationState, nodes []PaneNode, indent float32, onSelect func(key, url string)) {
	for _, node := range nodes {
		switch n := node.(type) {
		case PaneItem:
			navigationItem(c, s, n, indent, onSelect)
		case *PaneItem:
			if n != nil {
				navigationItem(c, s, *n, indent, onSelect)
			}
		case PaneItemExpander:
			navigationExpander(c, s, n, indent, onSelect)
		case *PaneItemExpander:
			if n != nil {
				navigationExpander(c, s, *n, indent, onSelect)
			}
		case PaneItemHeader:
			navigationGroupHeader(c, s, n, indent)
		case *PaneItemHeader:
			if n != nil {
				navigationGroupHeader(c, s, *n, indent)
			}
		case PaneItemSeparator:
			navigationSeparator(c, n)
		case *PaneItemSeparator:
			if n != nil {
				navigationSeparator(c, *n)
			}
		case PaneItemEmpty, *PaneItemEmpty:
			ui.Box(c.Context).Height(8).FillWidth()
		}
	}
}

// navigationItem builds a row that chooses a page.
func navigationItem(c *Context, s *NavigationState, item PaneItem, indent float32, onSelect func(key, url string)) {
	t := c.Theme
	selected := item.Key != "" && s.Current == item.Key
	e := navigationRow(c)
	e.Disabled(item.Disabled).DimDisabled(false).AccessSelected(selected)
	if s.Compact {
		e.Padding(0).Justify(ui.Center).Label(item.Title).Tooltip(item.Title)
	} else {
		e.Padding(0, 8).PaddingLeft(8 + indent)
	}
	fg := t.C.NeutralForeground2
	switch {
	case item.Disabled:
		fg = t.C.NeutralForegroundDisabled
	case selected:
		fg = t.C.NeutralForeground1
		e.Background(t.C.NeutralBackground3).BorderColor(t.C.BrandStroke1)
	case e.Hovered():
		e.Background(t.C.NeutralBackground3)
	}
	if !item.Disabled && e.Clicked() {
		s.Current = item.Key
		if onSelect != nil {
			onSelect(item.Key, item.URL)
		}
	}
	e.Children(func() {
		if item.Icon != nil {
			ui.Icon(c.Context, item.Icon).FontSize(16).TextColor(fg)
		}
		if s.Compact {
			return
		}
		t.T.Body1.Apply(ui.Text(c.Context, item.Title)).SingleLine().
			TextColor(fg).Grow(1)
		if item.Badge > 0 {
			CounterBadge(c, item.Badge)
		}
	})
}

// paneOpenKey keys the open state of an expander whose caller keeps none.
type paneOpenKey struct{ key, title string }

// navigationExpander builds a row that opens a group of rows.
func navigationExpander(c *Context, s *NavigationState, item PaneItemExpander, indent float32, onSelect func(key, url string)) {
	t := c.Theme
	e := navigationRow(c)
	if s.Compact {
		e.Padding(0).Justify(ui.Center).Label(item.Title).Tooltip(item.Title)
	} else {
		e.Padding(0, 8).PaddingLeft(8 + indent)
	}
	open := item.Expanded
	if open == nil {
		open = ui.Local(e, paneOpenKey{item.Key, item.Title}, func() bool { return false })
	}
	expanded := open != nil && *open
	fg := t.C.NeutralForeground2
	if e.Hovered() {
		fg = t.C.NeutralForeground1
		e.Background(t.C.NeutralBackground3)
	}
	if e.Clicked() {
		if item.Expanded != nil {
			*item.Expanded = !*item.Expanded
		} else if open != nil {
			*open = !*open
		}
	}
	e.Children(func() {
		if item.Icon != nil {
			ui.Icon(c.Context, item.Icon).FontSize(16).TextColor(fg)
		}
		if s.Compact {
			return
		}
		t.T.Body1.Apply(ui.Text(c.Context, item.Title)).SingleLine().
			TextColor(fg).Grow(1)
		icon := ChevronDown
		if expanded {
			icon = ChevronUp
		}
		ui.Icon(c.Context, icon).FontSize(16).TextColor(t.C.NeutralForeground3)
	})
	if !expanded {
		return
	}
	childIndent := indent + navigationIndent
	if s.Compact {
		childIndent = 0
	}
	navigationNodes(c, s, item.Children, childIndent, onSelect)
}

// navigationRow is the base of every row of the pane: 40 DIPs high, with
// the room of the brand bar at its left, which the chosen row fills.
func navigationRow(c *Context) ui.Element {
	t := c.Theme
	return ui.ButtonBase(c.Context).Height(navigationRowHeight).FillWidth().
		Shrink(0).Gap(8).AlignItems(ui.Center).Justify(ui.Start).
		Radius(t.R.Medium).
		BorderWidth(0, 0, 0, 3).BorderColor(ui.Transparent)
}

// navigationGroupHeader builds the caption above a group of rows, which
// compact mode leaves out.
func navigationGroupHeader(c *Context, s *NavigationState, header PaneItemHeader, indent float32) {
	if s.Compact {
		return
	}
	t := c.Theme
	row := ui.Row(c.Context).Height(navigationRowHeight).FillWidth().Shrink(0).
		AlignItems(ui.Center).Padding(0, 8).PaddingLeft(8 + indent)
	row.Children(func() {
		t.T.Caption1.Apply(ui.Text(c.Context, header.Title)).
			FontWeight(WeightSemibold).
			TextColor(t.C.NeutralForeground3).SingleLine()
	})
}

// navigationSeparator builds the line between groups of rows.
func navigationSeparator(c *Context, separator PaneItemSeparator) {
	space := separator.Space
	if space <= 0 {
		space = 8
	}
	ui.Box(c.Context).Height(1).FillWidth().Shrink(0).
		Background(c.Theme.C.NeutralStroke2).MarginY(space)
}
