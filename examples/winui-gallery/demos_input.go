package main

import (
	"fmt"
	"time"

	"fui"

	"github.com/egoist/mygo/ui"
)

// inputColumn starts the column a demo on these pages is built in: a narrow
// stack of examples, under the page's card.
func inputColumn(c *fui.Context) ui.Element {
	return ui.Column(c.Context).Gap(10).MaxWidth(680)
}

// inputCaption labels one example of a demo, in the gallery's caption step.
func inputCaption(c *fui.Context, s string) {
	fui.Caption1(c, s).TextColor(c.Theme.C.NeutralForeground3)
}

// inputItems is the menu the button demos open.
func inputItems() []fui.MenuItem {
	return []fui.MenuItem{
		{Label: "Copy", Icon: fui.Copy, Shortcut: "⌘C"},
		{Label: "Share", Icon: fui.Share},
		{Divider: true},
		{Label: "Delete", Icon: fui.Delete, Disabled: true},
	}
}

func init() {
	registerDemo("button", Demo{
		Status: Supported,
		Build: func(c *fui.Context, a *App) ui.Element {
			col := inputColumn(c)
			col.Children(func() {
				inputCaption(c, "Built-in appearances")
				ui.Row(c.Context).Gap(8).Wrap().Children(func() {
					fui.Button(c, "Standard")
					fui.Button(c, "Accent", fui.ButtonProps{Appearance: fui.AppearancePrimary})
					fui.Button(c, "Outline", fui.ButtonProps{Appearance: fui.AppearanceOutline})
					fui.Button(c, "Disabled", fui.ButtonProps{Disabled: true})
				})
				inputCaption(c, "Graphical content")
				ui.Row(c.Context).Gap(8).Wrap().Children(func() {
					fui.Button(c, "Add item", fui.ButtonProps{Icon: fui.Add})
					fui.Button(c, "Settings", fui.ButtonProps{Icon: fui.Settings, Appearance: fui.AppearanceSubtle})
					fui.Button(c, "Remove", fui.ButtonProps{Icon: fui.Delete, Danger: true})
				})
				inputCaption(c, "Wrapping buttons with large content")
				ui.Row(c.Context).Gap(8).Wrap().Children(func() {
					fui.Button(c, "Update the security settings now", fui.ButtonProps{Appearance: fui.AppearancePrimary})
					fui.Button(c, "Review the changes before saving")
				})
			})
			return col
		},
	})
	registerDemo("checkbox", Demo{
		Status: Supported,
		Build: func(c *fui.Context, a *App) ui.Element {
			col := inputColumn(c)
			sync := ui.Local(col, "sync", func() bool { return true })
			notify := ui.Local(col, "notify", func() bool { return false })
			col.Children(func() {
				inputCaption(c, "A two-state check box, selected or cleared")
				fui.Checkbox(c, sync, "Sync across devices")
				fui.Checkbox(c, notify, "Show notifications")
				inputCaption(c, "Unavailable")
				fui.Checkbox(c, new(bool), "Enable telemetry", fui.CheckboxProps{Disabled: true})
			})
			return col
		},
	})
	registerDemo("colorpicker", Demo{
		Status: Supported,
		Build: func(c *fui.Context, a *App) ui.Element {
			col := inputColumn(c)
			color := ui.Local(col, "color", func() ui.Color { return ui.Hex("#0f6cbd") })
			col.Children(func() {
				inputCaption(c, "A color picker with the hue square and strip")
				ui.Row(c.Context).Gap(12).AlignItems(ui.Center).Children(func() {
					fui.ColorPicker(c, color, fui.ColorPickerProps{Label: "Brand color", Hue: true})
					fui.Body1(c, "The swatch opens the spectrum. Clear makes the color transparent.").
						TextColor(c.Theme.C.NeutralForeground2)
				})
				inputCaption(c, "Swatches only")
				fui.ColorPicker(c, color, fui.ColorPickerProps{Label: "Theme color", Colors: []ui.Color{
					ui.Hex("#0f6cbd"), ui.Hex("#107c10"), ui.Hex("#bc4b09"), ui.Hex("#b10e1c"), ui.Hex("#616161"),
				}})
			})
			return col
		},
	})
	registerDemo("combobox", Demo{
		Status: Supported,
		Build: func(c *fui.Context, a *App) ui.Element {
			col := inputColumn(c)
			size := ui.Local(col, "size", func() string { return "Medium" })
			typed := ui.Local(col, "typed", func() string { return "" })
			col.Children(func() {
				inputCaption(c, "A drop-down list to choose one item from")
				fui.Field(c, "Size", func() ui.Element {
					return fui.ComboBox(c, size, []string{"Small", "Medium", "Large"}, fui.SelectProps{Placeholder: "Pick a size"})
				}, fui.FieldProps{Hint: "A list box, not an editable field."}).Width(300)
				inputCaption(c, "An editable combobox, filtering the list as you type")
				fui.Field(c, "Editable size", func() ui.Element {
					return fui.Combobox(c, typed, []string{"Small", "Medium", "Large"}, fui.ComboboxProps{Placeholder: "Type or pick a size"})
				}, fui.FieldProps{Hint: "Enter or a click chooses the item."}).Width(300)
			})
			return col
		},
	})
	registerDemo("dropdownbutton", Demo{
		Status: Supported,
		Build: func(c *fui.Context, a *App) ui.Element {
			col := inputColumn(c)
			col.Children(func() {
				inputCaption(c, "A button that opens a menu of choices")
				ui.Row(c.Context).Gap(8).Wrap().Children(func() {
					fui.DropDownButton(c, "Options", inputItems())
					fui.DropDownButton(c, "More", inputItems(), fui.MenuButtonProps{Appearance: fui.AppearanceSubtle})
					fui.DropDownButton(c, "Disabled", inputItems(), fui.MenuButtonProps{Disabled: true})
				})
			})
			return col
		},
	})
	registerDemo("hyperlinkbutton", Demo{
		Status: Equivalent,
		Note: "HyperlinkButton splits into two components here: AnchorButton is the button that opens a URL, " +
			"and Link is the inline hyperlink text. Both take LinkProps and open the URL through the context.",
		Build: func(c *fui.Context, a *App) ui.Element {
			col := inputColumn(c)
			col.Children(func() {
				inputCaption(c, "As a button: AnchorButton")
				fui.AnchorButton(c, "Open the Fluent 2 guide", "https://fluent2.microsoft.design/", fui.LinkProps{External: true})
				inputCaption(c, "As text: Link")
				fui.Link(c, "Fluent 2 design tokens", "https://fluent2.microsoft.design/design-tokens", fui.LinkProps{External: true})
				fui.Link(c, "A link within a paragraph", "https://learn.microsoft.com/windows/apps/", fui.LinkProps{Subtle: true})
			})
			return col
		},
	})
	registerDemo("radiobutton", Demo{
		Status: Supported,
		Build: func(c *fui.Context, a *App) ui.Element {
			col := inputColumn(c)
			plan := ui.Local(col, "plan", func() int { return 1 })
			col.Children(func() {
				inputCaption(c, "Radio buttons in a group choose one option")
				fui.RadioGroup(c, plan, []fui.RadioOption[int]{
					{Value: 0, Label: "Free", Hint: "For personal projects"},
					{Value: 1, Label: "Pro", Hint: "For small teams"},
					{Value: 2, Label: "Enterprise", Hint: "For organizations"},
				})
				inputCaption(c, "A single radio button")
				fui.RadioButton(c, plan, 3, "Custom plan")
			})
			return col
		},
	})
	registerDemo("ratingcontrol", Demo{
		Status: Supported,
		Build: func(c *fui.Context, a *App) ui.Element {
			col := inputColumn(c)
			rating := ui.Local(col, "rating", func() int { return 3 })
			col.Children(func() {
				inputCaption(c, "Click a star, or use the arrow keys")
				fui.RatingControl(c, rating, 5, fui.RatingProps{Label: "Rating"})
				inputCaption(c, "Read only, as an average shown beside a product")
				ui.Row(c.Context).Gap(8).AlignItems(ui.Center).Children(func() {
					fui.RatingControl(c, rating, 5, fui.RatingProps{ReadOnly: true, Label: "Average rating"})
					fui.RatingDisplay(c, 4.4, 5, fui.RatingDisplayProps{Count: 128})
				})
			})
			return col
		},
	})
	registerDemo("repeatbutton", Demo{
		Status: Supported,
		Build: func(c *fui.Context, a *App) ui.Element {
			col := inputColumn(c)
			repeats := ui.Local(col, "repeats", func() int { return 0 })
			col.Children(func() {
				inputCaption(c, "Hold the button to repeat: it clicks once at first, then while held")
				ui.Row(c.Context).Gap(12).AlignItems(ui.Center).Children(func() {
					fui.RepeatButton(c, "Repeat", func() { *repeats++ })
					fui.Caption1(c, fmt.Sprintf("Repeat count: %d", *repeats)).
						TextColor(c.Theme.C.NeutralForeground3)
				})
			})
			return col
		},
	})
	registerDemo("slider", Demo{
		Status: Supported,
		Build: func(c *fui.Context, a *App) ui.Element {
			col := inputColumn(c)
			volume := ui.Local(col, "volume", func() float64 { return 40 })
			stepped := ui.Local(col, "stepped", func() float64 { return 2 })
			col.Children(func() {
				inputCaption(c, "A slider showing its value")
				fui.Slider(c, volume, 0, 100, fui.SliderProps{ShowValue: true}).Label("Volume").Width(320)
				inputCaption(c, "With a range and a step of 1")
				fui.Slider(c, stepped, 0, 10, fui.SliderProps{Step: 1, ShowValue: true}).Label("Quality").Width(320)
				inputCaption(c, "Disabled")
				fui.Slider(c, new(float64(60)), 0, 100, fui.SliderProps{ShowValue: true, Disabled: true}).Label("Disabled slider").Width(320)
			})
			return col
		},
	})
	registerDemo("splitbutton", Demo{
		Status: Supported,
		Build: func(c *fui.Context, a *App) ui.Element {
			col := inputColumn(c)
			action := ui.Local(col, "action", func() string { return "Nothing yet" })
			col.Children(func() {
				inputCaption(c, "The leading half runs the action, the chevron opens the menu")
				ui.Row(c.Context).Gap(8).Wrap().Children(func() {
					fui.SplitButton(c, "Save", func() { *action = "Saved" }, inputItems(), fui.MenuButtonProps{Appearance: fui.AppearancePrimary})
					fui.SplitButton(c, "Export", func() { *action = "Exported" }, inputItems())
				})
				fui.Caption1(c, "Last action: "+*action).TextColor(c.Theme.C.NeutralForeground3)
			})
			return col
		},
	})
	registerDemo("togglebutton", Demo{
		Status: Supported,
		Build: func(c *fui.Context, a *App) ui.Element {
			col := inputColumn(c)
			bold := ui.Local(col, "bold", func() bool { return true })
			italic := ui.Local(col, "italic", func() bool { return false })
			toolbar := ui.Local(col, "toolbar", func() bool { return false })
			col.Children(func() {
				inputCaption(c, "A button that stays pressed, as a formatting toggle")
				ui.Row(c.Context).Gap(8).Wrap().Children(func() {
					fui.ToggleButton(c, bold, "Bold")
					fui.ToggleButton(c, italic, "Italic")
					fui.ToggleButton(c, toolbar, "Grid", fui.ButtonProps{Icon: fui.Grid})
					fui.ToggleButton(c, new(bool), "Disabled", fui.ButtonProps{Disabled: true})
				})
			})
			return col
		},
	})
	registerDemo("togglesplitbutton", Demo{
		Status: Supported,
		Build: func(c *fui.Context, a *App) ui.Element {
			col := inputColumn(c)
			pressed := ui.Local(col, "pressed", func() bool { return false })
			col.Children(func() {
				inputCaption(c, "The leading half toggles on and off, the chevron opens the menu")
				ui.Row(c.Context).Gap(8).Wrap().Children(func() {
					fui.ToggleSplitButton(c, pressed, "Bullets", inputItems())
					fui.ToggleSplitButton(c, new(bool), "Numbering", inputItems(), fui.MenuButtonProps{Disabled: true})
				})
			})
			return col
		},
	})
	registerDemo("toggleswitch", Demo{
		Status: Supported,
		Build: func(c *fui.Context, a *App) ui.Element {
			col := inputColumn(c)
			wifi := ui.Local(col, "wifi", func() bool { return true })
			bluetooth := ui.Local(col, "bluetooth", func() bool { return false })
			col.Children(func() {
				inputCaption(c, "A switch between two states")
				fui.ToggleSwitch(c, wifi, "Wi-Fi")
				fui.ToggleSwitch(c, bluetooth, "Bluetooth")
				inputCaption(c, "Unavailable")
				fui.ToggleSwitch(c, new(bool), "Airplane mode", fui.SwitchProps{Disabled: true})
			})
			return col
		},
	})
	registerDemo("autosuggestbox", Demo{
		Status: Supported,
		Build: func(c *fui.Context, a *App) ui.Element {
			col := inputColumn(c)
			query := ui.Local(col, "query", func() string { return "" })
			col.Children(func() {
				inputCaption(c, "Suggestions filter as you type; Enter chooses one")
				fui.Field(c, "Search", func() ui.Element {
					return fui.AutoSuggestBox(c, query, fui.AutoSuggestBoxProps{
						Placeholder: "Type a control name",
						Items:       []string{"AutoSuggestBox", "ComboBox", "NumberBox", "PasswordBox", "TextBox"},
					})
				}, fui.FieldProps{Hint: "A search field with a list of suggestions."}).Width(320)
			})
			return col
		},
	})
	registerDemo("numberbox", Demo{
		Status: Equivalent,
		Note: "NumberBox maps to SpinBox: a numeric field with step buttons, Up and Down stepping, and a suffix. " +
			"It parses a typed number in range but does not evaluate algebraic expressions, so \"= 2 + 3\" has no counterpart.",
		Build: func(c *fui.Context, a *App) ui.Element {
			col := inputColumn(c)
			copies := ui.Local(col, "copies", func() float64 { return 1 })
			price := ui.Local(col, "price", func() float64 { return 3.5 })
			col.Children(func() {
				inputCaption(c, "A number with a spin button")
				fui.Field(c, "Copies", func() ui.Element {
					return fui.SpinBox(c, copies, 1, 99, fui.SpinButtonProps{Step: 1})
				}, fui.FieldProps{Hint: "Steps by 1 from 1 to 99."}).Width(220)
				inputCaption(c, "A formatted number, rounded to the nearest 0.25")
				fui.Field(c, "Price", func() ui.Element {
					return fui.SpinBox(c, price, 0, 10, fui.SpinButtonProps{Step: 0.25, Suffix: "each"})
				}, fui.FieldProps{Hint: "Steps by 0.25."}).Width(220)
			})
			return col
		},
	})
	registerDemo("passwordbox", Demo{
		Status: Supported,
		Build: func(c *fui.Context, a *App) ui.Element {
			col := inputColumn(c)
			password := ui.Local(col, "password", func() string { return "" })
			confirm := ui.Local(col, "confirm", func() string { return "hunter2" })
			col.Children(func() {
				inputCaption(c, "A password field; the eye reveals what was typed")
				fui.Field(c, "Password", func() ui.Element {
					return fui.PasswordBox(c, password, fui.PasswordBoxProps{Label: "Password"})
				}, fui.FieldProps{Hint: "Reveal mode is built in."}).Width(320)
				fui.Field(c, "Confirm password", func() ui.Element {
					return fui.PasswordBox(c, confirm, fui.PasswordBoxProps{Label: "Confirm password"})
				}, fui.FieldProps{Message: "The passwords do not match.", Level: fui.MessageError}).Width(320)
			})
			return col
		},
	})
	registerDemo("richeditbox", Demo{
		Status: Equivalent,
		Note: "RichEditBox maps to the toolkit's richtext package (github.com/egoist/mygo/ui/richtext), " +
			"which this library does not wrap: it edits formatted text but has no Fluent-styled control of its own here.",
	})
	registerDemo("richtextblock", Demo{
		Status: Equivalent,
		Note: "RichTextBlock maps to the toolkit's richtext package (github.com/egoist/mygo/ui/richtext) for " +
			"laying out and displaying formatted text, which this library does not wrap; fui's text components are plain text.",
	})
	registerDemo("textblock", Demo{
		Status: Supported,
		Build: func(c *fui.Context, a *App) ui.Element {
			col := inputColumn(c)
			col.Children(func() {
				inputCaption(c, "Steps of the type ramp")
				fui.Title2(c, "Title 2")
				fui.Subtitle2(c, "Subtitle 2")
				fui.Body1(c, "Body 1 shows the text of a page.")
				fui.Body1Strong(c, "Body 1 strong names a control.")
				fui.Caption1(c, "Caption 1 is metadata.").TextColor(c.Theme.C.NeutralForeground3)
				inputCaption(c, "Text that can be selected and copied")
				fui.CopyableText(c, "mygo.egoist.dev")
			})
			return col
		},
	})
	registerDemo("textbox", Demo{
		Status: Supported,
		Build: func(c *fui.Context, a *App) ui.Element {
			col := inputColumn(c)
			name := ui.Local(col, "name", func() string { return "Ada Lovelace" })
			notes := ui.Local(col, "notes", func() string { return "" })
			readOnly := ui.Local(col, "readonly", func() string { return "Read-only value" })
			col.Children(func() {
				inputCaption(c, "A single-line text box with a header and placeholder")
				fui.Field(c, "Name", func() ui.Element {
					return fui.TextBox(c, name, fui.InputProps{Placeholder: "Type a name"})
				}, fui.FieldProps{Required: true, Hint: "As it appears on your ID."}).Width(320)
				inputCaption(c, "A read-only text box")
				fui.TextBox(c, readOnly, fui.InputProps{ReadOnly: true}).Width(320)
				inputCaption(c, "A multi-line text box")
				fui.MultilineTextBox(c, notes, fui.InputProps{Placeholder: "Notes"}).Width(320)
			})
			return col
		},
	})
	registerDemo("calendardatepicker", Demo{
		Status: Equivalent,
		Note: "CalendarDatePicker maps to CalendarPicker: a field showing the date, whose popover holds the calendar " +
			"and sets the date on a click. CalendarPicker has no text box beside the calendar, so a date is chosen, not typed.",
		Build: func(c *fui.Context, a *App) ui.Element {
			col := inputColumn(c)
			due := ui.Local(col, "due", func() time.Time { return time.Time{} })
			from := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.Local)
			to := time.Date(2026, time.December, 31, 0, 0, 0, 0, time.Local)
			col.Children(func() {
				inputCaption(c, "A field with a placeholder that opens a calendar")
				fui.Field(c, "Due date", func() ui.Element {
					return fui.CalendarPicker(c, due, fui.CalendarPickerProps{From: from, To: to})
				}, fui.FieldProps{Hint: "Any day of 2026."}).Width(280)
			})
			return col
		},
	})
	registerDemo("calendarview", Demo{
		Status: Equivalent,
		Note: "CalendarView maps to the toolkit's ui.Calendar, shown inline below; fui does not wrap it. " +
			"When the calendar belongs to a field, CalendarPicker hosts the same calendar in a popover.",
		Build: func(c *fui.Context, a *App) ui.Element {
			col := inputColumn(c)
			day := ui.Local(col, "day", func() time.Time {
				return time.Date(2026, time.January, 15, 0, 0, 0, 0, time.Local)
			})
			col.Children(func() {
				inputCaption(c, "A calendar shown inline, choosing one day")
				ui.Box(c.Context).Padding(8).Radius(c.Theme.R.Large).
					Border(1, c.Theme.C.NeutralStroke2).
					Background(c.Theme.C.NeutralBackground1).Children(func() {
					ui.Calendar(c.Context, day)
				})
				fui.Caption1(c, "Chosen: "+day.Format("Monday, Jan 2, 2006")).
					TextColor(c.Theme.C.NeutralForeground3)
			})
			return col
		},
	})
	registerDemo("datepicker", Demo{
		Status: Supported,
		Build: func(c *fui.Context, a *App) ui.Element {
			col := inputColumn(c)
			date := ui.Local(col, "date", func() time.Time {
				return time.Date(2026, time.March, 14, 0, 0, 0, 0, time.Local)
			})
			empty := ui.Local(col, "empty", func() time.Time { return time.Time{} })
			col.Children(func() {
				inputCaption(c, "A date chosen from a calendar")
				fui.Field(c, "Start date", func() ui.Element {
					return fui.DatePicker(c, date, fui.DatePickerProps{})
				}, fui.FieldProps{Hint: date.Format("Monday, Jan 2, 2006")}).Width(280)
				inputCaption(c, "With a placeholder and no date yet")
				fui.Field(c, "End date", func() ui.Element {
					return fui.DatePicker(c, empty, fui.DatePickerProps{Placeholder: "Pick a date"})
				}, fui.FieldProps{Hint: "The clear button empties it."}).Width(280)
			})
			return col
		},
	})
	registerDemo("timepicker", Demo{
		Status: Supported,
		Build: func(c *fui.Context, a *App) ui.Element {
			col := inputColumn(c)
			clock := ui.Local(col, "clock", func() time.Time {
				return time.Date(2026, time.March, 14, 9, 30, 0, 0, time.Local)
			})
			col.Children(func() {
				inputCaption(c, "A time chosen from a time input")
				fui.Field(c, "Starts at", func() ui.Element {
					return fui.TimePicker(c, clock, fui.TimePickerProps{})
				}, fui.FieldProps{Hint: clock.Format("3:04 PM")}).Width(280)
			})
			return col
		},
	})
}
