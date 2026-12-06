package main

import (
	"strings"

	"fui"

	"github.com/egoist/mygo/ui"
)

// pageView draws one WinUI 3 Gallery page: its name, description, status
// in this port, the sample headings the original gallery lists, and the
// demo when there is one.
func (a *App) pageView(c *fui.Context, p Page) {
	t := c.Theme
	demo := demoFor(p.ID)
	col := ui.Column(c.Context).FillWidth().Padding(28, 32).Gap(16)
	col.Children(func() {
		ui.Row(c.Context).Gap(10).AlignItems(ui.Center).Children(func() {
			fui.Title2(c, p.Name)
			fui.Badge(c, demo.Status.String(), fui.BadgeProps{Color: demo.Status.Color(), Appearance: fui.BadgeTint})
		})
		fui.Body1(c, p.Description).TextColor(t.C.NeutralForeground2)
		ui.Row(c.Context).Gap(14).AlignItems(ui.Center).Children(func() {
			fui.Caption1(c, p.Group).TextColor(t.C.NeutralForeground3)
			if p.Docs != "" {
				fui.Link(c, "Docs", p.Docs, fui.LinkProps{External: true})
			}
		})
		if len(p.Samples) > 0 {
			fui.Caption1(c, "WinUI Gallery samples: "+strings.Join(p.Samples, " · ")).
				TextColor(t.C.NeutralForeground3)
		}
		if demo.Build != nil {
			fui.Card(c, func() {
				ui.Column(c.Context).Gap(12).Children(func() {
					fui.Body1Strong(c, "Example")
					demo.Build(c, a)
				})
			}, fui.CardProps{})
		} else {
			fui.MessageBar(c, demo.Status.Level(), statusTitle(demo.Status, p.Name),
				fui.MessageBarProps{})
			if demo.Note != "" {
				fui.Body1(c, demo.Note).TextColor(t.C.NeutralForeground2)
			}
		}
	})
}

func statusTitle(s Status, name string) string {
	switch s {
	case Supported:
		return name + " is supported here, but this page has no demo."
	case Equivalent:
		return name + " maps to another control here."
	case Guidance:
		return name + " is a guidance page."
	}
	return name + " is not implemented in this port."
}
