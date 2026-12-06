package main

import (
	"fmt"

	"fui"

	"github.com/egoist/mygo/ui"
)

// overview shows what the port covers: the page count, how each page maps
// onto this library, and the groups the original gallery uses.
func (a *App) overview(c *fui.Context) {
	t := c.Theme
	counts := map[Status]int{}
	for _, p := range pages {
		counts[demoFor(p.ID).Status]++
	}
	groups := map[string]int{}
	var order []string
	for _, p := range pages {
		if groups[p.Group] == 0 {
			order = append(order, p.Group)
		}
		groups[p.Group]++
	}

	col := ui.Column(c.Context).FillWidth().Padding(28, 32).Gap(16)
	col.Children(func() {
		fui.Title2(c, "WinUI 3 Gallery in Go")
		fui.Body1(c, "A Go port of Microsoft's WinUI 3 Gallery, built on the Fluent UI library in this repository. The navigation, groups and page names follow the original. Each page shows its status here and a working demo where the port has the control.").
			TextColor(t.C.NeutralForeground2)

		ui.Row(c.Context).Gap(12).Children(func() {
			for _, card := range []struct {
				value string
				label string
			}{
				{fmt.Sprint(len(pages)), "pages"},
				{fmt.Sprint(counts[Supported]), "supported"},
				{fmt.Sprint(counts[Equivalent]), "equivalent"},
				{fmt.Sprint(counts[Guidance]), "guidance"},
				{fmt.Sprint(counts[Unavailable]), "not available"},
			} {
				fui.Card(c, func() {
					ui.Column(c.Context).Gap(2).Children(func() {
						fui.Title2(c, card.value)
						fui.Caption1(c, card.label).TextColor(t.C.NeutralForeground3)
					})
				}, fui.CardProps{NoShadow: true})
			}
		})

		fui.MessageBar(c, fui.MessageInfo, "Supported means the same control exists here. Equivalent means another control does the job. Guidance pages teach a practice, and the rest have no counterpart in this port.", fui.MessageBarProps{})
		fui.Link(c, "Microsoft WinUI 3 Gallery", "https://github.com/microsoft/WinUI-Gallery", fui.LinkProps{External: true})

		fui.Subtitle1(c, "Groups")
		for _, group := range order {
			ui.Row(c.Context).Gap(8).Children(func() {
				fui.Body1(c, group).Width(200)
				fui.Caption1(c, fmt.Sprintf("%d pages", groups[group])).TextColor(t.C.NeutralForeground3)
			})
		}
	})
}
