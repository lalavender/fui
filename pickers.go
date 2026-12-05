package fui

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"
)

// TagPickerProps change how a tag picker looks. The zero value is an
// enabled picker with no placeholder and no suggestions.
type TagPickerProps struct {
	Placeholder string
	Suggestions []string
	Disabled    bool
}

// TagPicker creates a Fluent field of tags editing tags: Enter adds what was
// typed, a suggestion its click, and a tag's button removes it, as Backspace
// does in an empty field.
func TagPicker(c *Context, tags *[]string, p ...TagPickerProps) ui.Element {
	props := TagPickerProps{}
	if len(p) > 0 {
		props = p[0]
	}
	if tags == nil {
		tags = new([]string)
	}
	t := c.Theme

	field := ui.Row(c.Context).MinHeight(32).Padding(4, 6).Gap(4).Radius(t.R.Medium).
		Wrap().AlignItems(ui.Center)
	text := ui.Local(field, "text", func() string { return "" })
	open := ui.Local(field, "open", func() bool { return false })

	add := func(v string) {
		v = strings.TrimSpace(v)
		if v == "" || tagKnown(*tags, v) {
			return
		}
		*tags = append(*tags, v)
	}
	var in ui.Element
	field.Children(func() {
		for i, tag := range *tags {
			at := i
			Tag(c, tag, TagProps{Dismissible: !props.Disabled, OnDismiss: func() {
				*tags = append((*tags)[:at], (*tags)[at+1:]...)
			}})
		}
		in = ui.TextInputBase(c.Context, text)
		in.Grow(1).Shrink(1).MinWidth(80)
		in.Placeholder(props.Placeholder).PlaceholderColor(t.C.NeutralForeground3)
		if props.Disabled {
			in.Disabled(true)
		}
		in.OnTextKey(func(k ui.TextKey) bool {
			if k.Key == ui.KeyBackspace && k.Text() == "" && len(*tags) > 0 {
				*tags = (*tags)[:len(*tags)-1]
				return true
			}
			return false
		})
		if in.Submitted() {
			add(*text)
			in.ReplaceText(0, math.MaxInt, "")
			*open = false
		}
	})
	styleFieldBox(field, t, false, props.Disabled, in.Focused())

	matches := tagPickerMatches(props.Suggestions, *tags, *text)
	if in.Changed() && len(matches) > 0 {
		*open = true
	}
	if *text == "" || len(matches) == 0 {
		*open = false
	}
	ui.PopoverBase(c.Context, field, open, func(panel ui.Element) {
		panel.Margin(4, 0, 0, 0).Padding(4).Radius(t.R.Large).
			Background(t.C.NeutralBackground1).Border(1, t.C.NeutralStroke2).MaxHeight(256)
		if b := field.Bounds(); b.W > 0 {
			panel.MinWidth(b.W)
		}
		t.Shadow(panel, 16)
		ui.Scroll(c.Context).Shrink(1).Children(func() {
			for _, s := range matches {
				row := ui.ButtonBase(c.Context)
				row.Height(32).Padding(0, 8).Gap(8).Radius(t.R.Medium).TextColor(t.C.NeutralForeground1)
				if row.Hovered() {
					row.Background(t.C.NeutralBackground3)
				}
				if row.Clicked() {
					add(s)
					in.ReplaceText(0, math.MaxInt, "")
					*open = false
				}
				row.Children(func() {
					txt := ui.Text(c.Context, s).SingleLine()
					t.T.Body1.Apply(txt)
				})
			}
		})
	})
	return field
}

// tagKnown reports whether tags already holds v.
func tagKnown(tags []string, v string) bool {
	for _, tag := range tags {
		if tag == v {
			return true
		}
	}
	return false
}

// tagPickerMatches returns the suggestions holding text that are not tags.
func tagPickerMatches(suggestions, tags []string, text string) []string {
	q := strings.ToLower(strings.TrimSpace(text))
	if q == "" {
		return nil
	}
	var out []string
	for _, s := range suggestions {
		if tagKnown(tags, s) || !strings.Contains(strings.ToLower(s), q) {
			continue
		}
		out = append(out, s)
	}
	return out
}

// DatePickerProps change how a date picker looks. The zero value is an
// enabled picker with no placeholder.
type DatePickerProps struct {
	Placeholder string
	Disabled    bool
}

// datePickerLayout writes the date of a DatePicker, as "Jan 2, 2026".
const datePickerLayout = "Jan 2, 2006"

