package fui

import (
	"time"

	"github.com/egoist/mygo/ui"
)

// DialogProps change how a dialog looks or acts. A dialog called without
// props closes when its backdrop is pressed; giving props hands that to
// CloseOnBackdrop, whose zero value keeps the dialog open, as one with
// unsaved changes does.
type DialogProps struct {
	// Subtitle is a second, quieter line under the title.
	Subtitle string
	// Width is the panel's width, 480 when zero.
	Width float32
	// CloseOnBackdrop closes the dialog on a press on its backdrop.
	CloseOnBackdrop bool
}

// Dialog creates a Fluent modal dialog over the window while *open is
// true, with a title, an optional subtitle and a body that builds its own
// content and actions. Escape and a press on the backdrop set *open to
// false, unless CloseOnBackdrop keeps the press from closing it. It
// returns the panel, or the zero element while closed.
func Dialog(c *Context, open *bool, title string, body func(), p ...DialogProps) ui.Element {
	t := c.Theme
	props := DialogProps{CloseOnBackdrop: len(p) == 0}
	if len(p) > 0 {
		props = p[0]
	}
	width := props.Width
	if width <= 0 {
		width = 480
	}
	panel := ui.DialogBase(c.Context, open, func(backdrop, panel ui.Element) {
		backdrop.Background(t.C.Backdrop)
		if !props.CloseOnBackdrop && backdrop.Clicked() {
			// The base closed it on this press; keep it open.
			*open = true
		}
		panel.Width(width).Padding(24).Gap(12).Radius(t.R.XLarge).
			Background(t.C.NeutralBackground1).Label(title)
		t.Shadow(panel, 64)
		panel.Children(func() {
			ui.Column(c.Context).Gap(4).Children(func() {
				styledText(c, t.T.Title1, title, t.C.NeutralForeground1)
				if props.Subtitle != "" {
					styledText(c, t.T.Body1, props.Subtitle, t.C.NeutralForeground3)
				}
			})
			if body != nil {
				body()
			}
		})
	})
	return panel
}

// DrawerPlacement is the side of the window a drawer comes from.
type DrawerPlacement int

const (
	// DrawerRight is the right edge of the window, the zero value.
	DrawerRight DrawerPlacement = iota
	// DrawerLeft is the left edge of the window.
	DrawerLeft
)

// DrawerProps change how a drawer looks. The zero value is a 320 DIP wide
// drawer at the right edge.
type DrawerProps struct {
	// Width is the sheet's width, 320 when zero.
	Width float32
	// Placement is the edge the sheet is attached to.
	Placement DrawerPlacement
}

// Drawer creates a Fluent side sheet over the window while *open is true,
// as tall as the window and pinned to the edge Placement names, with a
// title, a dismiss button and a body that builds its own content. Escape,
// a press on the backdrop and the dismiss button set *open to false. It
// returns the panel, or the zero element while closed.
func Drawer(c *Context, open *bool, title string, body func(), p ...DrawerProps) ui.Element {
	t := c.Theme
	props := DrawerProps{}
	if len(p) > 0 {
		props = p[0]
	}
	width := props.Width
	if width <= 0 {
		width = 320
	}
	panel := ui.DialogBase(c.Context, open, func(backdrop, panel ui.Element) {
		backdrop.Background(t.C.Backdrop)
		// The base centers the panel, and AlignItems moves it to the
		// edge asked for.
		if props.Placement == DrawerLeft {
			backdrop.AlignItems(ui.Start)
		} else {
			backdrop.AlignItems(ui.End)
		}
		panel.Width(width).FillHeight().Padding(20).Gap(16).Radius(0).
			Background(t.C.NeutralBackground1).Label(title)
		t.Shadow(panel, 64)
		panel.Children(func() {
			ui.Row(c.Context).Gap(8).AlignItems(ui.Center).Children(func() {
				styledText(c, t.T.Title2, title, t.C.NeutralForeground1).Grow(1)
				if IconButton(c, Dismiss, "Close", ButtonProps{Appearance: AppearanceSubtle}).Clicked() {
					*open = false
				}
			})
			if body != nil {
				body()
			}
		})
	})
	return panel
}

// PopoverProps change how a popover panel looks. The zero value is a panel
// as wide as its content, with 12 DIPs of padding.
type PopoverProps struct {
	// Width is the panel's width, as wide as its content when zero.
	Width float32
	// Padding is the space inside the panel, 12 when zero.
	Padding float32
}

