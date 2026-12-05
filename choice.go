package fui

import (
	"math"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"
)

// firstProp returns the one props struct a component was given, or its
// zero value.
func firstProp[T any](p []T) T {
	if len(p) > 0 {
		return p[0]
	}
	var zero T
	return zero
}

// stepDecimals returns how many digits step has after the decimal point, or
// -1 for a step written in full.
func stepDecimals(step float64) int {
	if step <= 0 {
		return -1
	}
	s := strconv.FormatFloat(step, 'f', -1, 64)
	if i := strings.IndexByte(s, '.'); i >= 0 {
		return len(s) - i - 1
	}
	return 0
}

// clamp returns v within lo and hi.
func clamp[T int | float64](v, lo, hi T) T { return max(lo, min(hi, v)) }

// valueFormat returns f, or a format showing a value to the decimals of
// step.
func valueFormat(step float64, f func(float64) string) func(float64) string {
	if f != nil {
		return f
	}
	dec := stepDecimals(step)
	return func(v float64) string { return strconv.FormatFloat(v, 'f', dec, 64) }
}

// CheckboxProps change how a check box looks. The zero value is enabled.
type CheckboxProps struct{ Disabled bool }

// Checkbox creates a check box toggling checked, with a label to its right
// that toggles it as the box does.
func Checkbox(c *Context, checked *bool, label string, p ...CheckboxProps) ui.Element {
	props := firstProp(p)
	t := c.Theme
	row := ui.CheckboxBase(c.Context, checked)
	row.Gap(8).Disabled(props.Disabled).DimDisabled(false).FocusRing(false)
	hovered := row.Hovered()
	bg, stroke, ink, labelInk := checkColors(t, *checked, hovered, props.Disabled)
	row.Children(func() {
		box := ui.Box(c.Context).Size(16, 16).Shrink(0).Radius(t.R.Small).Center().
			Background(bg).Border(1, stroke).TextColor(ink)
		box.Children(func() {
			if *checked {
				ui.Icon(c.Context, Checkmark).FontSize(12)
			}
		})
		box.DrawOver(func(p *ui.Painter, r ui.Rect) {
			// The row is wider than the box: ring the box, as Checkbox does.
			if row.FocusVisible() {
				p.FocusRing(r, [4]float32{t.R.Small, t.R.Small, t.R.Small, t.R.Small})
			}
		})
		if label != "" {
			t.T.Body1.Apply(ui.Text(c.Context, label)).TextColor(labelInk)
		}
	})
	return row
}

// checkColors returns the face, border, mark and label of a check box.
func checkColors(t *Theme, checked, hovered, disabled bool) (bg, stroke, ink, labelInk ui.Color) {
	c := t.C
	bg, stroke, ink, labelInk = c.NeutralBackground1, c.NeutralStrokeAccessib, c.BrandText, c.NeutralForeground1
	switch {
	case checked && hovered:
		bg = c.CompoundBackgroundHover
	case checked:
		bg = c.CompoundBackground
	case hovered:
		stroke = c.NeutralForeground2
	}
	if disabled {
		bg, stroke = c.NeutralBackground3, c.NeutralStrokeDisabled
		ink, labelInk = c.NeutralForegroundDisabled, c.NeutralForegroundDisabled
	}
	return bg, stroke, ink, labelInk
}

// RadioOption is one choice of a radio group. The zero value is an enabled
// option with no label or hint.
type RadioOption[T comparable] struct {
	Value    T
	Label    string
	Hint     string
	Disabled bool
}

// RadioGroupProps change how a radio group looks. The zero value is an
// enabled column.
type RadioGroupProps struct {
	Disabled   bool
	Horizontal bool
}

// RadioGroup creates a group of radio buttons selecting selected, one of
// options, each named by its label and described by its hint.
func RadioGroup[T comparable](c *Context, selected *T, options []RadioOption[T], p ...RadioGroupProps) ui.Element {
	props := firstProp(p)
	t := c.Theme
	group := ui.RadioGroup(c.Context, func() {
		for _, o := range options {
			radioOption(c, t, selected, o, props.Disabled || o.Disabled)
		}
	})
	group.Gap(8)
	if props.Horizontal {
		group.Row().Gap(16)
	}
	return group
}

