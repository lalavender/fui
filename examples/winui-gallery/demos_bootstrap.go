package main

import (
	"fui"

	"github.com/egoist/mygo/ui"
)

func init() {
	registerDemo("button", Demo{
		Status: Supported,
		Build: func(c *fui.Context, a *App) ui.Element {
			col := ui.Column(c.Context).Gap(8)
			col.Children(func() {
				ui.Row(c.Context).Gap(8).Children(func() {
					fui.Button(c, "Standard")
					fui.Button(c, "Accent", fui.ButtonProps{Appearance: fui.AppearancePrimary})
					fui.Button(c, "Disabled", fui.ButtonProps{Disabled: true})
					fui.Button(c, "With icon", fui.ButtonProps{Icon: fui.Add})
				})
			})
			return col
		},
	})
	registerDemo("checkbox", Demo{
		Status: Supported,
		Build: func(c *fui.Context, a *App) ui.Element {
			col := ui.Column(c.Context).Gap(8)
			checked := ui.Local(col, "checked", func() bool { return true })
			col.Children(func() {
				fui.Checkbox(c, checked, "Checked by default")
				fui.Checkbox(c, new(bool), "Unchecked")
				fui.Checkbox(c, new(bool), "Disabled", fui.CheckboxProps{Disabled: true})
			})
			return col
		},
	})
	registerDemo("slider", Demo{
		Status: Supported,
		Build: func(c *fui.Context, a *App) ui.Element {
			col := ui.Column(c.Context).Gap(10)
			value := ui.Local(col, "value", func() float64 { return 40 })
			col.Children(func() {
				fui.Slider(c, value, 0, 100, fui.SliderProps{ShowValue: true})
				fui.Slider(c, value, 0, 100, fui.SliderProps{Step: 10})
			})
			return col
		},
	})
	registerDemo("textbox", Demo{
		Status: Supported,
		Build: func(c *fui.Context, a *App) ui.Element {
			col := ui.Column(c.Context).Gap(10)
			text := ui.Local(col, "text", func() string { return "Hello" })
			col.Children(func() {
				fui.Field(c, "Name", func() ui.Element {
					return fui.Input(c, text, fui.InputProps{Placeholder: "Type here"})
				}, fui.FieldProps{Hint: "A single-line text box."})
			})
			return col
		},
	})
	registerDemo("infobar", Demo{
		Status: Supported,
		Build: func(c *fui.Context, a *App) ui.Element {
			col := ui.Column(c.Context).Gap(8)
			col.Children(func() {
				fui.InfoBar(c, fui.MessageInfo, "Informational", fui.InfoBarProps{Body: "Something happened."})
				fui.InfoBar(c, fui.MessageSuccess, "Success", fui.InfoBarProps{Body: "The change was saved."})
				fui.InfoBar(c, fui.MessageWarning, "Warning", fui.InfoBarProps{Body: "Storage is low."})
				fui.InfoBar(c, fui.MessageError, "Error", fui.InfoBarProps{Body: "The upload failed."})
			})
			return col
		},
	})
	registerDemo("colorpicker", Demo{
		Status: Supported,
		Build: func(c *fui.Context, a *App) ui.Element {
			col := ui.Column(c.Context).Gap(10)
			color := ui.Local(col, "color", func() ui.Color { return ui.Hex("#0f6cbd") })
			col.Children(func() {
				fui.ColorPicker(c, color, fui.ColorPickerProps{Label: "Color", Hue: true})
			})
			return col
		},
	})
	registerDemo("contentdialog", Demo{
		Status: Supported,
		Build: func(c *fui.Context, a *App) ui.Element {
			col := ui.Column(c.Context).Gap(10)
			open := ui.Local(col, "open", func() bool { return false })
			col.Children(func() {
				fui.Button(c, "Show dialog", fui.ButtonProps{OnClick: func() { *open = true }})
				fui.ContentDialog(c, open, fui.ContentDialogProps{
					Title:        "Delete this file?",
					Message:      "The file moves to the trash.",
					NeutralText:  "Cancel",
					PositiveText: "Delete",
					OnPositive:   func() { *open = false },
				})
			})
			return col
		},
	})
}
