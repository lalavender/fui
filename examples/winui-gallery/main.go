// WinUI 3 Gallery in Go mirrors the Microsoft WinUI 3 Gallery: the same
// navigation groups, the same sample pages, and a demo for each control
// that this Fluent UI port implements.
//
//	go run ./examples/winui-gallery
package main

import (
	"log"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"fui"
)

// App is the gallery's state: the page shown, the search text, and the
// navigation view's own state.
type App struct {
	page  string
	query string
	nav   fui.NavigationState
}

var pageByID = func() map[string]Page {
	m := make(map[string]Page, len(pages))
	for _, p := range pages {
		m[p.ID] = p
	}
	return m
}()

func (a *App) view(c *fui.Context) {
	if a.page == "" {
		a.page = "overview"
	}
	a.nav.Current = a.page
	a.buildNav()
	fui.NavigationView(c, &a.nav, fui.NavigationViewProps{
		Title: "WinUI 3 Gallery",
		Logo:  fui.Grid,
		Header: func(c *fui.Context) {
			a.search(c)
		},
		Content: func(c *fui.Context) {
			a.content(c)
		},
		OnSelect: func(key, url string) {
			a.page = key
		},
	})
}

func (a *App) buildNav() {
	items := []fui.PaneNode{fui.PaneItem{Key: "overview", Title: "Overview", Icon: fui.Home}}
	if q := strings.ToLower(strings.TrimSpace(a.query)); q != "" {
		for _, p := range pages {
			if strings.Contains(strings.ToLower(p.Name), q) ||
				strings.Contains(strings.ToLower(p.Group), q) ||
				strings.Contains(strings.ToLower(p.Description), q) {
				items = append(items, fui.PaneItem{Key: p.ID, Title: p.Name, Icon: groupIcon(p.Group)})
			}
		}
		a.nav.Items = items
		return
	}
	last := ""
	for _, p := range pages {
		if p.Group != last {
			items = append(items, fui.PaneItemHeader{Key: "group-" + p.Group, Title: p.Group})
			last = p.Group
		}
		items = append(items, fui.PaneItem{Key: p.ID, Title: p.Name, Icon: groupIcon(p.Group)})
	}
	a.nav.Items = items
	a.nav.Footer = []fui.PaneNode{fui.PaneItem{Key: "settings", Title: "Settings", Icon: fui.Settings}}
}

func groupIcon(group string) *ui.SVG {
	switch group {
	case "Accessibility":
		return fui.Eye
	case "Basic input":
		return fui.Edit
	case "Collections":
		return fui.ListIcon
	case "Date & time":
		return fui.Calendar
	case "Design":
		return fui.Grid
	case "Dialogs & flyouts":
		return fui.Info
	case "Fundamentals":
		return fui.Document
	case "Layout":
		return fui.Grid
	case "Media":
		return fui.Play
	case "Menus & toolbars":
		return fui.More
	case "Motion":
		return fui.Refresh
	case "Navigation":
		return fui.MenuIcon
	case "Scrolling":
		return fui.ArrowDown
	case "Shell":
		return fui.Home
	case "Status & info":
		return fui.Info
	case "Styles":
		return fui.Edit
	case "System":
		return fui.Settings
	case "Text":
		return fui.Document
	case "Windowing":
		return fui.Maximize
	}
	return fui.Document
}

func (a *App) search(c *fui.Context) {
	col := ui.Column(c.Context).Padding(4, 8, 8).Gap(6)
	col.Children(func() {
		fui.Input(c, &a.query, fui.InputProps{Placeholder: "Search controls", Before: fui.Search})
		if strings.TrimSpace(a.query) != "" {
			fui.Caption1(c, "Filtered by search").TextColor(c.Theme.C.NeutralForeground3)
		}
	})
}

func (a *App) content(c *fui.Context) {
	switch a.page {
	case "overview":
		a.overview(c)
	case "settings":
		a.settings(c)
	default:
		if p, ok := pageByID[a.page]; ok {
			a.pageView(c, p)
		} else {
			a.overview(c)
		}
	}
}

func main() {
	app := &App{}
	mygo.App.WhenReady(func() {
		fui.NewWindow(fui.WindowProps{
			Title:      "WinUI 3 Gallery in Go",
			Width:      1240,
			Height:     840,
			MinWidth:   980,
			MinHeight:  640,
			AutoCenter: true,
		}, app.view)
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