// radioOption builds one radio button of a group, or a group of one.
func radioOption[T comparable](c *Context, t *Theme, selected *T, o RadioOption[T], disabled bool) ui.Element {
	row := ui.RadioBase(c.Context, selected, o.Value)
	row.Gap(8).Disabled(disabled).DimDisabled(false).FocusRing(false)
	on := *selected == o.Value
	hovered := row.Hovered()
	face, stroke, dot, labelInk, hintInk := radioColors(t, on, hovered, disabled)
	row.Children(func() {
		circle := ui.Box(c.Context).Size(16, 16).Shrink(0)
		if o.Hint != "" {
			// The circle lines up with the label, above the hint.
			circle.AlignSelf(ui.Start).MarginTop(2)
		}
		circle.DrawOver(func(p *ui.Painter, r ui.Rect) {
			if row.FocusVisible() {
				p.FocusRing(r, [4]float32{r.W / 2, r.W / 2, r.W / 2, r.W / 2})
			}
		})
		circle.Draw(func(p *ui.Painter, r ui.Rect) {
			p.Fill(r, face, r.W/2)
			p.Stroke(ui.Rect{X: r.X + 0.5, Y: r.Y + 0.5, W: r.W - 1, H: r.H - 1}, stroke, (r.W-1)/2, 1)
			if on {
				const d = float32(8)
				p.Fill(ui.Rect{X: r.X + (r.W-d)/2, Y: r.Y + (r.H-d)/2, W: d, H: d}, dot, d/2)
			}
		})
		ui.Column(c.Context).Gap(0).Children(func() {
			t.T.Body1.Apply(ui.Text(c.Context, o.Label)).TextColor(labelInk)
			if o.Hint != "" {
				t.T.Caption1.Apply(ui.Text(c.Context, o.Hint)).TextColor(hintInk)
			}
		})
	})
	return row
}

// radioColors returns the face, border, dot and text of a radio button.
func radioColors(t *Theme, on, hovered, disabled bool) (face, stroke, dot, labelInk, hintInk ui.Color) {
	c := t.C
	face, stroke, dot = c.NeutralBackground1, c.NeutralStrokeAccessib, c.CompoundBackground
	labelInk, hintInk = c.NeutralForeground1, c.NeutralForeground3
	if hovered && !on {
		stroke = c.NeutralForeground2
	}
	if disabled {
		face, stroke, dot = c.NeutralBackground3, c.NeutralStrokeDisabled, c.NeutralStrokeDisabled
		labelInk, hintInk = c.NeutralForegroundDisabled, c.NeutralForegroundDisabled
	}
	return face, stroke, dot, labelInk, hintInk
}

// SwitchProps change how a switch looks. The zero value is enabled.
type SwitchProps struct{ Disabled bool }

// Switch creates a switch turning on on and off, with a label to its right.
func Switch(c *Context, on *bool, label string, p ...SwitchProps) ui.Element {
	props := firstProp(p)
	t := c.Theme
	row := ui.SwitchBase(c.Context, on)
	row.Gap(8).Height(20).Disabled(props.Disabled).DimDisabled(false).FocusRing(false)
	track, stroke, thumb, labelInk := switchColors(t, *on, props.Disabled)
	at := float32(0)
	if *on {
		at = 1
	}
	row.Children(func() {
		box := ui.Box(c.Context).Size(40, 20).Shrink(0).Radius(t.R.Circular).Background(track)
		if stroke != ui.Transparent {
			box.Border(1, stroke)
		}
		box.DrawOver(func(p *ui.Painter, r ui.Rect) {
			if row.FocusVisible() {
				p.FocusRing(r, [4]float32{t.R.Circular, t.R.Circular, t.R.Circular, t.R.Circular})
			}
		})
		box.Draw(func(p *ui.Painter, r ui.Rect) {
			// The thumb sits 4 in from either end, 12 across.
			const d, in = float32(12), float32(4)
			x := r.X + in + at*(r.W-2*in-d)
			p.Fill(ui.Rect{X: x, Y: r.Y + (r.H-d)/2, W: d, H: d}, thumb, d/2)
		})
		if label != "" {
			t.T.Body1.Apply(ui.Text(c.Context, label)).TextColor(labelInk)
		}
	})
	return row
}

