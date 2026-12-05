package fui

import "github.com/egoist/mygo/ui"

// Context is the toolkit's context with the Fluent theme the components
// draw with.
type Context struct {
	*ui.Context
	Theme *Theme
}

// New wraps a toolkit context in the theme, which it also sets on the
// toolkit so that its own widgets match.
func New(c *ui.Context, t *Theme) *Context {
	if t == nil {
		t = Light()
	}
	c.SetTheme(&t.UI)
	return &Context{Context: c, Theme: t}
}

// Auto wraps the context in the light or the dark theme, as the desktop's
// appearance is.
func Auto(c *ui.Context) *Context {
	if c.Theme().Dark {
		return New(c, Dark())
	}
	return New(c, Light())
}

// View adapts a Fluent view to the toolkit's content, reading the theme
// on every frame.
func View(t *Theme, view func(c *Context)) func(*ui.Context) {
	return func(c *ui.Context) {
		view(New(c, t))
	}
}
