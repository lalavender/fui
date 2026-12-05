package fui

import (
	"github.com/egoist/mygo/ui"
)

// ControlSize is the size of a control.
type ControlSize int

const (
	SizeMedium ControlSize = iota
	SizeSmall
	SizeLarge
)

// Appearance is the look of a button, of Fluent 2's button appearances.
type Appearance int

const (
	AppearanceSecondary Appearance = iota
	AppearancePrimary
	AppearanceOutline
	AppearanceSubtle
	AppearanceTransparent
)

// ButtonProps change how a button looks or acts. The zero value is a
// medium secondary button.
type ButtonProps struct {
	Appearance Appearance
	Danger     bool
	Disabled   bool
	Block      bool
	Size       ControlSize
	Icon       *ui.SVG
	IconAfter  *ui.SVG
	Tooltip    string
	// Label names a button that shows only an icon, for assistive
	// technology.
	Label   string
	OnClick func()
}

// Button creates a Fluent button. Ask the returned element's Clicked
// whether it was pressed, or give OnClick.
func Button(c *Context, label string, p ...ButtonProps) ui.Element {
	props := firstButtonProps(p)
	t := c.Theme
	e := ui.ButtonBase(c.Context)
	height, padX, gap, fontSize := buttonMetrics(props.Size)

	hovered, pressed := e.Hovered(), e.Pressed()
	bg, fg, stroke := buttonColors(t, props, hovered, pressed)

	e = e.Height(height).Padding(0, padX).Gap(gap).Radius(t.R.Medium).
		TextColor(fg).Disabled(props.Disabled).DimDisabled(false)
	if bg != ui.Transparent {
		e = e.Background(bg)
	}
	if stroke != ui.Transparent {
		e = e.Border(1, stroke)
	}
	if props.Block {
		e = e.FillWidth()
	}
	if props.Tooltip != "" {
		e = e.Tooltip(props.Tooltip)
	}
	if props.Label != "" {
		e = e.Label(props.Label)
	}
	if props.OnClick != nil {
		e = e.OnClick(props.OnClick)
	}
	e.Children(func() {
		if props.Icon != nil {
			ui.Icon(c.Context, props.Icon).FontSize(fontSize + 2)
		}
		if label != "" {
			txt := ui.Text(c.Context, label).SingleLine()
			txt = t.T.Body1Strong.Apply(txt)
			txt.FontSize(fontSize)
		}
		if props.IconAfter != nil {
			ui.Icon(c.Context, props.IconAfter).FontSize(fontSize + 2)
		}
	})
	return e
}

// IconButton creates a button showing only an icon. name names it for
// assistive technology and shows as its tooltip.
func IconButton(c *Context, s *ui.SVG, name string, p ...ButtonProps) ui.Element {
	props := firstButtonProps(p)
	props.Icon = s
	props.Tooltip = firstNonEmpty(props.Tooltip, name)
	props.Label = firstNonEmpty(props.Label, name)
	height, _, _, _ := buttonMetrics(props.Size)
	e := Button(c, "", props)
	return e.Padding(0, 0).Width(height)
}

// CompoundButton creates a button of a title over a description.
func CompoundButton(c *Context, title, description string, p ...ButtonProps) ui.Element {
	props := firstButtonProps(p)
	t := c.Theme
	height, padX, _, _ := buttonMetrics(props.Size)
	if height < 56 {
		height = 56
	}
	e := ui.ButtonBase(c.Context)
	hovered, pressed := e.Hovered(), e.Pressed()
	bg, fg, stroke := buttonColors(t, props, hovered, pressed)
	e = e.Height(height).Padding(0, padX).Gap(8).Radius(t.R.Medium).
		TextColor(fg).Disabled(props.Disabled).DimDisabled(false)
	if bg != ui.Transparent {
		e = e.Background(bg)
	}
	if stroke != ui.Transparent {
		e = e.Border(1, stroke)
	}
	if props.Block {
		e = e.FillWidth()
	}
	if props.Tooltip != "" {
		e = e.Tooltip(props.Tooltip)
	}
	if props.OnClick != nil {
		e = e.OnClick(props.OnClick)
	}
	e.Children(func() {
		if props.Icon != nil {
			ui.Icon(c.Context, props.Icon).FontSize(20)
		}
		ui.Column(c.Context).Gap(0).AlignItems(ui.Start).Children(func() {
			t.T.Body1Strong.Apply(ui.Text(c.Context, title)).SingleLine()
			dd := t.T.Caption1.Apply(ui.Text(c.Context, description)).SingleLine()
			if props.Disabled {
				dd.TextColor(t.C.NeutralForegroundDisabled)
			} else {
				dd.TextColor(t.C.NeutralForeground3)
			}
		})
	})
	return e
}