// switchColors returns the track, its border, the thumb and the label of a
// switch.
func switchColors(t *Theme, on, disabled bool) (track, stroke, thumb, labelInk ui.Color) {
	c := t.C
	track, stroke, thumb, labelInk = c.NeutralBackground1, c.NeutralStrokeAccessib, c.NeutralStrokeAccessib, c.NeutralForeground1
	if on {
		track, stroke, thumb = c.CompoundBackground, ui.Transparent, c.BrandText
	}
	if disabled {
		track, stroke, thumb = c.NeutralBackground3, c.NeutralStrokeDisabled, c.NeutralStrokeDisabled
		labelInk = c.NeutralForegroundDisabled
	}
	return track, stroke, thumb, labelInk
}

// SliderProps change how a slider looks or acts. The zero value is an
// enabled slider moving freely, showing no value.
type SliderProps struct {
	Disabled  bool
	Step      float64
	ShowValue bool
	Format    func(float64) string
}

// Slider creates a slider setting value between lo and hi, by a step when
// Step is above 0, and showing the value beside it when ShowValue is set.
func Slider(c *Context, value *float64, lo, hi float64, p ...SliderProps) ui.Element {
	props := firstProp(p)
	build := func() ui.Element {
		return slider(c, value, lo, hi, props)
	}
	if !props.ShowValue {
		return build()
	}
	t := c.Theme
	row := ui.Row(c.Context).Gap(8).AlignItems(ui.Center)
	row.Children(func() {
		build().Grow(1)
		format := valueFormat(props.Step, props.Format)
		t.T.Caption1.Apply(ui.Text(c.Context, format(*value))).
			TextColor(t.C.NeutralForeground3).Shrink(0)
	})
	return row
}

// slider builds the track, the filled part and the thumb of a slider.
func slider(c *Context, value *float64, lo, hi float64, props SliderProps) ui.Element {
	t := c.Theme
	s := ui.SliderBase(c.Context, value, lo, hi).Height(20).PaddingX(sliderPad).FocusRing(false)
	if props.Step > 0 {
		s.Step(props.Step)
	}
	s.Disabled(props.Disabled).DimDisabled(false)
	at := float32(0)
	if hi > lo {
		at = float32((*value - lo) / (hi - lo))
	}
	at = max(0, min(1, at))
	rtl := c.Direction() == ui.RightToLeft
	if rtl {
		at = 1 - at
	}
	trackInk, fillInk, thumbInk, ringInk := sliderColors(t, props.Disabled)
	s.Draw(func(p *ui.Painter, r ui.Rect) {
		w := r.W - 2*sliderPad
		if w <= 0 {
			return
		}
		x0, cy := r.X+sliderPad, r.Y+r.H/2
		x := x0 + w*at
		// The filled part runs from the low end: the right right to left.
		from := x0
		if rtl {
			from = x0 + w
		}
		p.Fill(ui.Rect{X: x0, Y: cy - 2, W: w, H: 4}, trackInk, 2)
		p.Fill(ui.Rect{X: min(from, x), Y: cy - 2, W: max(from, x) - min(from, x), H: 4}, fillInk, 2)
		const d = float32(16)
		thumb := ui.Rect{X: x - d/2, Y: cy - d/2, W: d, H: d}
		p.Fill(thumb, thumbInk, d/2)
		p.Stroke(ui.Rect{X: thumb.X + 1, Y: thumb.Y + 1, W: d - 2, H: d - 2}, ringInk, (d-2)/2, 2)
		if s.FocusVisible() {
			// The row is wider than the thumb: ring the thumb.
			p.FocusRing(thumb, [4]float32{d / 2, d / 2, d / 2, d / 2})
		}
	})
	return s
}

// sliderPad is half the thumb plus a DIP, keeping a slider's thumb inside.
const sliderPad float32 = 9

// sliderColors returns the track, the filled part, the thumb and its ring.
func sliderColors(t *Theme, disabled bool) (track, fill, thumb, ring ui.Color) {
	c := t.C
	track, fill, thumb, ring = c.NeutralStroke2, c.CompoundBackground, c.CompoundBackground, c.BrandText
	if disabled {
		track, fill, thumb, ring = c.NeutralStrokeDisabled, c.NeutralStrokeDisabled, c.NeutralBackground3, c.NeutralStrokeDisabled
	}
	return track, fill, thumb, ring
}

