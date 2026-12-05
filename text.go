package fui

import "github.com/egoist/mygo/ui"

// Text shows a run of text in the body1 step of the ramp.
func Text(c *Context, s string) ui.Element { return Body1(c, s) }

// Body1 shows body text, the ramp's default step.
func Body1(c *Context, s string) ui.Element { return step(c, c.Theme.T.Body1, s) }

// Caption2 shows the smallest text of the ramp, as metadata that hugs a
// control.
func Caption2(c *Context, s string) ui.Element { return step(c, c.Theme.T.Caption2, s) }

// Caption1 shows small text, as a hint or a timestamp.
func Caption1(c *Context, s string) ui.Element { return step(c, c.Theme.T.Caption1, s) }

// Body1Strong shows body text in semibold, as the label of a control.
func Body1Strong(c *Context, s string) ui.Element { return step(c, c.Theme.T.Body1Strong, s) }

// Body2 shows the larger body text.
func Body2(c *Context, s string) ui.Element { return step(c, c.Theme.T.Body2, s) }

// Subtitle1 shows a small section title.
func Subtitle1(c *Context, s string) ui.Element { return step(c, c.Theme.T.Subtitle1, s) }

// Subtitle2 shows a section title.
func Subtitle2(c *Context, s string) ui.Element { return step(c, c.Theme.T.Subtitle2, s) }

// Title1 shows a page title.
func Title1(c *Context, s string) ui.Element { return step(c, c.Theme.T.Title1, s) }

// Title2 shows a large page title.
func Title2(c *Context, s string) ui.Element { return step(c, c.Theme.T.Title2, s) }

// Title3 shows the largest title of a page.
func Title3(c *Context, s string) ui.Element { return step(c, c.Theme.T.Title3, s) }

// LargeTitle shows a hero heading.
func LargeTitle(c *Context, s string) ui.Element { return step(c, c.Theme.T.LargeTitle, s) }

// Display shows the largest heading of the ramp.
func Display(c *Context, s string) ui.Element { return step(c, c.Theme.T.Display, s) }

// Icon draws s in the color of the text around it, 16 DIPs big unless
// sized with FontSize or Size.
func Icon(c *Context, s *ui.SVG) ui.Element {
	return ui.Icon(c.Context, s).FontSize(16)
}

// Label names a control, as the caption above a field.
func Label(c *Context, s string) ui.Element {
	e := step(c, c.Theme.T.Body1Strong, s)
	return e.TextColor(c.Theme.C.NeutralForeground1)
}

func step(c *Context, s TextStyle, v string) ui.Element {
	e := ui.Text(c.Context, v)
	e = s.Apply(e)
	return e.TextColor(c.Theme.C.NeutralForeground1)
}
