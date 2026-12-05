package fui

import (
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
)

// Keyboard draws a row of key caps, the affordance of a shortcut field.
var Keyboard = strokeIcon(`<rect x="2.5" y="5.5" width="15" height="9" rx="1.5"/><path d="M5 8.5h1.5M8.5 8.5h1.5M12 8.5h1.5M5.5 11.5h9"/>`)

// copyHint is how long CopyableText says that it copied.
const copyHint = 1200 * time.Millisecond

// TextButtonProps change how a text button looks. The zero value is an
// enabled button that shows its label and is named by it.
type TextButtonProps struct {
	// Disabled grays the button out and keeps the pointer and the keys off
	// it.
	Disabled bool
	// Label names the button for assistive technology, the visible label
	// when empty.
	Label string
}

// TextButton creates a Fluent text button: a label in the brand color with
// no face of its own at rest, which takes a brand tint under the pointer
// and a deeper one while pressed.
func TextButton(c *Context, label string, p ...TextButtonProps) ui.Element {
	props := firstProp(p)
	t := c.Theme
	e := ui.ButtonBase(c.Context)
	hovered, pressed := e.Hovered(), e.Pressed()
	fg, bg := t.C.BrandForeground1, ui.Transparent
	switch {
	case props.Disabled:
		fg = t.C.NeutralForegroundDisabled
	case pressed:
		bg = t.C.BrandBackground2Hover
	case hovered:
		bg = t.C.BrandBackground2
	}
	e.Height(32).Padding(0, 8).Gap(6).Radius(t.R.Medium).TextColor(fg).
		Disabled(props.Disabled).DimDisabled(false)
	if bg != ui.Transparent {
		e.Background(bg)
	}
	if name := firstNonEmpty(props.Label, label); name != "" {
		e.Label(name)
	}
	e.Children(func() {
		styledText(c, t.T.Body1Strong, label, fg).SingleLine()
	})
	return e
}

// FilledButton creates the reference's filled button, which is Button's
// primary face.
func FilledButton(c *Context, label string, p ...ButtonProps) ui.Element {
	props := firstButtonProps(p)
	props.Appearance = AppearancePrimary
	return Button(c, label, props)
}

// DropDownButton creates the reference's button that opens a menu of
// items, which is MenuButton with the menu's fixtures.
func DropDownButton(c *Context, label string, items []MenuItem, p ...MenuButtonProps) ui.Element {
	return MenuButton(c, label, items, p...)
}

// ImageButtonProps are the bitmaps of an image button: the one it shows at
// rest, under the pointer and while pressed. The zero value shows no
// bitmap at 28 DIPs.
type ImageButtonProps struct {
	// Normal is the bitmap at rest.
	Normal *ui.Bitmap
	// Hovered is the bitmap under the pointer, Normal when nil.
	Hovered *ui.Bitmap
	// Pressed is the bitmap while pressed, Hovered or Normal when nil.
	Pressed *ui.Bitmap
	// Size is the button's width and height, 28 when zero.
	Size float32
}

// ImageButton creates a button showing a bitmap, which swaps to the
// hovered one under the pointer and the pressed one while pressed, and
// takes name as its label for assistive technology.
func ImageButton(c *Context, name string, p ...ImageButtonProps) ui.Element {
	props := firstProp(p)
	t := c.Theme
	size := props.Size
	if size <= 0 {
		size = 28
	}
	e := ui.ButtonBase(c.Context)
	hovered, pressed := e.Hovered(), e.Pressed()
	e.Size(size, size).Padding(0).Radius(t.R.Medium).Label(name)
	switch {
	case pressed:
		e.Background(t.C.NeutralBackground5)
	case hovered:
		e.Background(t.C.NeutralBackground3)
	}
	img := props.Normal
	if hovered && props.Hovered != nil {
		img = props.Hovered
	}
	if pressed && props.Pressed != nil {
		img = props.Pressed
	}
	e.Children(func() {
		if img == nil {
			return
		}
		inner := max(size-8, 1)
		ui.Image(c.Context, img).Size(inner, inner).Fit(ui.Contain).Radius(t.R.Medium)
	})
	return e
}

