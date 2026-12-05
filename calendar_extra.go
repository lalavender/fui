package fui

import (
	"time"

	"github.com/egoist/mygo/ui"
)

// CalendarPickerProps limit the days a calendar picker chooses. The zero
// value limits nothing.
type CalendarPickerProps struct {
	// From is the first day it chooses, never one before it when set.
	From time.Time
	// To is the last day it chooses, never one after it when set.
	To time.Time
}

// CalendarPicker creates the reference project's calendar picker: a 32 high
// Fluent field-button showing date, or "Pick a date", with a Calendar icon,
// whose popover shows a calendar; choosing a day sets date and closes it,
// and Escape or a press outside closes it too. A day before From or after
// To is not chosen: ui.Calendar has no range limit, so the calendar lists
// every day of the month and a click on one out of range changes nothing. A
// click on the day date already holds reports no change, as ui.Calendar only
// reports another day.
func CalendarPicker(c *Context, date *time.Time, p ...CalendarPickerProps) ui.Element {
	props := firstProp(p)
	t := c.Theme
	var cur time.Time
	if date != nil {
		cur = *date
	}
	set := !cur.IsZero()

	field := ui.Row(c.Context).Height(32).Padding(0, 12).Gap(6).Radius(t.R.Medium).AlignItems(ui.Center)
	open := ui.Local(field, "open", func() bool { return false })
	var trigger ui.Element
	field.Children(func() {
		trigger = ui.ButtonBase(c.Context)
		trigger.Height(32).Padding(0).Gap(6).Grow(1).AlignItems(ui.Center).Justify(ui.Start).Role(ui.RolePopUpButton)
		if trigger.Clicked() {
			*open = !*open
		}
		trigger.Children(func() {
			ui.Icon(c.Context, Calendar).FontSize(16)
			label := "Pick a date"
			if set {
				label = cur.Format(datePickerLayout)
			}
			txt := ui.Text(c.Context, label).SingleLine()
			t.T.Body1.Apply(txt)
			if !set {
				txt.TextColor(t.C.NeutralForeground3)
			}
		})
	})
	styleFieldBox(field, t, false, false, trigger.Focused())

	ui.PopoverBase(c.Context, field, open, func(panel ui.Element) {
		panel.Margin(4, 0, 0, 0).Padding(8).Radius(t.R.Large).
			Background(t.C.NeutralBackground1).Border(1, t.C.NeutralStroke2)
		t.Shadow(panel, 16)
		day := cur
		if day.IsZero() {
			day = time.Now()
		}
		cal := ui.Calendar(c.Context, &day).Browse().AutoFocus()
		if cal.Changed() && props.holds(day) {
			if date != nil {
				*date = day
			}
			*open = false
		}
	})
	return field
}

// holds reports whether d is a day the picker may choose: on or between
// From and To, whichever are set.
func (p CalendarPickerProps) holds(d time.Time) bool {
	i := dayIndex(d)
	return (p.From.IsZero() || i >= dayIndex(p.From)) && (p.To.IsZero() || i <= dayIndex(p.To))
}

// dayIndex numbers d's civil date, ignoring its clock and its location, so
// that two dates compare as the days they show.
func dayIndex(d time.Time) int {
	y, m, day := d.Date()
	return y*10000 + int(m)*100 + day
}
