package fui

import (
	"time"

	"github.com/egoist/mygo/ui"
)

// MessageBarProps change how a message bar looks or acts. The zero value
// is a bar with no actions that stays until the app removes it.
type MessageBarProps struct {
	// Dismissible shows a button that hides the bar, which runs OnDismiss.
	Dismissible bool
	// OnDismiss runs when the dismiss button is pressed, or nil.
	OnDismiss func()
	// Actions builds links under the text, as "Undo" and "View details".
	Actions func()
}

// MessageBar creates a Fluent message bar of level above the content: the
// level's colors, an icon and text, optional actions and a dismiss button.
func MessageBar(c *Context, level MessageLevel, text string, p ...MessageBarProps) ui.Element {
	props := MessageBarProps{}
	if len(p) > 0 {
		props = p[0]
	}
	t := c.Theme
	fg, icon := messageTone(t, level)
	bg, border := messageBarTone(t, level)

	bar := ui.Row(c.Context).FillWidth().Padding(8, 12).Gap(8).
		Radius(t.R.Medium).Background(bg).Border(1, border).
		AlignItems(ui.Start)
	bar.Children(func() {
		ui.Icon(c.Context, icon).FontSize(16).TextColor(fg)
		col := ui.Column(c.Context).Gap(4).Grow(1).Shrink(1)
		col.Children(func() {
			Text(c, text)
			if props.Actions != nil {
				actions := ui.Row(c.Context).Gap(8)
				actions.TextColor(t.C.BrandForegroundLink)
				actions.Children(props.Actions)
			}
		})
		if props.Dismissible {
			dismiss := ui.ButtonBase(c.Context).Size(24, 24).Padding(0).
				Radius(t.R.Medium).Label("Dismiss")
			switch {
			case dismiss.Pressed():
				dismiss.Background(t.C.NeutralBackground5)
			case dismiss.Hovered():
				dismiss.Background(t.C.NeutralBackground3)
			}
			if props.OnDismiss != nil {
				dismiss.OnClick(props.OnDismiss)
			}
			dismiss.Children(func() {
				ui.Icon(c.Context, Dismiss).FontSize(16).TextColor(t.C.NeutralForeground2)
			})
		}
	})
	return bar
}

func messageBarTone(t *Theme, level MessageLevel) (bg, border ui.Color) {
	switch level {
	case MessageError:
		return t.C.DangerBackground, t.C.DangerBorder
	case MessageWarning:
		return t.C.WarningBackground, t.C.WarningBorder
	case MessageSuccess:
		return t.C.SuccessBackground, t.C.SuccessBorder
	}
	return t.C.InfoBackground, t.C.InfoBorder
}

// ProgressBarProps change how a progress bar looks. The zero value is a
// 2 DIP bar of the value given.
type ProgressBarProps struct {
	// Indeterminate slides a segment across the track, for work of unknown
	// length, and ignores the value.
	Indeterminate bool
	// Thickness is the height of the track, 2 when zero.
	Thickness float32
	// Label names the bar above it and to assistive technology.
	Label string
}

// ProgressBar creates a Fluent progress bar filled to value from 0 to 1,
// from the left.
func ProgressBar(c *Context, value float64, p ...ProgressBarProps) ui.Element {
	props := ProgressBarProps{}
	if len(p) > 0 {
		props = p[0]
	}
	t := c.Theme
	thickness := props.Thickness
	if thickness <= 0 {
		thickness = 2
	}
	v := min(max(value, 0), 1)
	shown := v
	if props.Indeterminate {
		shown = -1
	}

	col := ui.Column(c.Context).Gap(4)
	col.Children(func() {
		if props.Label != "" {
			Caption1(c, props.Label).TextColor(t.C.NeutralForeground3)
		}
		track := ui.Box(c.Context).Height(thickness).FillWidth().
			Radius(t.R.Circular).Background(t.C.NeutralStroke1).
			Role(ui.RoleProgress).Range(0, 1, shown)
		if props.Label != "" {
			track.Label(props.Label)
		}
		track.Draw(func(p *ui.Painter, r ui.Rect) {
			rad := r.H / 2
			if props.Indeterminate {
				p.AnimationFrame()
				phase := float32(p.Now().UnixMilli()%1500) / 1500
				w := r.W * 0.3
				x := r.X - w + (r.W+w)*phase
				p.Clip(r, rad, func() {
					p.Fill(ui.Rect{X: x, Y: r.Y, W: w, H: r.H}, t.C.BrandBackground, rad)
				})
				return
			}
			if v <= 0 {
				return
			}
			p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W * float32(v), H: r.H}, t.C.BrandBackground, rad)
		})
	})
	return col
}

// SpinnerProps change how a spinner looks. The zero value is a 20 DIP
// spinner without a name.
type SpinnerProps struct {
	// Size is its width and height, 20 when zero.
	Size float32
	// Label names it for assistive technology.
	Label string
}