// LoadingButtonProps change how a loading button looks. The zero value is
// a medium secondary button that is not loading.
type LoadingButtonProps struct {
	// Loading shows a spinner before the label and keeps the button from
	// being pressed until the work is done.
	Loading bool
	// Size is the button's size.
	Size ControlSize
	// Appearance is the face of the button.
	Appearance Appearance
}

// LoadingButton creates a button of label that shows a small spinner while
// Loading, as while it saves, and reports a press through Clicked only
// when it is not.
func LoadingButton(c *Context, label string, p ...LoadingButtonProps) ui.Element {
	props := firstProp(p)
	t := c.Theme
	height, padX, gap, fontSize := buttonMetrics(props.Size)
	e := ui.ButtonBase(c.Context)
	bp := ButtonProps{Appearance: props.Appearance, Size: props.Size, Disabled: props.Loading}
	bg, fg, stroke := buttonColors(t, bp, e.Hovered(), e.Pressed())
	e.Height(height).Padding(0, padX).Gap(gap).Radius(t.R.Medium).TextColor(fg).
		Disabled(props.Loading).DimDisabled(false)
	if bg != ui.Transparent {
		e.Background(bg)
	}
	if stroke != ui.Transparent {
		e.Border(1, stroke)
	}
	if label != "" {
		e.Label(label)
	}
	e.Children(func() {
		if props.Loading {
			Spinner(c, SpinnerProps{Size: 16})
		}
		if label != "" {
			txt := ui.Text(c.Context, label).SingleLine()
			txt = t.T.Body1Strong.Apply(txt).FontSize(fontSize).TextColor(fg)
		}
	})
	return e
}

// ProgressButtonProps change how a progress button looks. The zero value
// is a medium secondary button at no progress.
type ProgressButtonProps struct {
	// Progress fills the button from the left, from 0 to 1.
	Progress float64
	// Appearance is the face of the button the fill runs over.
	Appearance Appearance
}

// ProgressButton creates a button of label whose face fills from the left
// to Progress in the brand color, the label keeping its contrast as the
// fill passes under it.
func ProgressButton(c *Context, label string, p ...ProgressButtonProps) ui.Element {
	props := firstProp(p)
	t := c.Theme
	fill := float32(min(max(props.Progress, 0), 1))
	e := ui.ButtonBase(c.Context)
	bp := ButtonProps{Appearance: props.Appearance}
	bg, fg, stroke := buttonColors(t, bp, e.Hovered(), e.Pressed())
	bordered := stroke != ui.Transparent
	e.Height(32).Padding(0, 12).Gap(6).Radius(t.R.Medium).TextColor(fg)
	if bg != ui.Transparent {
		e.Background(bg)
	}
	if bordered {
		e.Border(1, stroke)
	}
	if label != "" {
		e.Label(label)
	}
	e.Children(func() {
		// The text takes the room the label needs, and the drawing below
		// paints it: once over the face, once over the fill.
		styledText(c, t.T.Body1Strong, label, ui.Transparent).SingleLine()
	})
	radius := t.R.Medium
	e.Draw(func(p *ui.Painter, r ui.Rect) {
		if label == "" {
			return
		}
		inner := r
		if bordered {
			inner = ui.Rect{X: r.X + 1, Y: r.Y + 1, W: max(r.W-2, 0), H: max(r.H-2, 0)}
		}
		width := inner.W * fill
		if width > 0 {
			p.FillRadii(ui.Rect{X: inner.X, Y: inner.Y, W: width, H: inner.H},
				[4]float32{max(radius-1, 0), 0, 0, max(radius-1, 0)}, t.C.BrandBackground)
		}
		span := ui.Span{Text: label, Weight: WeightSemibold, Color: fg}
		w, h := p.MeasureText(0, span)
		x, y := r.X+(r.W-w)/2, r.Y+(r.H-h)/2
		if fg != t.C.BrandText {
			if width > 0 {
				p.Clip(ui.Rect{X: r.X, Y: r.Y, W: width, H: r.H}, radius, func() {
					over := span
					over.Color = t.C.BrandText
					p.RichText(x, y, 0, over)
				})
			}
			if width < r.W {
				p.Clip(ui.Rect{X: r.X + width, Y: r.Y, W: r.W - width, H: r.H}, radius, func() {
					p.RichText(x, y, 0, span)
				})
			}
			return
		}
		p.RichText(x, y, 0, span)
	})
	return e
}

