package fui

import "github.com/egoist/mygo/ui"

// MenuSeparator creates the line between groups of items in a menu, 1 DIP
// of the theme's second neutral stroke with 4 DIPs above and below it.
func MenuSeparator(c *Context) ui.Element {
	return Divider(c).MarginY(4).Role(ui.RoleSeparator)
}

// MenuBarItem is one title of a menu bar, and the menu of items under it.
type MenuBarItem struct {
	// Label is the title shown along the bar.
	Label string
	// Items are the rows of the menu the title opens.
	Items []MenuItem
	// Disabled grays the title out and keeps its menu from opening.
	Disabled bool
}

// MenuBar creates a Fluent menu bar: a row of titles, each of which opens
// a Fluent menu of items below it by the pointer, or for Enter, Space, Up
// or Down from the keyboard. A choice or Escape closes the menu, and
// choosing an item runs its OnSelect.
func MenuBar(c *Context, items []MenuBarItem) ui.Element {
	t := c.Theme
	row := ui.Row(c.Context).Height(32).Gap(2).AlignItems(ui.Center).
		Role(ui.RoleMenuBar).Shrink(0)
	row.Children(func() {
		for i, it := range items {
			it := it
			open := ui.Local(row, menuBarOpenKey{index: i}, func() bool { return false })
			m := ui.MenuBase(c.Context, open)
			fg := t.C.NeutralForeground1
			if it.Disabled {
				fg = t.C.NeutralForegroundDisabled
			}
			trigger := m.Trigger.Height(32).Padding(0, 12).Gap(6).
				Radius(t.R.Medium).TextColor(fg).
				Disabled(it.Disabled).DimDisabled(false)
			if !it.Disabled && (*open || trigger.Hovered()) {
				trigger.Background(t.C.NeutralBackground3)
			}
			trigger.Children(func() {
				styledText(c, t.T.Body1, it.Label, fg).SingleLine()
			})
			m.Popup(menuPopup(c, m, it.Items))
		}
	})
	return row
}

// menuBarOpenKey keys the open state of one title of a menu bar.
type menuBarOpenKey struct{ index int }

// ItemDelegate creates a standard row of a list or a menu: a title, an
// optional subtitle, and the brand bar of the row chosen. It runs onClick
// when pressed.
func ItemDelegate(c *Context, title, subtitle string, selected bool, onClick func()) ui.Element {
	t := c.Theme
	e := ui.ButtonBase(c.Context).Height(36).FillWidth().Padding(0, 12).
		Gap(8).Radius(t.R.Medium).Justify(ui.Start)
	if selected || e.Hovered() {
		e.Background(t.C.NeutralBackground3)
	}
	e.AccessSelected(selected)
	if onClick != nil {
		e.OnClick(onClick)
	}
	e.Children(func() {
		if selected {
			bar := ui.Box(c.Context).Absolute().Start(0).Top(0).Bottom(0).Width(2)
			bar.Background(t.C.BrandStroke1)
		}
		col := ui.Column(c.Context).Gap(0).Justify(ui.Center).Shrink(1)
		col.Children(func() {
			styledText(c, t.T.Body1, title, t.C.NeutralForeground1).SingleLine()
			if subtitle != "" {
				styledText(c, t.T.Caption1, subtitle, t.C.NeutralForeground3).
					SingleLine()
			}
		})
	})
	return e
}
