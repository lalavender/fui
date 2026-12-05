package fui

import "github.com/egoist/mygo/ui"

// PopupProps change how a popup looks or acts. The zero value is a
// non-modal panel as wide as its content.
type PopupProps struct {
	// Width is the panel's width, as wide as its content when zero.
	Width float32
	// Modal dims the window behind the popup, and a press outside the panel
	// closes it.
	Modal bool
}

// Popup creates the reference's Popup: a Fluent panel beside anchor while
// *open is true, with 16 DIPs of padding, the theme's surface and shadow 16.
// A press outside it, Escape, and the backdrop Modal adds through
// ui.Overlay set *open to false. It returns the panel, or the zero element
// while closed. A dialog over the whole window is Dialog.
func Popup(c *Context, open *bool, anchor ui.Element, body func(), p ...PopupProps) ui.Element {
	t := c.Theme
	props := PopupProps{}
	if len(p) > 0 {
		props = p[0]
	}
	if *open && props.Modal {
		ui.Overlay(c.Context, func() {
			backdrop := ui.Box(c.Context).Absolute().
				Left(0).Top(0).Right(0).Bottom(0).Background(t.C.Backdrop)
			backdrop.OnClick(func() { *open = false })
		})
	}
	panel := ui.PopoverBase(c.Context, anchor, open, func(panel ui.Element) {
		panel.Padding(16).Margin(4, 0, 0, 0).Radius(t.R.Large).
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