// RangeSlider creates a slider of two knobs setting low and high between lo
// and hi, stepping by Step when it is above 0, and showing both values
// beside it when ShowValue is set.
func RangeSlider(c *Context, low, high *float64, lo, hi float64, p ...SliderProps) ui.Element {
	props := firstProp(p)
	build := func() ui.Element {
		rs := ui.RangeSlider(c.Context, low, high, lo, hi, props.Step).Height(20)
		return rs.Disabled(props.Disabled).DimDisabled(false)
	}
	if !props.ShowValue {
		return build()
	}
	t := c.Theme
	row := ui.Row(c.Context).Gap(8).AlignItems(ui.Center)
	row.Children(func() {
		build().Grow(1)
		format := valueFormat(props.Step, props.Format)
		text := format(*low) + " – " + format(*high)
		t.T.Caption1.Apply(ui.Text(c.Context, text)).TextColor(t.C.NeutralForeground3).Shrink(0)
	})
	return row
}

// SpinButtonProps change how a spin button acts. The zero value is an
// enabled spin button stepping by 1, without a suffix.
type SpinButtonProps struct {
	Disabled bool
	Step     float64
	Suffix   string
}

// SpinButton creates a field editing value as a number between lo and hi,
// stepped by its up and down buttons, showing suffix after the number. Type
// a number to set it.
func SpinButton(c *Context, value *float64, lo, hi float64, p ...SpinButtonProps) ui.Element {
	props := firstProp(p)
	t := c.Theme
	step := props.Step
	if step <= 0 {
		step = 1
	}
	dec := stepDecimals(step)
	format := valueFormat(step, nil)
	row := ui.Row(c.Context).Height(32).Radius(t.R.Medium).Border(1, t.C.NeutralStroke1).
		Background(t.C.NeutralBackground1).Clip().Disabled(props.Disabled).DimDisabled(false)
	if row.Hovered() && !props.Disabled {
		row.BorderColor(t.C.NeutralStrokeAccessib)
	}
	valueInk := t.C.NeutralForeground1
	if props.Disabled {
		valueInk = t.C.NeutralForegroundDisabled
	}
	// text is what the field shows, which typing owns until the value
	// changes or the field loses the focus.
	text := ui.Local(row, "text", func() string { return format(*value) })
	shown := ui.Local(row, "shown", func() float64 { return *value })
	if *value != *shown {
		*text, *shown = format(*value), *value
	}
	// apply moves the value to v, within the bounds and rounded to the
	// decimals of the step, as the toolkit's number input does.
	apply := func(v float64) {
		v = clamp(v, lo, hi)
		if dec >= 0 {
			p := math.Pow(10, float64(dec))
			v = math.Round(v*p) / p
		}
		*value, *shown = v, v
	}
	// set applies a step, showing it in the field.
	set := func(v float64) {
		apply(v)
		*text = format(*value)
	}
	suffixInk := t.C.NeutralForeground3
	if props.Disabled {
		suffixInk = t.C.NeutralForegroundDisabled
	}
	row.Children(func() {
		field := ui.Row(c.Context).Grow(1).Shrink(1).FillHeight().PaddingX(12).Gap(4).AlignItems(ui.Center)
		field.Children(func() {
			in := ui.TextInputBase(c.Context, text)
			in.Grow(1).Shrink(1).MinWidth(0).TextColor(valueInk)
			if in.Changed() {
				// A number in range applies as it is typed; the text stays
				// as typed until the field is left.
				if v, err := strconv.ParseFloat(strings.TrimSpace(*text), 64); err == nil && v >= lo && v <= hi {
					apply(v)
				}
			}
			switch {
			case in.Shortcut(0, ui.KeyUp):
				set(*value + step)
			case in.Shortcut(0, ui.KeyDown):
				set(*value - step)
			}
			if !in.Focused() {
				// A typed number shows rounded once it is left.
				*text, *shown = format(*value), *value
			}
			if props.Suffix != "" {
				t.T.Body1.Apply(ui.Text(c.Context, props.Suffix)).TextColor(suffixInk)
			}
			if in.Focused() && !props.Disabled {
				// The toolkit draws no ring on an input: the field shows it,
				// as Input does.
				row.BorderColor(t.C.BrandStroke1).BorderWidth(0, 0, 2, 0)
			}
			if !props.Disabled {
				field.OnClick(func() { in.Focus() })
			}
		})
		ui.Box(c.Context).Width(1).FillHeight().Shrink(0).Background(t.C.NeutralStroke2)
		ui.Column(c.Context).Width(26).Shrink(0).Children(func() {
			spinStep(c, t, ChevronUp, true, props.Disabled, func() { set(*value + step) })
			spinStep(c, t, ChevronDown, false, props.Disabled, func() { set(*value - step) })
		})
	})
	return row
}

