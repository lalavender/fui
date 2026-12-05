package fui

import (
	"strings"

	"github.com/egoist/mygo/ui"
)

// SelectOption is one choice of a Dropdown: the value it sets, the label it
// shows, an optional second line under the label, and whether it can be
// chosen.
type SelectOption struct {
	Value     string
	Label     string
	Secondary string
	Disabled  bool
}

// SelectProps change how a select looks. The zero value is an enabled,
// valid, medium select that shows no placeholder.
type SelectProps struct {
	Placeholder string
	Disabled    bool
	Invalid     bool
	Size        ControlSize
}

// Select creates a Fluent list box choosing one of options into selected.
func Select(c *Context, selected *string, options []string, p ...SelectProps) ui.Element {
	opts := make([]SelectOption, len(options))
	for i, s := range options {
		opts[i] = SelectOption{Value: s, Label: s}
	}
	return Dropdown(c, selected, opts, p...)
}

// Dropdown creates a Fluent list box of options choosing one into selected,
// which the trigger shows and the popup checks. Options with a Secondary
// show it as a second line.
func Dropdown(c *Context, selected *string, options []SelectOption, p ...SelectProps) ui.Element {
	props := firstSelectProps(p)
	t := c.Theme
	height, padX, _, fontSize := buttonMetrics(props.Size)
	if selected == nil {
		selected = new(string)
	}

	sel := ui.SelectBase(c.Context, selected)
	trigger := sel.Trigger
	trigger.Height(height).Padding(0, padX).Gap(6).Radius(t.R.Medium).AlignItems(ui.Center)
	if props.Disabled {
		trigger.Disabled(true).DimDisabled(false)
	}
	trigger.Children(func() {
		label, ok := selectLabel(*selected, options)
		if !ok {
			label = props.Placeholder
		}
		txt := ui.Text(c.Context, label).SingleLine().Grow(1)
		txt = t.T.Body1.Apply(txt).FontSize(fontSize)
		if !ok && !props.Disabled {
			txt.TextColor(t.C.NeutralForeground3)
		}
		ui.Icon(c.Context, ChevronDown).FontSize(16)
	})
	styleFieldBox(trigger, t, props.Invalid, props.Disabled, trigger.Focused())

	sel.Popup(func(panel ui.Element) {
		panel.Margin(4, 0, 0, 0).Padding(4).Radius(t.R.Large).
			Background(t.C.NeutralBackground1).Border(1, t.C.NeutralStroke2).MaxHeight(256)
		t.Shadow(panel, 16)
		ui.Scroll(c.Context).Shrink(1).Children(func() {
			for _, opt := range options {
				item := sel.Item(opt.Value)
				item.Gap(8).Radius(t.R.Medium)
				if opt.Secondary == "" {
					item.Height(32).Padding(0, 8)
				} else {
					item.MinHeight(32).Padding(4, 8)
				}
				chosen := *selected == opt.Value
				if item.Hovered() || chosen {
					item.Background(t.C.NeutralBackground3)
				}
				if opt.Disabled {
					item.Disabled(true).DimDisabled(false)
				}
				item.Children(func() {
					col := ui.Column(c.Context).Gap(0).Grow(1).AlignItems(ui.Start)
					col.Children(func() {
						name := opt.Label
						if name == "" {
							name = opt.Value
						}
						label := ui.Text(c.Context, name).SingleLine()
						label = t.T.Body1.Apply(label)
						if opt.Disabled {
							label.TextColor(t.C.NeutralForegroundDisabled)
						}
						if opt.Secondary != "" {
							sec := ui.Text(c.Context, opt.Secondary).SingleLine()
							sec = t.T.Caption1.Apply(sec).TextColor(t.C.NeutralForeground3)
							if opt.Disabled {
								sec.TextColor(t.C.NeutralForegroundDisabled)
							}
						}
					})
					if chosen {
						ui.Icon(c.Context, Checkmark).FontSize(16).TextColor(t.C.BrandForeground1)
					}
				})
			}
		})
	})
	return trigger
}

