package fui

import "github.com/egoist/mygo/ui"

// ComboBox is the reference PySide6-FluentUI-QML project's name for Select,
// the Fluent list box of strings, which it wraps.
func ComboBox(c *Context, selected *string, options []string, p ...SelectProps) ui.Element {
	return Select(c, selected, options, p...)
}

// SpinBox is the reference project's name for SpinButton, the number field
// stepped by its buttons or by typing, which it wraps.
func SpinBox(c *Context, value *float64, lo, hi float64, p ...SpinButtonProps) ui.Element {
	return SpinButton(c, value, lo, hi, p...)
}

// RatingControl is the reference project's name for Rating, the row of
// stars, which it wraps.
func RatingControl(c *Context, value *int, max int, p ...RatingProps) ui.Element {
	return Rating(c, value, max, p...)
}

// ToggleSwitch is the reference project's name for Switch, which it wraps.
func ToggleSwitch(c *Context, on *bool, label string, p ...SwitchProps) ui.Element {
	return Switch(c, on, label, p...)
}

// RadioButtons is the reference project's name for RadioGroup, the group of
// radio buttons choosing one value, which it wraps.
func RadioButtons[T comparable](c *Context, selected *T, options []RadioOption[T], p ...RadioGroupProps) ui.Element {
	return RadioGroup(c, selected, options, p...)
}

// RadioProps change how a single radio button looks. The zero value is
// enabled.
type RadioProps struct{ Disabled bool }

// RadioButton is the reference project's name for one Fluent radio button: a
// row choosing value into selected when clicked, with a label to its right,
// drawn as RadioGroup draws each of its options.
func RadioButton[T comparable](c *Context, selected *T, value T, label string, p ...RadioProps) ui.Element {
	props := firstProp(p)
	return radioOption(c, c.Theme, selected, RadioOption[T]{Value: value, Label: label}, props.Disabled)
}

// BreadcrumbBar is the reference project's name for the path of links
// above a page, which Breadcrumb draws.
func BreadcrumbBar(c *Context, items []string, chosen *int, p ...BreadcrumbProps) ui.Element {
	return Breadcrumb(c, items, chosen, p...)
}