// DatePicker creates a Fluent field showing date, which a calendar in a
// popover changes: choosing a day sets date and closes it.
func DatePicker(c *Context, date *time.Time, p ...DatePickerProps) ui.Element {
	props := DatePickerProps{}
	if len(p) > 0 {
		props = p[0]
	}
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
		switch {
		case props.Disabled:
			trigger.Disabled(true).DimDisabled(false)
		case trigger.Clicked():
			*open = !*open
		}
		trigger.Children(func() {
			ui.Icon(c.Context, Calendar).FontSize(16)
			switch {
			case set:
				txt := ui.Text(c.Context, cur.Format(datePickerLayout)).SingleLine()
				t.T.Body1.Apply(txt)
			case props.Placeholder != "":
				txt := ui.Text(c.Context, props.Placeholder).SingleLine()
				t.T.Body1.Apply(txt).TextColor(t.C.NeutralForeground3)
			}
		})
		if set && !props.Disabled {
			smallIconButton(c, "Clear date", Dismiss, 16, t.C.NeutralBackground5, func() {
				if date != nil {
					*date = time.Time{}
				}
				*open = false
			})
		}
	})
	styleFieldBox(field, t, false, props.Disabled, trigger.Focused())

	ui.PopoverBase(c.Context, field, open, func(panel ui.Element) {
		panel.Margin(4, 0, 0, 0).Padding(8).Radius(t.R.Large).
			Background(t.C.NeutralBackground1).Border(1, t.C.NeutralStroke2)
		t.Shadow(panel, 16)
		day := cur
		if day.IsZero() {
			day = time.Now()
		}
		cal := ui.Calendar(c.Context, &day).Browse().AutoFocus()
		if cal.Changed() {
			if date != nil {
				*date = day
			}
			*open = false
		}
	})
	return field
}

// TimePickerProps change how a time picker looks. The zero value is an
// enabled picker.
type TimePickerProps struct {
	Disabled bool
}

// TimePicker creates a Fluent field showing the time of tm, which a time
// input in a popover changes: choosing a time sets tm and closes it.
func TimePicker(c *Context, tm *time.Time, p ...TimePickerProps) ui.Element {
	props := TimePickerProps{}
	if len(p) > 0 {
		props = p[0]
	}
	t := c.Theme
	var cur time.Time
	if tm != nil {
		cur = *tm
	}

	field := ui.Row(c.Context).Height(32).Padding(0, 12).Gap(6).Radius(t.R.Medium).AlignItems(ui.Center)
	open := ui.Local(field, "open", func() bool { return false })
	var trigger ui.Element
	field.Children(func() {
		trigger = ui.ButtonBase(c.Context)
		trigger.Height(32).Padding(0).Gap(6).Grow(1).AlignItems(ui.Center).Justify(ui.Start).Role(ui.RolePopUpButton)
		switch {
		case props.Disabled:
			trigger.Disabled(true).DimDisabled(false)
		case trigger.Clicked():
			*open = !*open
		}
		trigger.Children(func() {
			ui.Icon(c.Context, Clock).FontSize(16)
			txt := ui.Text(c.Context, cur.Format(timePickerLayout(c))).SingleLine()
			t.T.Body1.Apply(txt)
		})
	})
	styleFieldBox(field, t, false, props.Disabled, trigger.Focused())

	ui.PopoverBase(c.Context, field, open, func(panel ui.Element) {
		panel.Margin(4, 0, 0, 0).Padding(8).Radius(t.R.Large).
			Background(t.C.NeutralBackground1).Border(1, t.C.NeutralStroke2)
		t.Shadow(panel, 16)
		value := cur
		if ui.TimeInput(c.Context, &value).Changed() {
			if tm != nil {
				*tm = value
			}
			*open = false
		}
	})
	return field
}

// timePickerLayout writes the time of a TimePicker in the hour cycle the
// region's formats use, as its time input shows it.
func timePickerLayout(c *Context) string {
	if r := c.Region(); r.HourCycle == 12 {
		return "3:04 PM"
	} else if r.HourCycle != 24 && i18n.RegionFor(c.Locale()).HourCycle == 12 {
		return "3:04 PM"
	}
	return "15:04"
}

// ColorPickerProps change how a color picker looks. The zero value names it
// "Color" and offers the theme's brand and neutral colors.
type ColorPickerProps struct {
	Label  string
	Colors []ui.Color
	// Hue adds the toolkit's saturation and brightness square and hue strip
	// above the swatches, for choosing any color rather than only a swatch.
	Hue bool
}