// CopyableText creates text with a button after it that copies it to the
// clipboard and says "Copied" for a moment.
func CopyableText(c *Context, text string, p ...TextButtonProps) ui.Element {
	props := firstProp(p)
	t := c.Theme
	row := ui.Row(c.Context).Gap(6).AlignItems(ui.Center)
	copiedAt := ui.Local(row, "copied", func() time.Time { return time.Time{} })
	showing := !copiedAt.IsZero() && c.Now().Sub(*copiedAt) < copyHint
	if showing {
		// A frame once it is over takes the word away.
		c.After(copyHint)
	}
	row.Children(func() {
		Body1(c, text)
		b := ui.ButtonBase(c.Context)
		b.Size(16, 16).Padding(0).Radius(t.R.Small).
			Label(firstNonEmpty(props.Label, "Copy")).Disabled(props.Disabled).
			DimDisabled(false)
		if b.Hovered() && !props.Disabled {
			b.Background(t.C.NeutralBackground5)
		}
		if !props.Disabled {
			b.Tooltip("Copy")
			if b.Clicked() {
				c.WriteClipboard(text)
				*copiedAt = c.Now()
				c.After(copyHint)
			}
		}
		b.Children(func() {
			ui.Icon(c.Context, Copy).FontSize(16)
		})
		if showing {
			ui.Row(c.Context).Gap(4).AlignItems(ui.Center).Children(func() {
				ui.Icon(c.Context, Checkmark).FontSize(12).TextColor(t.C.SuccessForeground)
				Caption1(c, "Copied").TextColor(t.C.SuccessForeground)
			})
		}
	})
	return row
}

// ShortcutPickerProps hold where a shortcut picker records. The zero value
// records into a value of its own.
type ShortcutPickerProps struct {
	// Value is the shortcut the picker shows and records, as
	// "Ctrl+Shift+P".
	Value *string
}

// ShortcutPicker creates a field showing Value, or "Record shortcut" while
// it holds none, which opens a dialog recording the next key chord into
// Value on Enter; Escape cancels.
func ShortcutPicker(c *Context, p ...ShortcutPickerProps) ui.Element {
	props := firstProp(p)
	t := c.Theme
	value := props.Value
	if value == nil {
		value = new(string)
	}
	field := ui.Row(c.Context).Height(32).Padding(0, 12).Gap(6).Radius(t.R.Medium).AlignItems(ui.Center)
	open := ui.Local(field, "open", func() bool { return false })
	pending := ui.Local(field, "pending", func() string { return "" })
	var trigger ui.Element
	field.Children(func() {
		trigger = ui.ButtonBase(c.Context)
		trigger.Height(32).Padding(0).Gap(6).Grow(1).Shrink(1).AlignItems(ui.Center).
			Justify(ui.Start).Role(ui.RolePopUpButton).Label("Shortcut").
			HasPopup(ui.PopupDialog).Expanded(*open)
		if trigger.Clicked() {
			*pending = ""
			*open = !*open
		}
		trigger.Children(func() {
			ui.Icon(c.Context, Keyboard).FontSize(16).TextColor(t.C.NeutralForeground3)
			if *value == "" {
				styledText(c, t.T.Body1, "Record shortcut", t.C.NeutralForeground3).SingleLine()
			} else {
				styledText(c, t.T.Body1, *value, t.C.NeutralForeground1).SingleLine()
			}
		})
	})
	styleFieldBox(field, t, false, false, trigger.Focused())

	Dialog(c, open, "Record shortcut", func() {
		ui.Column(c.Context).Gap(8).Children(func() {
			Caption1(c, "Press the keys to record, Enter to save, Escape to cancel.").
				TextColor(t.C.NeutralForeground3)
			keys := ui.Box(c.Context).FillWidth().Height(56).Radius(t.R.Medium).
				Background(t.C.NeutralBackground3).AlignItems(ui.Center).Justify(ui.Center).
				Focusable().AutoFocus().Label("Shortcut keys")
			keys.HandleInput(func(ev ui.InputEvent) bool {
				if ev.Kind != ui.InputKeyDown {
					return false
				}
				switch ev.Key {
				case ui.KeyEscape:
					*open = false
					return true
				case ui.KeyEnter:
					if *pending != "" {
						*value = *pending
					}
					*open = false
					return true
				}
				chord := chordName(ev.Mods, ev.Key)
				if chord == "" {
					return false
				}
				*pending = chord
				return true
			})
			keys.Children(func() {
				if *pending == "" {
					Body1(c, "Press a key combination").TextColor(t.C.NeutralForeground3)
					return
				}
				styledText(c, t.T.Body1Strong, *pending, t.C.NeutralForeground1)
			})
		})
	})
	return field
}