// Popover creates a Fluent popover panel below anchor while *open is true,
// styled with the theme's surface and shadow. A press outside it or
// Escape sets *open to false. It returns the panel, or the zero element
// while closed.
func Popover(c *Context, anchor ui.Element, open *bool, body func(), p ...PopoverProps) ui.Element {
	t := c.Theme
	props := PopoverProps{}
	if len(p) > 0 {
		props = p[0]
	}
	pad := props.Padding
	if pad <= 0 {
		pad = 12
	}
	panel := ui.PopoverBase(c.Context, anchor, open, func(panel ui.Element) {
		panel.Padding(pad).Margin(4, 0, 0, 0).Radius(t.R.Large).
			Background(t.C.NeutralBackground1).Border(1, t.C.NeutralStroke2)
		t.Shadow(panel, 16)
		if props.Width > 0 {
			panel.Width(props.Width)
		}
		if body != nil {
			body()
		}
	})
	return panel
}

// Tooltip shows text in a Fluent tip above anchor while the pointer rests
// on it or the keyboard focus comes to it, and gives it as the anchor's
// description to assistive technology.
func Tooltip(c *Context, anchor ui.Element, text string) ui.Element {
	t := c.Theme
	anchor.Description(text)
	return ui.TooltipBase(c.Context, anchor, func(tip ui.Element) {
		tip.Padding(4, 8).Radius(t.R.Medium).MaxWidth(320).
			Background(t.C.NeutralBackgroundInvert)
		tip.Children(func() {
			styledText(c, t.T.Caption1, text, t.C.NeutralBackground1)
		})
	})
}

// MenuItem is one entry of a Fluent menu: an item to choose, a divider
// when Divider is set, or an item opening Submenu.
type MenuItem struct {
	// Label is the item's visible text.
	Label string
	// Icon shows beside the label, in the item's text color.
	Icon *ui.SVG
	// Shortcut is the key that does the same, shown at the item's end.
	Shortcut string
	// Disabled grays the item out and keeps the keys off it.
	Disabled bool
	// Divider draws a line in place of an item.
	Divider bool
	// Checked makes the item a check item showing a mark, which choosing
	// toggles.
	Checked *bool
	// Submenu makes the item open a menu of its own instead of being
	// chosen.
	Submenu []MenuItem
	// OnSelect runs after the item is chosen.
	OnSelect func()
}

// MenuButtonProps change how a menu button looks or acts. The zero value
// is a medium secondary button.
type MenuButtonProps struct {
	// Appearance is the face of the button.
	Appearance Appearance
	// Disabled keeps the button and its menu from opening.
	Disabled bool
}

// MenuButton creates a Fluent button showing label and a chevron, which
// opens a Fluent menu of items below it by the pointer, and by Enter,
// Space, Up or Down from the keyboard.
func MenuButton(c *Context, label string, items []MenuItem, p ...MenuButtonProps) ui.Element {
	t := c.Theme
	props := menuButtonProps(p)
	box := ui.Box(c.Context).Shrink(0)
	open := ui.Local(box, menuOpenKey, func() bool { return false })
	box.Children(func() {
		m := ui.MenuBase(c.Context, open)
		hovered, pressed := m.Trigger.Hovered(), m.Trigger.Pressed()
		bg, fg, stroke := buttonColors(t, ButtonProps{Appearance: props.Appearance, Disabled: props.Disabled}, hovered, pressed)
		m.Trigger.Height(32).Padding(0, 12).Gap(6).Radius(t.R.Medium).
			TextColor(fg).Disabled(props.Disabled).DimDisabled(false)
		if bg != ui.Transparent {
			m.Trigger.Background(bg)
		}
		if stroke != ui.Transparent {
			m.Trigger.Border(1, stroke)
		}
		m.Trigger.Children(func() {
			styledText(c, t.T.Body1Strong, label, fg)
			ui.Icon(c.Context, ChevronDown).FontSize(14).TextColor(fg)
		})
		m.Popup(menuPopup(c, m, items))
	})
	return box
}

