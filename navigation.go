package fui

import "github.com/egoist/mygo/ui"

// TabsAppearance is the look of a tab list, of Fluent 2's two tab styles.
type TabsAppearance int

const (
	// TabsUnderline marks the tab chosen with a line under it, as along the
	// top of a page.
	TabsUnderline TabsAppearance = iota
	// TabsPills sets the tabs in a rounded track, the one chosen showing as
	// a raised segment.
	TabsPills
)

// TabsProps change how a tab list looks. The zero value is an underline
// row.
type TabsProps struct{ Appearance TabsAppearance }

// Tabs creates a tab list over labels, of which *selected is the index
// chosen: a click chooses a tab, as do the arrows, Home and End while one
// has the keyboard focus, which the base keeps.
func Tabs(c *Context, selected *int, labels []string, p ...TabsProps) ui.Element {
	props := TabsProps{}
	if len(p) > 0 {
		props = p[0]
	}
	t := c.Theme
	tabs := ui.TabsBase(c.Context, selected, len(labels))
	list := tabs.List
	if props.Appearance == TabsPills {
		list.Padding(3).Radius(t.R.Medium).Background(t.C.NeutralBackground3)
	} else {
		list.Gap(8).BorderWidth(0, 0, 1, 0).BorderColor(t.C.NeutralStroke2)
	}
	list.Children(func() {
		for i, label := range labels {
			chosen := i == *selected
			style, fg := t.T.Body1, t.C.NeutralForeground2
			if chosen {
				style, fg = t.T.Body1Strong, t.C.NeutralForeground1
			}
			tab := tabs.Tab(i)
			if props.Appearance == TabsPills {
				tab.Height(26).Padding(0, 12).Radius(t.R.Medium)
				if chosen {
					tab.Background(t.C.NeutralBackground1)
					t.Shadow(tab, 2)
				}
			} else {
				tab.Height(40).Padding(0, 8).BorderWidth(0, 0, 2, 0)
				if chosen {
					tab.BorderColor(t.C.BrandStroke1)
				} else {
					// The line under the list shows through where this tab
					// is, and the tab takes the hover instead.
					tab.BorderColor(ui.Transparent)
					if tab.Hovered() {
						tab.Background(t.C.NeutralBackground3)
					}
				}
			}
			tab.Children(func() {
				style.Apply(ui.Text(c.Context, label)).SingleLine().TextColor(fg)
			})
		}
	})
	return list
}

// BreadcrumbProps change how a breadcrumb looks. The zero value is an
// unnamed trail.
type BreadcrumbProps struct {
	// Label names the trail as a navigation landmark.
	Label string
}

// Breadcrumb creates a path of items, of which a click on any but the last
// sets *chosen to its index; the last is where the user is.
func Breadcrumb(c *Context, items []string, chosen *int, p ...BreadcrumbProps) ui.Element {
	props := BreadcrumbProps{}
	if len(p) > 0 {
		props = p[0]
	}
	t := c.Theme
	row := ui.Row(c.Context).Gap(4).AlignItems(ui.Center).Role(ui.RoleNavigation)
	if props.Label != "" {
		row.Label(props.Label)
	}
	row.Children(func() {
		for i, item := range items {
			if i > 0 {
				ui.Icon(c.Context, ChevronRight).FontSize(12).TextColor(t.C.NeutralForeground3)
			}
			if i == len(items)-1 {
				t.T.Body1Strong.Apply(ui.Text(c.Context, item)).SingleLine().
					TextColor(t.C.NeutralForeground1).Current(ui.CurrentPage)
				continue
			}
			i := i
			link := ui.ButtonBase(c.Context).Height(24).Padding(0, 4).Radius(t.R.Medium)
			link.Shrink(1)
			if link.Hovered() {
				link.Background(t.C.NeutralBackground3)
			}
			if link.Clicked() {
				*chosen = i
			}
			link.Children(func() {
				t.T.Body1.Apply(ui.Text(c.Context, item)).SingleLine().
					TextColor(t.C.NeutralForeground2)
			})
		}
	})
	return row
}

// LinkProps change how a link looks. The zero value is a brand-colored link
// that opens in the browser.
type LinkProps struct {
	// Subtle draws the link in the text color, as a link within a page.
	Subtle bool
	// External marks a link that leaves the app, with an icon after it.
	External bool
}

// Hyperlink creates a link labelled label that opens url in the browser, or
// with Enter while it has the keyboard focus. It is Fluent 2's Link renamed
// because package fui already names an icon Link in icons.go.
func Hyperlink(c *Context, label, url string, p ...LinkProps) ui.Element {
	props := LinkProps{}
	if len(p) > 0 {
		props = p[0]
	}
	t := c.Theme
	row := ui.Row(c.Context).Gap(2)
	row.Children(func() {
		link := ui.Link(c.Context, label, url)
		fg := t.C.BrandForegroundLink
		switch {
		case props.Subtle:
			fg = t.C.NeutralForeground1
		case link.Hovered():
			fg = t.C.BrandForeground2
		}
		link.TextColor(fg)
		if props.External {
			ui.Icon(c.Context, Open).FontSize(12).TextColor(fg)
		}
	})
	return row
}

// AccordionItem is a section of an Accordion: the title of its header, and
// what its body builds while the section is open.
type AccordionItem struct {
	// Title names the section in its header.
	Title string
	// Body builds the content below the header while the section is open.
	Body func()
}

// AccordionProps change how an accordion opens. The zero value opens one
// section at a time.
type AccordionProps struct {
	// Multiple leaves the other sections open as one opens.
	Multiple bool
}

