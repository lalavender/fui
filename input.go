package fui

import (
	"github.com/egoist/mygo/ui"
)

// MessageLevel is the tone of a field message or a message bar.
type MessageLevel int

const (
	MessageInfo MessageLevel = iota
	MessageSuccess
	MessageWarning
	MessageError
)

// FieldProps are the caption, hint and message around a control. The zero
// value shows only the label.
type FieldProps struct {
	Required bool
	Hint     string
	Message  string
	Level    MessageLevel
}

// Field places label above the control that control builds, with a hint
// or a message below it. The label names the control for assistive
// technology, and a click on it focuses the control.
func Field(c *Context, label string, control func() ui.Element, p ...FieldProps) ui.Element {
	props := FieldProps{}
	if len(p) > 0 {
		props = p[0]
	}
	t := c.Theme
	col := ui.Column(c.Context).Gap(4)
	col.Children(func() {
		var labelEl ui.Element
		ui.Row(c.Context).Gap(2).Children(func() {
			labelEl = Label(c, label)
			if props.Required {
				req := ui.Text(c.Context, "*").FontSize(t.T.Body1.Size)
				req.TextColor(t.C.DangerForeground)
			}
		})
		ctrl := control()
		if ctrl.ID() != 0 && labelEl.ID() != 0 {
			ctrl.LabelledBy(labelEl)
		}
		if props.Message != "" {
			messageRow(c, props.Level, props.Message)
		} else if props.Hint != "" {
			hint := t.T.Caption1.Apply(ui.Text(c.Context, props.Hint))
			hint.TextColor(t.C.NeutralForeground3)
		}
	})
	return col
}

func messageRow(c *Context, level MessageLevel, msg string) {
	t := c.Theme
	fg, icon := messageTone(t, level)
	row := ui.Row(c.Context).Gap(4).TextColor(fg)
	row.Children(func() {
		ui.Icon(c.Context, icon).FontSize(14)
		t.T.Caption1.Apply(ui.Text(c.Context, msg))
	})
}

func messageTone(t *Theme, level MessageLevel) (ui.Color, *ui.SVG) {
	switch level {
	case MessageError:
		return t.C.DangerForeground, ErrorCircle
	case MessageWarning:
		return t.C.WarningForeground, Warning
	case MessageSuccess:
		return t.C.SuccessForeground, CheckCircle
	}
	return t.C.InfoForeground, Info
}

// InputProps change how a text field looks or acts. The zero value is an
// empty medium field.
type InputProps struct {
	Placeholder string
	Before      *ui.SVG
	After       *ui.SVG
	Invalid     bool
	ReadOnly    bool
	Disabled    bool
	Size        ControlSize
	OnChanged   func(string)
}

// Input creates a single-line text field editing value.
func Input(c *Context, value *string, p ...InputProps) ui.Element {
	props := InputProps{}
	if len(p) > 0 {
		props = p[0]
	}
	t := c.Theme
	height, padX, _, _ := buttonMetrics(props.Size)

	box := ui.Row(c.Context).Height(height).Padding(0, padX).Gap(6)
	box.Radius(t.R.Medium)
	box.Children(func() {
		if props.Before != nil {
			ui.Icon(c.Context, props.Before).FontSize(16)
		}
		in := ui.TextInputBase(c.Context, value)
		in.Grow(1).Shrink(1).Placeholder(props.Placeholder).
			PlaceholderColor(t.C.NeutralForeground3)
		if props.ReadOnly {
			in.ReadOnly(true)
		}
		if props.Invalid {
			in.Invalid(true)
		}
		if props.Disabled {
			in.Disabled(true)
		}
		if props.OnChanged != nil && in.Changed() {
			props.OnChanged(*value)
		}
		if props.After != nil {
			ui.Icon(c.Context, props.After).FontSize(16)
		}
		styleFieldBox(box, t, props.Invalid, props.Disabled, in.Focused())
	})
	return box
}

// Textarea creates a multi-line text field editing value.
func Textarea(c *Context, value *string, p ...InputProps) ui.Element {
	props := InputProps{}
	if len(p) > 0 {
		props = p[0]
	}
	t := c.Theme
	box := ui.Box(c.Context).Padding(6, 10).MinHeight(64)
	box.Radius(t.R.Medium)
	box.Children(func() {
		in := ui.TextAreaBase(c.Context, value)
		in.Grow(1)
		in.Placeholder(props.Placeholder).PlaceholderColor(t.C.NeutralForeground3)
		if props.ReadOnly {
			in.ReadOnly(true)
		}
		if props.Invalid {
			in.Invalid(true)
		}
		if props.Disabled {
			in.Disabled(true)
		}
		if props.OnChanged != nil && in.Changed() {
			props.OnChanged(*value)
		}
		styleFieldBox(box, t, props.Invalid, props.Disabled, in.Focused())
	})
	return box
}

func styleFieldBox(box ui.Element, t *Theme, invalid, disabled, focused bool) {
	bg, stroke := t.C.NeutralBackground1, t.C.NeutralStroke1
	if box.Hovered() {
		stroke = t.C.NeutralStrokeAccessib
	}
	if invalid {
		stroke = t.C.DangerBorder
	}
	if disabled {
		bg, stroke = t.C.NeutralBackground3, t.C.NeutralStrokeDisabled
		box.TextColor(t.C.NeutralForegroundDisabled)
	}
	box.Background(bg).BorderColor(stroke).BorderStyle(ui.BorderSolid)
	if focused && !disabled {
		box.BorderColor(t.C.BrandStroke1)
		if invalid {
			box.BorderColor(t.C.DangerBorder)
		}
		box.BorderWidth(0, 0, 2, 0)
	} else {
		box.BorderWidth(1)
	}
}

// Divider is a hairline between groups of content, with an optional
// caption.
func Divider(c *Context, label ...string) ui.Element {
	t := c.Theme
	if len(label) > 0 && label[0] != "" {
		row := ui.Row(c.Context).Gap(10).AlignItems(ui.Center).PaddingY(2)
		row.Children(func() {
			t.T.Caption1.Apply(ui.Text(c.Context, label[0])).TextColor(t.C.NeutralForeground3)
			ui.Box(c.Context).Height(1).Grow(1).Background(t.C.NeutralStroke2)
		})
		return row
	}
	return ui.Box(c.Context).Height(1).FillWidth().Background(t.C.NeutralStroke2)
}
