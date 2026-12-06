package main

import (
	"fui"

	"github.com/egoist/mygo/ui"
)

// settings shows the app's own settings, as the original gallery has a
// settings page.
func (a *App) settings(c *fui.Context) {
	t := c.Theme
	col := ui.Column(c.Context).FillWidth().Padding(28, 32).Gap(16)
	col.Children(func() {
		fui.Title2(c, "Settings")
		fui.Body1(c, "This gallery follows the window's theme. Use the theme button in the title bar to switch between Fluent light and dark.").
			TextColor(t.C.NeutralForeground2)
		fui.Fieldset(c, "About", func() {
			fui.Body1(c, "The navigation, groups and page names follow the WinUI 3 Gallery catalog: 127 pages in 19 groups. Every page shows whether this Go port supports it.").
				TextColor(t.C.NeutralForeground2)
		}, fui.FieldsetProps{})
		fui.Link(c, "Microsoft WinUI 3 Gallery", "https://github.com/microsoft/WinUI-Gallery", fui.LinkProps{External: true})
	})
}