// SplitButton creates a Fluent button of label joined to a chevron
// segment: one face and one border, the corners rounded on the outside
// only, the leading segment running onPrimary and the other opening a
// Fluent menu of items.
func SplitButton(c *Context, label string, onPrimary func(), items []MenuItem, p ...MenuButtonProps) ui.Element {
	t := c.Theme
	props := menuButtonProps(p)
	row := ui.Row(c.Context).Height(32).AlignItems(ui.Stretch).
		Radius(t.R.Medium).Shrink(0).Role(ui.RoleGroup)
	open := ui.Local(row, menuOpenKey, func() bool { return false })

	bg, fg, stroke := buttonColors(t, ButtonProps{Appearance: props.Appearance, Disabled: props.Disabled}, false, false)
	hoverBg, _, _ := buttonColors(t, ButtonProps{Appearance: props.Appearance, Disabled: props.Disabled}, true, false)
	inner := t.R.Medium
	if stroke != ui.Transparent {
		inner = max(t.R.Medium-1, 0)
		row.Border(1, stroke)
	}
	row.Background(bg)
	separator := t.C.NeutralStroke1
	if props.Appearance == AppearancePrimary {
		separator = t.C.BrandBackgroundPress
	}
	row.Children(func() {
		act := ui.ButtonBase(c.Context).Padding(0, 12).Gap(6).TextColor(fg).
			Radius(inner, 0, 0, inner).Disabled(props.Disabled).DimDisabled(false)
		if act.Hovered() && !props.Disabled {
			act.Background(hoverBg)
		}
		if onPrimary != nil {
			act.OnClick(onPrimary)
		}
		act.Children(func() {
			styledText(c, t.T.Body1Strong, label, fg)
		})
		ui.Box(c.Context).Width(1).Shrink(0).FillHeight().Background(separator)
		m := ui.MenuBase(c.Context, open)
		m.Trigger.Width(32).Padding(0, 0).Radius(0, inner, inner, 0).
			TextColor(fg).Label("More options").Disabled(props.Disabled).DimDisabled(false)
		if m.Trigger.Hovered() && !props.Disabled {
			m.Trigger.Background(hoverBg)
		}
		m.Trigger.Children(func() {
			ui.Icon(c.Context, ChevronDown).FontSize(14).TextColor(fg)
		})
		m.Popup(menuPopup(c, m, items))
	})
	return row
}

// ContextMenu gives target a Fluent menu of items, which opens where
// target is clicked with the secondary button, or below it for the menu
// key while it has the focus. It returns target.
func ContextMenu(c *Context, target ui.Element, items []MenuItem) ui.Element {
	open := ui.Local(target, menuOpenKey, func() bool { return false })
	m := ui.ContextMenuBase(c.Context, target, open)
	m.Popup(menuPopup(c, m, items))
	return m.Trigger
}

// Menu shows a Fluent menu of items below anchor while *open is true, with
// the keys, the highlight and the dismissal of a context menu.
func Menu(c *Context, open *bool, anchor ui.Element, items []MenuItem) ui.Element {
	m := ui.ContextMenuBase(c.Context, anchor, open)
	m.Popup(menuPopup(c, m, items))
	return m.Trigger
}

// menuOpenKey is where a menu button keeps whether its menu shows.
const menuOpenKey = "fui.menu.open"

func menuButtonProps(p []MenuButtonProps) MenuButtonProps {
	if len(p) > 0 {
		return p[0]
	}
	return MenuButtonProps{}
}

// menuPopup styles the menu's panel and builds the items in it.
func menuPopup(c *Context, m ui.MenuParts, items []MenuItem) func(ui.Element) {
	return func(panel ui.Element) {
		styleMenuPanel(c, panel)
		buildMenuItems(c, m, items)
	}
}

func styleMenuPanel(c *Context, panel ui.Element) {
	t := c.Theme
	panel.Padding(4).Radius(t.R.Large).Background(t.C.NeutralBackground1).
		Border(1, t.C.NeutralStroke2).MinWidth(200)
	t.Shadow(panel, 16)
}

func buildMenuItems(c *Context, m ui.MenuParts, items []MenuItem) {
	for i := range items {
		it := items[i]
		switch {
		case it.Divider:
			Divider(c).MarginY(4)
		case len(it.Submenu) > 0:
			item := m.SubmenuItem()
			styleMenuItem(c, item, it)
			item.Children(func() {
				menuItemContent(c, it, true)
			})
			m.Submenu(item, func(panel ui.Element) {
				styleMenuPanel(c, panel)
				buildMenuItems(c, m, it.Submenu)
			})
		default:
			var item ui.Element
			if it.Checked != nil {
				item = m.CheckItem(*it.Checked)
			} else {
				item = m.Item()
			}
			styleMenuItem(c, item, it)
			item.Children(func() {
				menuItemContent(c, it, false)
			})
			if item.Clicked() && !it.Disabled {
				if it.Checked != nil {
					*it.Checked = !*it.Checked
				}
				if it.OnSelect != nil {
					it.OnSelect()
				}
			}
		}
	}
}