// ToggleButton creates a button that stays pressed, as a formatting
// toggle of a toolbar.
func ToggleButton(c *Context, pressed *bool, label string, p ...ButtonProps) ui.Element {
	props := firstButtonProps(p)
	if props.Appearance == AppearanceSecondary {
		props.Appearance = AppearanceSubtle
	}
	e := Button(c, label, props)
	if *pressed {
		e.Background(c.Theme.C.NeutralBackground3).Border(1, c.Theme.C.NeutralStroke1)
	}
	e.Checked(*pressed)
	if e.Clicked() {
		*pressed = !*pressed
	}
	return e
}

func firstButtonProps(p []ButtonProps) ButtonProps {
	if len(p) > 0 {
		return p[0]
	}
	return ButtonProps{}
}

func firstNonEmpty(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

func buttonMetrics(size ControlSize) (height, padX, gap, fontSize float32) {
	switch size {
	case SizeSmall:
		return 24, 8, 4, 12
	case SizeLarge:
		return 40, 16, 8, 16
	}
	return 32, 12, 6, 14
}

func buttonColors(t *Theme, p ButtonProps, hovered, pressed bool) (bg, fg, stroke ui.Color) {
	c := t.C
	switch p.Appearance {
	case AppearancePrimary:
		bg, fg = c.BrandBackground, c.BrandText
		if p.Danger {
			bg = c.DangerBorder
		}
		if hovered {
			if p.Danger {
				bg = c.DangerForeground
			} else {
				bg = c.BrandBackgroundHover
			}
		}
		if pressed {
			if p.Danger {
				bg = c.DangerForeground
			} else {
				bg = c.BrandBackgroundPress
			}
		}
		if p.Disabled {
			bg, fg = c.NeutralBackground5, c.NeutralForegroundDisabled
		}
		return bg, fg, ui.Transparent
	case AppearanceOutline:
		fg, stroke = c.NeutralForeground1, c.NeutralStroke1
		if p.Danger {
			fg, stroke = c.DangerForeground, c.DangerBorder
		}
		if hovered {
			bg = c.NeutralBackground2
			if p.Danger {
				bg = c.DangerBackground
			}
		}
		if pressed {
			bg = c.NeutralBackground4
			if p.Danger {
				bg = c.DangerBackground
			}
		}
	case AppearanceSubtle:
		fg = c.NeutralForeground1
		if p.Danger {
			fg = c.DangerForeground
		}
		if hovered {
			bg = c.NeutralBackground3
		}
		if pressed {
			bg = c.NeutralBackground5
		}
	case AppearanceTransparent:
		fg = c.BrandForeground1
		if p.Danger {
			fg = c.DangerForeground
		}
		if hovered && !p.Danger {
			fg = c.BrandForeground2
		}
	default:
		bg, fg, stroke = c.NeutralBackground1, c.NeutralForeground1, c.NeutralStroke1
		if p.Danger {
			fg, stroke = c.DangerForeground, c.DangerBorder
		}
		if hovered {
			bg = c.NeutralBackground3
			if p.Danger {
				bg = c.DangerBackground
			}
		}
		if pressed {
			bg = c.NeutralBackground5
			if p.Danger {
				bg = c.DangerBackground
			}
		}
	}
	if p.Disabled {
		bg, fg = c.NeutralBackground1, c.NeutralForegroundDisabled
		stroke = c.NeutralStrokeDisabled
		if p.Appearance != AppearanceSubtle && p.Appearance != AppearanceTransparent {
			bg = c.NeutralBackground2
		}
	}
	return bg, fg, stroke
}