func firstSelectProps(p []SelectProps) SelectProps {
	if len(p) > 0 {
		return p[0]
	}
	return SelectProps{}
}

// selectLabel returns the label of value, and whether the options hold it.
func selectLabel(value string, options []SelectOption) (string, bool) {
	if value == "" {
		return "", false
	}
	for _, o := range options {
		if o.Value == value {
			if o.Label != "" {
				return o.Label, true
			}
			return o.Value, true
		}
	}
	return value, true
}

// ComboboxProps change how a combobox looks. The zero value is an enabled,
// valid combobox showing no placeholder.
type ComboboxProps struct {
	Placeholder string
	Disabled    bool
	Invalid     bool
}

// Combobox creates a Fluent combobox: a field showing the typed text, whose
// popup lists the options it filters, choosing one into value as the user
// clicks it or presses Enter.
func Combobox(c *Context, value *string, options []string, p ...ComboboxProps) ui.Element {
	props := ComboboxProps{}
	if len(p) > 0 {
		props = p[0]
	}
	if value == nil {
		value = new(string)
	}
	t := c.Theme
	field := ui.Row(c.Context).Height(32).Padding(0, 12).Gap(6).Radius(t.R.Medium).AlignItems(ui.Center)
	// The field keeps the text being typed, which becomes value only when
	// an option is chosen; seen is the choice the text was last made from.
	text := ui.Local(field, "text", func() string { return *value })
	seen := ui.Local(field, "seen", func() string { return *value })
	var cb ui.ComboboxParts
	field.Children(func() {
		cb = ui.ComboboxBase(c.Context, text)
		in := cb.Input
		in.Grow(1).Shrink(1).AutoComplete(ui.AutoCompleteList)
		in.Placeholder(props.Placeholder).PlaceholderColor(t.C.NeutralForeground3)
		if props.Invalid {
			in.Invalid(true)
		}
		if props.Disabled {
			in.Disabled(true)
		}
	})
	in := cb.Input
	styleFieldBox(field, t, props.Invalid, props.Disabled, in.Focused())

	shown := options
	if cb.Filtering() {
		shown = comboboxMatches(options, *text)
	}
	cb.Popup(func(panel ui.Element) {
		panel.Margin(4, 0, 0, 0).Padding(4).Radius(t.R.Large).
			Background(t.C.NeutralBackground1).Border(1, t.C.NeutralStroke2).MaxHeight(256)
		t.Shadow(panel, 16)
		ui.Scroll(c.Context).Shrink(1).Children(func() {
			for _, opt := range shown {
				item := cb.Item(opt)
				item.Height(32).Padding(0, 8).Gap(8).Radius(t.R.Medium)
				if item.Highlighted() {
					item.Background(t.C.NeutralBackground3)
				}
				item.Children(func() {
					txt := ui.Text(c.Context, opt).SingleLine().Grow(1)
					t.T.Body1.Apply(txt)
					if *value == opt {
						ui.Icon(c.Context, Checkmark).FontSize(16).TextColor(t.C.BrandForeground1)
					}
				})
			}
		})
	})
	switch v, ok := cb.Chosen(); {
	case ok:
		*value, *text = v, v
	case !in.Focused() && !cb.Open() && *text != *value:
		// What was typed matched no choice.
		*text = *value
	case *value != *seen && !cb.Filtering():
		// A choice the app set while the field has the focus.
		*text = *value
	}
	*seen = *value
	return field
}

// comboboxMatches returns the options holding text, in their order.
func comboboxMatches(options []string, text string) []string {
	q := strings.ToLower(strings.TrimSpace(text))
	if q == "" {
		return options
	}
	var out []string
	for _, o := range options {
		if strings.Contains(strings.ToLower(o), q) {
			out = append(out, o)
		}
	}
	return out
}