// ColorPicker creates a Fluent swatch button showing color, whose popover
// picks one of Colors, or Clear, which sets it transparent.
func ColorPicker(c *Context, color *ui.Color, p ...ColorPickerProps) ui.Element {
	props := ColorPickerProps{}
	if len(p) > 0 {
		props = p[0]
	}
	t := c.Theme
	var cur ui.Color
	if color != nil {
		cur = *color
	}
	btn := ui.ButtonBase(c.Context)
	btn.Size(32, 32).Padding(0).Radius(t.R.Medium).Label(firstNonEmpty(props.Label, "Color"))
	btn.Background(faceOf(t, cur))
	if btn.Hovered() {
		btn.Border(1, t.C.NeutralStrokeAccessib)
	} else {
		btn.Border(1, t.C.NeutralStroke1)
	}
	open := ui.Local(btn, "open", func() bool { return false })
	if btn.Clicked() {
		*open = !*open
	}

	ui.PopoverBase(c.Context, btn, open, func(panel ui.Element) {
		panel.Margin(6, 0, 0, 0).Padding(8).Gap(8).Radius(t.R.Large).
			Background(t.C.NeutralBackground1).Border(1, t.C.NeutralStroke2)
		t.Shadow(panel, 16)
		if props.Hue && color != nil {
			ui.ColorPicker(c.Context, color)
		}
		swatches := props.Colors
		if len(swatches) == 0 {
			swatches = defaultSwatches(t)
		}
		for i := 0; i < len(swatches); i += 8 {
			end := min(i+8, len(swatches))
			row := ui.Row(c.Context).Gap(4)
			row.Children(func() {
				for _, sw := range swatches[i:end] {
					colorSwatch(c, sw, color, open, 24)
				}
			})
		}
		if clear := Button(c, "Clear", ButtonProps{Appearance: AppearanceTransparent}); clear.Clicked() {
			if color != nil {
				*color = ui.Transparent
			}
			*open = false
		}
	})
	return btn
}

// SwatchColorPickerProps change how a swatch picker looks. The zero value
// names no group and shows eight swatches a row.
type SwatchColorPickerProps struct {
	Label   string
	Columns int
}

// SwatchColorPicker creates an inline grid of round swatches choosing one of
// colors into color, the chosen one ringed in the brand color.
func SwatchColorPicker(c *Context, color *ui.Color, colors []ui.Color, p ...SwatchColorPickerProps) ui.Element {
	props := SwatchColorPickerProps{}
	if len(p) > 0 {
		props = p[0]
	}
	cols := props.Columns
	if cols <= 0 {
		cols = 8
	}
	group := ui.Column(c.Context).Gap(4).Role(ui.RoleGroup)
	if props.Label != "" {
		group.Label(props.Label)
	}
	group.Children(func() {
		for i := 0; i < len(colors); i += cols {
			end := min(i+cols, len(colors))
			row := ui.Row(c.Context).Gap(4)
			row.Children(func() {
				for _, sw := range colors[i:end] {
					colorSwatch(c, sw, color, nil, 24)
				}
			})
		}
	})
	return group
}

// colorSwatch creates a round swatch choosing sw into target, ringed in the
// brand color while it is the choice. close, when set, closes the popover
// the swatch is in.
func colorSwatch(c *Context, sw ui.Color, target *ui.Color, close *bool, size float32) ui.Element {
	t := c.Theme
	b := ui.ButtonBase(c.Context)
	b.Size(size, size).Padding(0).Radius(t.R.Circular).Background(faceOf(t, sw)).Label(colorName(sw))
	if (target != nil && *target == sw) || b.Hovered() {
		b.Border(2, t.C.BrandStroke1)
	} else {
		b.Border(1, t.C.NeutralStroke1)
	}
	if b.Clicked() {
		if target != nil {
			*target = sw
		}
		if close != nil {
			*close = false
		}
	}
	return b
}

// faceOf returns the face a swatch of c shows: the window's own background
// for a color of nothing, so that it reads as empty.
func faceOf(t *Theme, c ui.Color) ui.Color {
	if c.A == 0 {
		return t.C.NeutralBackground1
	}
	return c
}

// colorName names a color for assistive technology, as its hex value.
func colorName(c ui.Color) string {
	if c.A == 0 {
		return "Transparent"
	}
	return fmt.Sprintf("#%02x%02x%02x", c.R, c.G, c.B)
}

// defaultSwatches returns the palette of a color picker with none: the
// theme's brand colors and its neutrals.
func defaultSwatches(t *Theme) []ui.Color {
	c := t.C
	return []ui.Color{
		c.BrandBackground, c.BrandBackgroundHover, c.BrandBackgroundPress,
		c.BrandForeground1, c.BrandForeground2, c.BrandBackground2,
		c.CompoundBackground, c.CompoundBackgroundHover,
		c.NeutralForeground1, c.NeutralForeground2, c.NeutralForeground3,
		c.NeutralBackground1, c.NeutralBackground3, c.NeutralBackground5,
		c.NeutralStroke1, c.NeutralStrokeAccessib,
	}
}