// Spinner creates a Fluent spinner: a brand arc turning around a muted
// ring.
func Spinner(c *Context, p ...SpinnerProps) ui.Element {
	props := SpinnerProps{}
	if len(p) > 0 {
		props = p[0]
	}
	t := c.Theme
	size := props.Size
	if size <= 0 {
		size = 20
	}
	e := ui.Box(c.Context).Size(size, size).Shrink(0).
		Role(ui.RoleProgress).Busy(true).Range(0, 1, -1)
	if props.Label != "" {
		e.Label(props.Label)
	}
	spin := e.Loop("spin", 1200*time.Millisecond, ui.Linear)
	radius := size/2 - 1
	e.Draw(func(p *ui.Painter, r ui.Rect) {
		cx, cy := r.X+r.W/2, r.Y+r.H/2
		var ring ui.Path
		ring.Circle(cx, cy, radius)
		p.StrokePath(&ring, 2, t.C.NeutralStroke2)

		var arc ui.Path
		arc.Circle(cx, cy, radius)
		p.Transform(ui.Rotation(spin*360), cx, cy, func() {
			p.StrokePath(arc.Trim(0, 0.25), 2, t.C.BrandStroke1)
		})
	})
	return e
}

// ShimmerProps change how a shimmer looks. The zero value is one bar 16
// high across its parent, with small corners.
type ShimmerProps struct {
	// Width is the width of the bars, and they fill their parent when zero.
	Width float32
	// Height is the height of each bar, 16 when zero.
	Height float32
	// Radius is the corner radius, the theme's small one when zero.
	Radius float32
	// Lines is how many bars stack, one when zero.
	Lines int
}

// Shimmer creates placeholder bars with a light sweep across them, shown
// while the content they stand for loads.
func Shimmer(c *Context, p ...ShimmerProps) ui.Element {
	props := ShimmerProps{}
	if len(p) > 0 {
		props = p[0]
	}
	t := c.Theme
	height := props.Height
	if height <= 0 {
		height = 16
	}
	radius := props.Radius
	if radius <= 0 {
		radius = t.R.Small
	}
	lines := props.Lines
	if lines < 1 {
		lines = 1
	}
	base, highlight := t.C.NeutralBackground3, t.C.NeutralBackground1

	col := ui.Column(c.Context).Gap(8)
	// One sweep for every bar, so they shimmer together.
	phase := col.Loop("shimmer", 1800*time.Millisecond, ui.Linear)
	col.Children(func() {
		for range lines {
			bar := ui.Box(c.Context).Height(height)
			if props.Width > 0 {
				bar.Width(props.Width)
			} else {
				bar.FillWidth()
			}
			bar.Draw(func(p *ui.Painter, r ui.Rect) {
				at := -0.25 + 1.5*phase
				p.FillGradient(r, ui.LinearGradient{Angle: 90, Stops: []ui.GradientStop{
					{Color: base, At: 0},
					{Color: base, At: at - 0.2},
					{Color: highlight, At: at},
					{Color: base, At: at + 0.2},
					{Color: base, At: 1},
				}}, radius)
			})
		}
	})
	return col
}

// InfoLabel shows a Fluent label with an info icon after it, whose tip
// tells more on hover and on the keyboard focus.
func InfoLabel(c *Context, text, tip string) ui.Element {
	t := c.Theme
	row := ui.Row(c.Context).Gap(4).AlignItems(ui.Center)
	row.Children(func() {
		Label(c, text)
		icon := ui.Box(c.Context).Size(16, 16).Shrink(0).Focusable()
		if tip != "" {
			icon.Label("More information").Description(tip)
		}
		icon.Children(func() {
			ui.Icon(c.Context, Info).FontSize(16).TextColor(t.C.NeutralForeground3)
		})
		if tip != "" {
			ui.TooltipBase(c.Context, icon, func(face ui.Element) {
				face.Background(t.C.NeutralBackgroundInvert).Radius(t.R.Medium).
					Padding(4, 8).MaxWidth(320)
				Caption1(c, tip).TextColor(t.C.NeutralForegroundInvert)
			})
		}
	})
	return row
}

// FieldsetProps change how a fieldset looks or acts. The zero value is an
// enabled group without a hint.
type FieldsetProps struct {
	// Disabled tells assistive technology the group is unavailable, and
	// dims its body, which takes no input.
	Disabled bool
	// Hint is a caption under the legend, saying what the group is for.
	Hint string
}

// Fieldset creates a bordered group of controls, named by legend and built
// by body in a column.
func Fieldset(c *Context, legend string, body func(), p ...FieldsetProps) ui.Element {
	props := FieldsetProps{}
	if len(p) > 0 {
		props = p[0]
	}
	t := c.Theme
	set := ui.Column(c.Context).Padding(12).Gap(8).Radius(t.R.Large).
		Border(1, t.C.NeutralStroke2).
		Role(ui.RoleGroup).Label(legend).
		AccessDisabled(props.Disabled)
	set.Children(func() {
		head := ui.Column(c.Context).Gap(2)
		head.Children(func() {
			Subtitle1(c, legend)
			if props.Hint != "" {
				Caption1(c, props.Hint).TextColor(t.C.NeutralForeground3)
			}
		})
		if body != nil {
			inner := ui.Column(c.Context).Gap(12)
			inner.Children(body)
			if props.Disabled {
				inner.Disabled(true)
			}
		}
	})
	return set
}