// SearchBoxProps change how a search box looks. The zero value is an
// enabled search box showing no placeholder.
type SearchBoxProps struct {
	Placeholder string
	Disabled    bool
}

// SearchBox creates a Fluent search box editing query, with a magnifier
// before the text and a button clearing it while it holds any, as Escape
// does then.
func SearchBox(c *Context, query *string, p ...SearchBoxProps) ui.Element {
	props := SearchBoxProps{}
	if len(p) > 0 {
		props = p[0]
	}
	if query == nil {
		query = new(string)
	}
	t := c.Theme
	box := ui.Row(c.Context).Height(32).Padding(0, 12).Gap(6).Radius(t.R.Medium).AlignItems(ui.Center)
	var in ui.Element
	box.Children(func() {
		ui.Icon(c.Context, Search).FontSize(16)
		in = ui.TextInputBase(c.Context, query)
		in.Grow(1).Shrink(1).Placeholder(props.Placeholder).PlaceholderColor(t.C.NeutralForeground3)
		in.OnTextKey(func(k ui.TextKey) bool {
			if k.Key == ui.KeyEscape && k.Text() != "" {
				k.SetText("")
				return true
			}
			return false
		})
		if props.Disabled {
			in.Disabled(true)
		}
		if *query != "" && !props.Disabled {
			smallIconButton(c, "Clear", Dismiss, 16, t.C.NeutralBackground5, func() {
				*query = ""
			})
		}
	})
	styleFieldBox(box, t, false, props.Disabled, in.Focused())
	return box
}

// TagProps change how a tag looks. The zero value is a tag with no dismiss
// button.
type TagProps struct {
	Dismissible bool
	OnDismiss   func()
}

// Tag creates a Fluent tag showing text, with a button dismissing it when
// Dismissible.
func Tag(c *Context, text string, p ...TagProps) ui.Element {
	props := TagProps{}
	if len(p) > 0 {
		props = p[0]
	}
	t := c.Theme
	e := ui.Row(c.Context).Height(24).Padding(0, 6).Gap(4).Radius(t.R.Medium).
		Background(t.C.NeutralBackground3).AlignItems(ui.Center)
	e.Children(func() {
		txt := ui.Text(c.Context, text).SingleLine()
		t.T.Caption1.Apply(txt).TextColor(t.C.NeutralForeground1)
		if props.Dismissible {
			smallIconButton(c, "Dismiss "+text, Dismiss, 16, t.C.NeutralBackground5, props.OnDismiss)
		}
	})
	return e
}

// TagGroupProps change how a tag group looks. The zero value names no
// group.
type TagGroupProps struct {
	Label string
}

// TagGroup creates a row of tags wrapping at its width, named by Label for
// assistive technology.
func TagGroup(c *Context, tags []string, p ...TagGroupProps) ui.Element {
	props := TagGroupProps{}
	if len(p) > 0 {
		props = p[0]
	}
	group := ui.Row(c.Context).Gap(8).Wrap().AlignItems(ui.Center).Role(ui.RoleGroup)
	if props.Label != "" {
		group.Label(props.Label)
	}
	group.Children(func() {
		for _, tag := range tags {
			Tag(c, tag)
		}
	})
	return group
}

// smallIconButton creates an icon button of the given size, named for
// assistive technology: the clear and dismiss buttons beside a field.
func smallIconButton(c *Context, name string, icon *ui.SVG, size float32, hover ui.Color, onClick func()) ui.Element {
	b := ui.ButtonBase(c.Context)
	b.Size(size, size).Padding(0).Radius(c.Theme.R.Small).Label(name)
	if b.Hovered() {
		b.Background(hover)
	}
	if onClick != nil && b.Clicked() {
		onClick()
	}
	b.Children(func() { ui.Icon(c.Context, icon).FontSize(size * 0.8) })
	return b
}
