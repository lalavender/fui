// Window shows the Fluent shell a real app starts from: a frameless
// window with the Fluent app bar, a navigation view and pages.
//
//	go run ./examples/window
package main

import (
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"fui"
)

var nav = fui.NavigationState{
	Current: "overview",
	Items: []fui.PaneNode{
		fui.PaneItem{Key: "overview", Title: "Overview", Icon: fui.Home},
		fui.PaneItem{Key: "activity", Title: "Activity", Icon: fui.Clock, Badge: 2},
		fui.PaneItemExpander{Key: "library", Title: "Library", Icon: fui.Folder,
			Expanded: new(bool),
			Children: []fui.PaneNode{
				fui.PaneItem{Key: "documents", Title: "Documents", Icon: fui.Document},
				fui.PaneItem{Key: "images", Title: "Images", Icon: fui.Grid},
			}},
		fui.PaneItemSeparator{},
		fui.PaneItem{Key: "settings", Title: "Settings", Icon: fui.Settings},
	},
}

func view(c *fui.Context) {
	t := c.Theme
	fui.NavigationView(c, &nav, fui.NavigationViewProps{
		Title: "Fluent",
		Logo:  fui.Folder,
		Content: func(*fui.Context) {
			body := ui.Column(c.Context).FillWidth().Padding(24, 32).Gap(16)
			body.Children(func() {
				switch nav.Current {
				case "activity":
					fui.Title2(c, "Activity")
					fui.Timeline(c, []fui.TimelineItem{
						{Title: "Document shared", Time: "09:12", Body: "Ada shared the design review."},
						{Title: "Comment added", Time: "10:04", Body: "Grace left a note on page two."},
					}, fui.TimelineProps{})
				case "settings":
					fui.Title2(c, "Settings")
					fui.Fieldset(c, "Appearance", func() {
						fui.Switch(c, new(bool), "Use the dark theme")
						fui.Checkbox(c, new(bool), "Reduce motion")
					}, fui.FieldsetProps{Hint: "The window follows these preferences."})
				default:
					fui.Title2(c, "Overview")
					fui.Body1(c, "A Fluent window with an app bar, a navigation view and pages.").TextColor(t.C.NeutralForeground2)
					ui.Row(c.Context).Gap(12).Children(func() {
						fui.Card(c, func() { fui.Title2(c, "24"); fui.Caption1(c, "Open tasks") }, fui.CardProps{})
						fui.Card(c, func() { fui.Title2(c, "3"); fui.Caption1(c, "Reviews due") }, fui.CardProps{})
					})
					fui.MessageBar(c, fui.MessageInfo, "The window is drawn by MyGo on the GPU, with no webview.", fui.MessageBarProps{})
				}
			})
		},
	})
}

func main() {
	mygo.App.WhenReady(func() {
		fui.NewWindow(fui.WindowProps{
			Title:      "Fluent window",
			Width:      1040,
			Height:     720,
			MinWidth:   720,
			MinHeight:  480,
			AutoCenter: true,
		}, view)
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