// Accordion creates sections one above the other, each opening and closing
// on its own, a click or Enter and Space on its header doing it, as Up and
// Down move between the headers.
func Accordion(c *Context, items []AccordionItem, p ...AccordionProps) ui.Element {
	props := AccordionProps{}
	if len(p) > 0 {
		props = p[0]
	}
	t := c.Theme
	acc := ui.AccordionBase(c.Context)
	open := ui.Local(acc.Root, "open", func() []bool { return make([]bool, len(items)) })
	if len(*open) != len(items) {
		*open = make([]bool, len(items))
	}
	sections := *open
	acc.Root.Gap(2).Children(func() {
		for i := range items {
			section := acc.Item(&sections[i])
			header := section.Trigger
			header.Height(40).Padding(0, 12).Radius(t.R.Medium).Gap(8).AlignItems(ui.Center)
			if header.Hovered() {
				header.Background(t.C.NeutralBackground3)
			}
			if !props.Multiple {
				i := i
				header.OnChange(func() {
					if !sections[i] {
						return
					}
					for j := range sections {
						if j != i {
							sections[j] = false
						}
					}
				})
			}
			header.Children(func() {
				t.T.Body1Strong.Apply(ui.Text(c.Context, items[i].Title)).SingleLine().
					TextColor(t.C.NeutralForeground1).Grow(1)
				ui.Icon(c.Context, ChevronDown).FontSize(16).
					TextColor(t.C.NeutralForeground1).Rotate(180 * section.Progress())
			})
			if items[i].Body != nil {
				body := section.Panel(items[i].Body)
				if body.ID() != 0 {
					t.T.Body1.Apply(body).TextColor(t.C.NeutralForeground2).Padding(0, 12, 12)
				}
			}
		}
	})
	return acc.Root
}

// ToolbarProps change how a toolbar looks. The zero value is an unnamed
// toolbar.
type ToolbarProps struct {
	// Label names the toolbar for assistive technology.
	Label string
}

// Toolbar creates a row of controls, as above a page: one stop of Tab, with
// Left and Right moving the focus among its controls.
func Toolbar(c *Context, build func(), p ...ToolbarProps) ui.Element {
	return navigationBar(c, build, p, false)
}

// CommandBar creates a toolbar with a line under it, as the bar along the
// top of an app's window.
func CommandBar(c *Context, build func(), p ...ToolbarProps) ui.Element {
	return navigationBar(c, build, p, true)
}

func navigationBar(c *Context, build func(), p []ToolbarProps, bar bool) ui.Element {
	props := ToolbarProps{}
	if len(p) > 0 {
		props = p[0]
	}
	t := c.Theme
	row := ui.Row(c.Context).Height(40).Gap(4).AlignItems(ui.Center).
		Radius(t.R.Medium).Background(t.C.NeutralBackground1)
	row.Role(ui.RoleToolbar).FocusGroup(ui.Horizontal)
	if props.Label != "" {
		row.Label(props.Label)
	}
	if bar {
		row.Padding(4, 8).BorderWidth(0, 0, 1, 0).BorderColor(t.C.NeutralStroke2)
	} else {
		row.Padding(4)
	}
	row.Children(build)
	return row
}

// NavItem is an entry of a Nav: its label, an optional icon and whether it
// may be chosen.
type NavItem struct {
	// Label names the item, after its icon.
	Label string
	// Icon shows before the label, nil for none.
	Icon *ui.SVG
	// Disabled draws the item as unavailable, taking no clicks.
	Disabled bool
}

// NavProps change how a nav looks. The zero value is a nav without a
// footer.
type NavProps struct {
	// Label names the nav for assistive technology.
	Label string
	// Footer builds below the items, as the account at the bottom of a
	// sidebar.
	Footer func()
}

// Nav creates a vertical list of navigation items, of which a click sets
// *selected to its index. It is a navigation landmark named by Label.
func Nav(c *Context, items []NavItem, selected *int, p ...NavProps) ui.Element {
	props := NavProps{}
	if len(p) > 0 {
		props = p[0]
	}
	t := c.Theme
	col := ui.Column(c.Context).Width(240).Gap(2).Padding(4).Role(ui.RoleNavigation)
	if props.Label != "" {
		col.Label(props.Label)
	}
	col.Children(func() {
		for i := range items {
			item := items[i]
			chosen := i == *selected
			fg, style := t.C.NeutralForeground2, t.T.Body1
			if chosen {
				fg, style = t.C.NeutralForeground1, t.T.Body1Strong
			}
			if item.Disabled {
				fg = t.C.NeutralForegroundDisabled
			}
			row := ui.ButtonBase(c.Context).Height(40).Padding(0, 8).Radius(t.R.Medium).
				Gap(8).AlignItems(ui.Center).Disabled(item.Disabled).DimDisabled(false)
			// The bar of the item chosen holds its room while it is not
			// chosen, so that labels do not shift as the choice moves.
			row.BorderWidth(0, 0, 0, 3).BorderColor(ui.Transparent)
			if chosen {
				row.Background(t.C.NeutralBackground3).BorderColor(t.C.BrandStroke1)
			} else if row.Hovered() {
				row.Background(t.C.NeutralBackground3)
			}
			if row.Clicked() {
				*selected = i
			}
			row.Children(func() {
				if item.Icon != nil {
					ui.Icon(c.Context, item.Icon).FontSize(20).TextColor(fg)
				}
				style.Apply(ui.Text(c.Context, item.Label)).SingleLine().
					TextColor(fg).Grow(1)
			})
		}
	})
	col.Children(props.Footer)
	return col
}