// chordName names the chord of a key pressed with mods as a shortcut is
// stored, as "Ctrl+Shift+P", or "" for a key that is no chord on its own.
func chordName(mods ui.Modifiers, key ui.Key) string {
	name := keyName(key)
	if name == "" {
		return ""
	}
	parts := make([]string, 0, 5)
	for _, m := range []struct {
		mod  ui.Modifiers
		name string
	}{{ui.Ctrl, "Ctrl"}, {ui.Alt, "Alt"}, {ui.Super, "Cmd"}, {ui.Shift, "Shift"}} {
		if mods&m.mod != 0 {
			parts = append(parts, m.name)
		}
	}
	return strings.Join(append(parts, name), "+")
}

// keyName names a key as a shortcut shows it, or "" for a modifier alone.
// The letters, the digits and F1 to F12 are runs of the key constants.
func keyName(k ui.Key) string {
	switch {
	case k >= ui.KeyA && k <= ui.KeyZ:
		return string(rune('A' + (k - ui.KeyA)))
	case k >= ui.Key0 && k <= ui.Key9:
		return string(rune('0' + (k - ui.Key0)))
	case k >= ui.KeyF1 && k <= ui.KeyF12:
		return "F" + strconv.Itoa(int(k-ui.KeyF1)+1)
	}
	switch k {
	case ui.KeySpace:
		return "Space"
	case ui.KeyTab:
		return "Tab"
	case ui.KeyBackspace:
		return "Backspace"
	case ui.KeyInsert:
		return "Insert"
	case ui.KeyDelete:
		return "Delete"
	case ui.KeyHome:
		return "Home"
	case ui.KeyEnd:
		return "End"
	case ui.KeyPageUp:
		return "PgUp"
	case ui.KeyPageDown:
		return "PgDown"
	case ui.KeyUp:
		return "Up"
	case ui.KeyDown:
		return "Down"
	case ui.KeyLeft:
		return "Left"
	case ui.KeyRight:
		return "Right"
	case ui.KeyMinus:
		return "-"
	case ui.KeyEqual:
		return "="
	case ui.KeyComma:
		return ","
	case ui.KeyPeriod:
		return "."
	case ui.KeySlash:
		return "/"
	case ui.KeySemicolon:
		return ";"
	case ui.KeyQuote:
		return "'"
	case ui.KeyBracketLeft:
		return "["
	case ui.KeyBracketRight:
		return "]"
	case ui.KeyBackslash:
		return "\\"
	case ui.KeyBackquote:
		return "`"
	}
	return ""
}

// PasswordBoxProps change how a password field looks. The zero value is an
// enabled field without a label.
type PasswordBoxProps struct {
	// Label names the field for assistive technology.
	Label string
	// Disabled grays the field out and keeps the keys off it.
	Disabled bool
}