// spinStep builds one half of a spin button's buttons.
func spinStep(c *Context, t *Theme, icon *ui.SVG, up, disabled bool, onClick func()) {
	btn := ui.Box(c.Context).Height(15).Center()
	hovered, pressed := btn.Hovered(), btn.Pressed()
	ink := t.C.NeutralForeground1
	if disabled {
		ink = t.C.NeutralForegroundDisabled
	}
	btn.TextColor(ink)
	btn.Draw(func(p *ui.Painter, r ui.Rect) {
		switch {
		case pressed:
			p.Fill(r, t.C.NeutralBackground5, 0)
		case hovered:
			p.Fill(r, t.C.NeutralBackground3, 0)
		}
		if up {
			p.Fill(ui.Rect{X: r.X, Y: r.Y + r.H - 1, W: r.W, H: 1}, t.C.NeutralStroke2, 0)
		}
	})
	btn.Label(map[bool]string{true: "Increase", false: "Decrease"}[up])
	btn.Children(func() {
		ui.Icon(c.Context, icon).FontSize(12)
	})
	if !disabled {
		btn.OnClick(onClick)
	}
}

// RatingProps change how a rating looks. The zero value is an editable,
// unnamed rating.
type RatingProps struct {
	Disabled bool
	ReadOnly bool
	Label    string
}

// Rating creates a row of max stars showing value, which a click and the
// arrow keys set unless ReadOnly or Disabled.
func Rating(c *Context, value *int, max int, p ...RatingProps) ui.Element {
	props := firstProp(p)
	t := c.Theme
	n := max
	if n <= 0 {
		n = 5
	}
	*value = clamp(*value, 0, n)
	row := ui.Row(c.Context).Gap(2).Focusable().Role(ui.RoleSlider).
		Range(0, float64(n), float64(*value)).Step(1).AlignSelf(ui.Start)
	row.Disabled(props.Disabled).DimDisabled(false).ReadOnly(props.ReadOnly)
	if props.Label != "" {
		row.Label(props.Label)
	}
	set := func(v int) {
		*value = clamp(v, 0, n)
	}
	if !props.ReadOnly && !props.Disabled {
		switch {
		case row.Shortcut(0, ui.KeyRight), row.Shortcut(0, ui.KeyUp):
			set(*value + 1)
		case row.Shortcut(0, ui.KeyLeft), row.Shortcut(0, ui.KeyDown):
			set(*value - 1)
		case row.Shortcut(0, ui.KeyHome):
			set(0)
		case row.Shortcut(0, ui.KeyEnd):
			set(n)
		}
	}
	onInk, offInk := ratingColors(t, props.Disabled)
	row.Children(func() {
		for i := range n {
			star := ui.Box(c.Context).Size(20, 20).Shrink(0).Center()
			on := i < *value
			ink, icon := offInk, StarOutline
			if on {
				ink, icon = onInk, Star
			}
			star.TextColor(ink)
			star.Children(func() { ui.Icon(c.Context, icon).FontSize(20) })
			if props.ReadOnly || props.Disabled {
				continue
			}
			star.OnClick(func() {
				// A click on the star set clears it, as a rating clears.
				if *value == i+1 {
					set(0)
				} else {
					set(i + 1)
				}
			})
		}
	})
	return row
}

// ratingColors returns the color of a filled star and of an empty one.
func ratingColors(t *Theme, disabled bool) (on, off ui.Color) {
	if disabled {
		return t.C.NeutralForegroundDisabled, t.C.NeutralStrokeDisabled
	}
	return t.C.BrandForeground1, t.C.NeutralStroke1
}