func styleMenuItem(c *Context, item ui.Element, it MenuItem) {
	t := c.Theme
	fg := t.C.NeutralForeground1
	if it.Disabled {
		fg = t.C.NeutralForegroundDisabled
	}
	item.Height(32).Padding(0, 8).Gap(8).Radius(t.R.Medium).TextColor(fg)
	if it.Disabled {
		item.Disabled(true)
	}
	if item.Highlighted() && !it.Disabled {
		item.Background(t.C.NeutralBackground3)
	}
}

func menuItemContent(c *Context, it MenuItem, submenu bool) {
	t := c.Theme
	fg := t.C.NeutralForeground1
	if it.Disabled {
		fg = t.C.NeutralForegroundDisabled
	}
	switch {
	case it.Checked != nil && *it.Checked:
		ui.Icon(c.Context, Checkmark).FontSize(16).TextColor(fg)
	case it.Checked != nil:
		// Keep the label in line with the items that show a mark.
		ui.Box(c.Context).Width(16).Height(16)
	case it.Icon != nil:
		ui.Icon(c.Context, it.Icon).FontSize(16).TextColor(fg)
	}
	styledText(c, t.T.Body1, it.Label, fg).SingleLine()
	if it.Shortcut != "" || submenu {
		ui.Box(c.Context).Grow(1)
	}
	if it.Shortcut != "" {
		shortcut := t.C.NeutralForeground3
		if it.Disabled {
			shortcut = t.C.NeutralForegroundDisabled
		}
		styledText(c, t.T.Caption1, it.Shortcut, shortcut).SingleLine()
	}
	if submenu {
		ui.Icon(c.Context, ChevronRight).FontSize(14).TextColor(fg)
	}
}

// TeachingBubble shows a Fluent teaching callout over anchor while *open
// is true, with a title, a body, a primary "Got it" button and a close
// button, both of which set *open to false. It returns the panel, or the
// zero element while closed.
func TeachingBubble(c *Context, anchor ui.Element, open *bool, title, body string) ui.Element {
	return teachingBubble(c, anchor, open, title, body)
}

func teachingBubble(c *Context, anchor ui.Element, open *bool, title, body string) ui.Element {
	t := c.Theme
	panel := ui.PopoverBase(c.Context, anchor, open, func(panel ui.Element) {
		panel.Width(320).Padding(16).Gap(12).Margin(8, 0, 0, 0).
			Radius(t.R.Large).Background(t.C.NeutralBackground1)
		t.Shadow(panel, 28)
		panel.Children(func() {
			ui.Column(c.Context).Gap(4).Children(func() {
				styledText(c, t.T.Subtitle2, title, t.C.NeutralForeground1)
				styledText(c, t.T.Body1, body, t.C.NeutralForeground2)
			})
			ui.Row(c.Context).Gap(8).Children(func() {
				if Button(c, "Got it", ButtonProps{Appearance: AppearancePrimary}).Clicked() {
					*open = false
				}
				if IconButton(c, Dismiss, "Close", ButtonProps{Appearance: AppearanceSubtle}).Clicked() {
					*open = false
				}
			})
		})
	})
	return panel
}

// Coachmark shows a pulsing beacon over anchor, and the teaching bubble
// open at the beacon while *open is true. It returns the beacon.
func Coachmark(c *Context, anchor ui.Element, open *bool, title, body string) ui.Element {
	t := c.Theme
	var beacon ui.Element
	ui.Overlay(c.Context, func() {
		beacon = ui.Box(c.Context).Width(20).Height(20).Radius(t.R.Circular).
			AlignItems(ui.Center).Justify(ui.Center).
			Background(t.C.BrandBackground2).PassThrough()
		beacon.AttachTo(anchor, ui.AnchorCenter, ui.AnchorCenter)
		phase := beacon.Loop("fui.coachmark", 1600*time.Millisecond, ui.Bounce(ui.EaseInOut))
		beacon.Opacity(0.35 + 0.65*phase)
		beacon.Children(func() {
			ui.Box(c.Context).Width(12).Height(12).Radius(t.R.Circular).
				Background(t.C.BrandBackground)
		})
	})
	teachingBubble(c, beacon, open, title, body)
	return beacon
}

// styledText writes s in one step of the ramp, in color.
func styledText(c *Context, style TextStyle, s string, color ui.Color) ui.Element {
	return style.Apply(ui.Text(c.Context, s)).TextColor(color)
}
