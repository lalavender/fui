package fui

import "github.com/egoist/mygo/ui"

// AppBarProps change what the app bar shows. The zero value is a bare
// title bar: a title, no icon, and none of the window buttons.
type AppBarProps struct {
	Title string
	Icon  *ui.SVG
	// ShowDark shows the light and dark toggle, which runs OnDark, or
	// switches the window's theme when OnDark is nil.
	ShowDark      bool
	ShowMinimize  bool
	ShowMaximize  bool
	ShowClose     bool
	ShowStayOnTop bool
	// OnDark runs when the theme toggle is pressed.
	OnDark func()
}

// AppBar creates the Fluent title bar of w: a 48 DIP drag handle with the
// icon and the title at its left, and the window buttons at its right,
// each 32 by 32 with a tooltip and a name for assistive technology.
//
// The bar keeps clear of the room the system's own window controls take,
// which Context.TitleBar reports: on macOS the traffic lights pad its left
// side, and the minimize and maximize buttons it would duplicate are left
// out. With w nil the bar shows no window buttons, as a bar of a page
// with the system's title bar does.
func AppBar(c *Context, w *Window, p ...AppBarProps) ui.Element {
	props := AppBarProps{}
	if len(p) > 0 {
		props = p[0]
	}
	t := c.Theme
	bar := c.TitleBar()
	padLeft := float32(12)
	if bar.Left > 0 {
		padLeft += bar.Left
	}
	row := ui.Row(c.Context).Height(48).FillWidth().Shrink(0).Gap(8).
		Padding(0, bar.Right, 0, padLeft).AlignItems(ui.Center).
		Background(t.C.NeutralBackground1).DragWindow()
	row.Children(func() {
		if props.Icon != nil {
			ui.Icon(c.Context, props.Icon).FontSize(16).
				TextColor(t.C.NeutralForeground1)
		}
		if props.Title != "" {
			t.T.Body1Strong.Apply(ui.Text(c.Context, props.Title)).SingleLine().
				TextColor(t.C.NeutralForeground1).Grow(1)
		} else {
			ui.Spacer(c.Context)
		}
		if w == nil {
			return
		}
		if props.ShowDark {
			icon, name := Moon, "Dark mode"
			if t.Dark {
				icon, name = Sun, "Light mode"
			}
			appBarButton(c, icon, name, false, false, func() {
				if props.OnDark != nil {
					props.OnDark()
					return
				}
				w.SetDark(!w.dark)
			})
		}
		if props.ShowStayOnTop {
			name := "Stay on top"
			if w.stayTop {
				name = "Stop staying on top"
			}
			appBarButton(c, Pin, name, w.stayTop, false, func() {
				w.SetStayOnTop(!w.stayTop)
			})
		}
		// The controls of the system take the room at the left and do the
		// work of these two: drawing them too would double them.
		systemControls := bar.Left > 0
		if props.ShowMinimize && !systemControls {
			appBarButton(c, Subtract, "Minimize", false, false, w.Minimize)
		}
		if props.ShowMaximize && !systemControls {
			icon, name := Maximize, "Maximize"
			if w.win != nil && w.win.IsMaximized() {
				icon, name = Restore, "Restore"
			}
			// The toolkit shows Windows' snap layouts over this button and
			// maximizes the window when it is pressed. It goes on the button
			// alone: marking the whole bar would maximize on a click of the
			// empty drag area.
			appBarButton(c, icon, name, false, false, w.ToggleMaximize).
				MaximizeButton()
		}
		if props.ShowClose {
			appBarButton(c, Dismiss, "Close", false, true, w.Close)
		}
	})
	return row
}

// appBarButton builds one 32 by 32 window button of the app bar. active
// draws it as a toggle that is on, and danger gives it the close button's
// red face while the pointer is over it.
func appBarButton(c *Context, s *ui.SVG, name string, active, danger bool, onClick func()) ui.Element {
	t := c.Theme
	e := ui.ButtonBase(c.Context).Size(32, 32).Padding(0).Gap(0).
		Radius(t.R.Medium).Label(name).Tooltip(name)
	if onClick != nil {
		e.OnClick(onClick)
	}
	fg := t.C.NeutralForeground1
	switch {
	case danger && (e.Pressed() || e.Hovered()):
		e.Background(t.C.DangerSolid)
		fg = t.C.BrandText
	case e.Pressed():
		e.Background(t.C.NeutralBackground5)
	case e.Hovered():
		e.Background(t.C.NeutralBackground3)
	}
	if active {
		e.Checked(true)
		fg = t.C.BrandForeground1
	}
	e.Children(func() {
		ui.Icon(c.Context, s).FontSize(16).TextColor(fg)
	})
	return e
}
