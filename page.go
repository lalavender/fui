package fui

import "github.com/egoist/mygo/ui"

// Page creates a Fluent page: a heading with a title, a subtitle and the
// actions on the right, and the content body builds 16 DIPs below it, with
// 24 DIPs above and below and 32 at the sides.
func Page(c *Context, body func(), p ...PageProps) ui.Element {
	props := PageProps{}
	if len(p) > 0 {
		props = p[0]
	}
	t := c.Theme
	page := ui.Column(c.Context).FillWidth().Padding(24, 32).Gap(16).
		AlignItems(ui.Stretch)
	page.Children(func() {
		if props.Title != "" || props.Subtitle != "" || props.Actions != nil {
			heading := ui.Row(c.Context).FillWidth().Gap(12).AlignItems(ui.Center)
			heading.Children(func() {
				titles := ui.Column(c.Context).Gap(2).Grow(1).Shrink(1)
				titles.Children(func() {
					if props.Title != "" {
						t.T.Title2.Apply(ui.Text(c.Context, props.Title)).SingleLine().
							TextColor(t.C.NeutralForeground1)
					}
					if props.Subtitle != "" {
						t.T.Body1.Apply(ui.Text(c.Context, props.Subtitle)).SingleLine().
							TextColor(t.C.NeutralForeground3)
					}
				})
				if props.Actions != nil {
					actions := ui.Row(c.Context).Gap(8).Shrink(0).
						AlignItems(ui.Center)
					actions.Children(props.Actions)
				}
			})
		}
		if body == nil {
			return
		}
		content := ui.Column(c.Context).FillWidth().Gap(12).AlignItems(ui.Stretch)
		content.Children(body)
	})
	return page
}

// ContentPage creates a page in a scroll container filling the window, the
// way an app shows its main pages.
func ContentPage(c *Context, body func(), p ...PageProps) ui.Element {
	scroll := ui.Scroll(c.Context).Fill().Scrollbars(true)
	scroll.Children(func() {
		Page(c, body, p...)
	})
	return scroll
}

// ScrollablePage creates a page in a vertical scroll that takes the room
// its parent gives it, with the scroll bar showing while the pointer is
// over it. Use it for a page beside a navigation pane, or inside a part of
// a window rather than over the whole of it.
func ScrollablePage(c *Context, body func(), p ...PageProps) ui.Element {
	scroll := ui.Scroll(c.Context).FillWidth().Grow(1).Shrink(1).
		Scrollbars(true)
	scroll.Children(func() {
		Page(c, body, p...)
	})
	return scroll
}