// PasswordBox creates a Fluent password field editing value, with a button
// after the text showing it and hiding it again.
func PasswordBox(c *Context, value *string, p ...PasswordBoxProps) ui.Element {
	props := firstProp(p)
	t := c.Theme
	if value == nil {
		value = new(string)
	}
	field := ui.Row(c.Context).Height(32).Padding(0, 12).Gap(6).Radius(t.R.Medium).AlignItems(ui.Center)
	reveal := ui.Local(field, "reveal", func() bool { return false })
	var in ui.Element
	field.Children(func() {
		in = ui.TextInputBase(c.Context, value)
		in.Grow(1).Shrink(1)
		if props.Label != "" {
			in.Label(props.Label)
		}
		if !*reveal {
			in.Password()
		}
		if props.Disabled {
			in.Disabled(true)
		}
		name, icon := "Show password", Eye
		if *reveal {
			name, icon = "Hide password", EyeOff
		}
		toggle := smallIconButton(c, name, icon, 20, t.C.NeutralBackground5, func() {
			*reveal = !*reveal
		})
		toggle.Checked(*reveal).Disabled(props.Disabled).DimDisabled(false)
	})
	styleFieldBox(field, t, false, props.Disabled, in.Focused())
	return field
}

// AutoSuggestBoxProps change how an auto-suggest box looks or acts. The
// zero value is an empty field suggesting nothing.
type AutoSuggestBoxProps struct {
	// Placeholder shows in the field while its text is empty.
	Placeholder string
	// Items are the suggestions the field filters as its text changes.
	Items []string
	// OnCommit runs with the item chosen by Enter or a click, which also
	// becomes the value.
	OnCommit func(string)
}

// AutoSuggestBox creates a Fluent search field editing value, whose popup
// suggests the Items its text filters, the arrows moving among them and
// Enter choosing one into value.
func AutoSuggestBox(c *Context, value *string, p ...AutoSuggestBoxProps) ui.Element {
	props := firstProp(p)
	t := c.Theme
	if value == nil {
		value = new(string)
	}
	field := ui.Row(c.Context).Height(32).Padding(0, 12).Gap(6).Radius(t.R.Medium).AlignItems(ui.Center)
	// The field keeps what is typed, which becomes value when an item is
	// chosen; seen is the value the field last followed.
	text := ui.Local(field, "text", func() string { return *value })
	seen := ui.Local(field, "seen", func() string { return *value })
	var cb ui.ComboboxParts
	field.Children(func() {
		ui.Icon(c.Context, Search).FontSize(16).TextColor(t.C.NeutralForeground3)
		cb = ui.ComboboxBase(c.Context, text)
		in := cb.Input
		in.Grow(1).Shrink(1).AutoComplete(ui.AutoCompleteList)
		in.Placeholder(props.Placeholder).PlaceholderColor(t.C.NeutralForeground3)
	})
	in := cb.Input
	styleFieldBox(field, t, false, false, in.Focused())

	shown := props.Items
	if cb.Filtering() {
		shown = comboboxMatches(props.Items, *text)
	}
	cb.Popup(func(panel ui.Element) {
		panel.Margin(4, 0, 0, 0).Padding(4).Radius(t.R.Large).
			Background(t.C.NeutralBackground1).Border(1, t.C.NeutralStroke2).MaxHeight(256)
		t.Shadow(panel, 16)
		ui.Scroll(c.Context).Shrink(1).Children(func() {
			for _, item := range shown {
				row := cb.Item(item)
				row.Height(32).Padding(0, 8).Gap(8).Radius(t.R.Medium)
				if row.Highlighted() {
					row.Background(t.C.NeutralBackground3)
				}
				row.Children(func() {
					txt := ui.Text(c.Context, item).SingleLine().Grow(1)
					t.T.Body1.Apply(txt)
					if *value == item {
						ui.Icon(c.Context, Checkmark).FontSize(16).TextColor(t.C.BrandForeground1)
					}
				})
			}
		})
	})
	switch v, ok := cb.Chosen(); {
	case ok:
		*value, *text = v, v
		if props.OnCommit != nil {
			props.OnCommit(v)
		}
	case *value != *seen && !cb.Filtering():
		// A value the app set while the field had the focus.
		*text = *value
	}
	*seen = *value
	return field
}

// TextBox creates a Fluent text field editing value, which is Input.
func TextBox(c *Context, value *string, p ...InputProps) ui.Element {
	return Input(c, value, p...)
}

// MultilineTextBox creates a Fluent multi-line text field editing value,
// which is Textarea.
func MultilineTextBox(c *Context, value *string, p ...InputProps) ui.Element {
	return Textarea(c, value, p...)
}
