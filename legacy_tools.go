package fui

import (
	"math"
	"strings"

	"github.com/egoist/mygo/ui"
)

// Person is a person of a PeoplePicker: the name and the email it shows
// and filters on, and an optional picture for the avatar.
type Person struct {
	Name   string
	Email  string
	Avatar *ui.Bitmap
}

// PeoplePickerProps change how a people picker looks or reads. The zero
// value is an enabled picker with no placeholder and no label.
type PeoplePickerProps struct {
	// Placeholder is the hint in the empty field.
	Placeholder string
	// Label names the field for assistive technology.
	Label string
}

// PeoplePicker creates a Fluent people picker: a field at least 32 DIPs
// high, which grows as it holds a 28 DIP chip for each person in selected
// beside a text input. Typing filters directory, ignoring case, and opens
// a popup of personas 32 DIPs high; Up and Down highlight one, Enter or a
// click adds the highlighted person once and clears the input, Backspace
// in an empty input removes the last person, and a chip's dismiss button
// removes that one. A person already selected is not added again, and is
// not suggested.
func PeoplePicker(c *Context, selected *[]Person, directory []Person, p ...PeoplePickerProps) ui.Element {
	props := PeoplePickerProps{}
	if len(p) > 0 {
		props = p[0]
	}
	if selected == nil {
		selected = new([]Person)
	}
	t := c.Theme
	field := ui.Row(c.Context).MinHeight(32).Padding(4, 6).Gap(4).
		Radius(t.R.Medium).Wrap().AlignItems(ui.Center)
	if props.Label != "" {
		field.Role(ui.RoleGroup).Label(props.Label)
	}
	text := ui.Local(field, "text", func() string { return "" })
	open := ui.Local(field, "open", func() bool { return false })
	highlight := ui.Local(field, "highlight", func() int { return 0 })

	add := func(person Person) {
		if peopleChosen(*selected, person) {
			return
		}
		*selected = append(*selected, person)
	}
	var in ui.Element
	field.Children(func() {
		for i := range *selected {
			at, person := i, (*selected)[i]
			peopleChip(c, person, func() {
				if at < len(*selected) {
					*selected = append((*selected)[:at], (*selected)[at+1:]...)
				}
			})
		}
		// The key keeps the input, and the focus in it, when a chip joins
		// the field before it.
		in = ui.TextInputBase(c.Context.Key("people.picker.input"), text)
		in.Grow(1).Shrink(1).MinWidth(80)
		in.Placeholder(props.Placeholder).PlaceholderColor(t.C.NeutralForeground3)
		in.OnTextKey(func(k ui.TextKey) bool {
			matches := peopleMatches(directory, *selected, k.Text())
			switch {
			case k.Key == ui.KeyDown && len(matches) > 0:
				*highlight = min(*highlight+1, len(matches)-1)
				return true
			case k.Key == ui.KeyUp && len(matches) > 0:
				*highlight = max(*highlight-1, 0)
				return true
			case k.Key == ui.KeyBackspace && k.Text() == "" && len(*selected) > 0:
				*selected = (*selected)[:len(*selected)-1]
				return true
			}
			return false
		})
	})
	styleFieldBox(field, t, false, false, in.Focused())

	submitted := in.Submitted()
	matches := peopleMatches(directory, *selected, *text)
	if in.Changed() {
		*highlight = 0
	}
	*highlight = max(0, min(*highlight, len(matches)-1))
	if submitted && len(matches) > 0 {
		add(matches[*highlight])
		in.ReplaceText(0, math.MaxInt, "")
		*highlight = 0
		*open = false
	}
	if !submitted && in.Changed() && len(matches) > 0 {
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
			for i := range matches {
				at, person := i, matches[i]
				row := ui.ButtonBase(c.Context)
				row.Height(32).Padding(0, 8).Gap(8).Radius(t.R.Medium).AlignItems(ui.Center)
				if row.Hovered() || at == *highlight {
					row.Background(t.C.NeutralBackground3)
				}
				if row.Clicked() {
					add(person)
					in.ReplaceText(0, math.MaxInt, "")
					*highlight = 0
					*open = false
				}
				row.Children(func() {
					persona := Persona(c, person.Name, "", PersonaProps{Image: person.Avatar, Size: 24})
					persona.Grow(1)
					if person.Email != "" {
						Caption1(c, person.Email).TextColor(t.C.NeutralForeground3).SingleLine()
					}
				})
			}
		})
	})
	return field
}

// peopleChip draws one chosen person as a Fluent chip 28 DIPs high: their
// avatar, their name and the button dismissing them.
func peopleChip(c *Context, person Person, onDismiss func()) ui.Element {
	t := c.Theme
	chip := ui.Row(c.Context).Height(28).Padding(0, 4).Gap(6).Radius(t.R.Medium).
		Background(t.C.NeutralBackground3).AlignItems(ui.Center).Shrink(0)
	chip.Children(func() {
		Avatar(c, person.Name, AvatarProps{Image: person.Avatar, Size: 24})
		Caption1(c, person.Name).TextColor(t.C.NeutralForeground1).SingleLine()
		smallIconButton(c, "Dismiss "+person.Name, Dismiss, 16, t.C.NeutralBackground5, onDismiss)
	})
	return chip
}

// peopleMatches returns the people of directory whose name or email holds
// text, ignoring case, and who are not chosen yet.
func peopleMatches(directory, chosen []Person, text string) []Person {
	q := strings.ToLower(strings.TrimSpace(text))
	if q == "" {
		return nil
	}
	var out []Person
	for _, person := range directory {
		if peopleChosen(chosen, person) {
			continue
		}
		if strings.Contains(strings.ToLower(person.Name), q) ||
			strings.Contains(strings.ToLower(person.Email), q) {
			out = append(out, person)
		}
	}
	return out
}

// peopleChosen reports whether chosen already holds person.
func peopleChosen(chosen []Person, person Person) bool {
	for _, p := range chosen {
		if p.Name == person.Name && p.Email == person.Email {
			return true
		}
	}
	return false
}

// Keytip is one badge of Keytips: the key it shows, the element it points
// at, and the label naming that element to assistive technology.
type Keytip struct {
	Key string
	// Target is the element the badge is attached to. A tip without one
	// is skipped.
	Target ui.Element
	// Label names the target, as the badge's description.
	Label string
}

// Keytips draws the v8 keytip overlay: while *active is true, a 20 DIP key
// badge on each target's top left, a click on it or Escape setting *active
// to false. A badge reads as its key and describes its target by Label.
// It returns the first badge, and renders nothing while *active is false
// or tips is empty.
func Keytips(c *Context, active *bool, tips []Keytip) ui.Element {
	if active == nil || !*active || len(tips) == 0 {
		return ui.Element{}
	}
	t := c.Theme
	var first ui.Element
	ui.Overlay(c.Context, func() {
		for i := range tips {
			tip := tips[i]
			if tip.Target.ID() == 0 {
				continue
			}
			badge := ui.ButtonBase(c.Context)
			badge.Height(20).Padding(0, 6).Radius(t.R.Small).
				AlignItems(ui.Center).Justify(ui.Center)
			badge.Background(t.C.NeutralBackgroundInvert).TextColor(t.C.NeutralBackground1)
			badge.Label(firstNonEmpty(tip.Key, "Keytip"))
			if tip.Label != "" {
				badge.Description(tip.Label)
			}
			badge.AttachTo(tip.Target, ui.AnchorTopLeft, ui.AnchorBottomLeft).Margin(0, 0, 2, 0)
			if badge.Clicked() {
				*active = false
			}
			badge.Children(func() {
				styledText(c, t.T.Caption1, tip.Key, t.C.NeutralBackground1).
					FontWeight(WeightSemibold)
			})
			if first.ID() == 0 {
				first = badge
			}
		}
	})
	// The overlays get the keys the focus leaves, wherever it is, so that
	// Escape closes the tips without a key router of our own.
	if first.ID() != 0 && first.OverlayShortcut(0, ui.KeyEscape) {
		*active = false
	}
	return first
}

// MarqueeState is what a marquee selection holds: Selected is the set of
// 0-based indexes of the items selected, and Start and End are the drag
// rectangle's corners in the host's own DIPs.
type MarqueeState struct {
	Selected   map[int]bool
	Start, End ui.Point
}

// MarqueeSelectionProps change how a marquee selection looks. The zero
// value is 120 DIPs wide and 40 DIPs high, named by no label.
type MarqueeSelectionProps struct {
	// CellHeight is the height of a cell, 40 when zero.
	CellHeight float32
	// CellWidth is the width of a cell, 120 when zero.
	CellWidth float32
	// Label names the grid for assistive technology.
	Label string
}

// MarqueeSelection lays items in a row that wraps at CellWidth, each in a
// cell of CellWidth by CellHeight with a hover face, and lets the pointer
// press, drag and release across them to select every cell the rectangle
// covers, replacing the selection as it is let go: a press that does not
// move selects the cell it is in, as a click does. A selected cell shows
// BrandBackground2 with a 1 DIP BrandStroke1 border. The indexes in
// Selected are 0-based positions in items, and the rectangle follows the
// pointer in the host's DrawOver.
//
// The drag is read from the host's HandleInput, which takes every press
// and move over the cells, so the drag rectangle is real; the cells are
// built as faces and take no clicks of their own, the host's rectangle
// deciding what is selected. A nil state renders nothing.
func MarqueeSelection(c *Context, s *MarqueeState, items []func(), p ...MarqueeSelectionProps) ui.Element {
	if s == nil {
		return ui.Element{}
	}
	props := MarqueeSelectionProps{}
	if len(p) > 0 {
		props = p[0]
	}
	cellW, cellH := props.CellWidth, props.CellHeight
	if cellW <= 0 {
		cellW = 120
	}
	if cellH <= 0 {
		cellH = 40
	}
	if s.Selected == nil {
		s.Selected = map[int]bool{}
	}
	t := c.Theme
	host := ui.Box(c.Context).FillWidth().Role(ui.RoleGroup)
	if props.Label != "" {
		host.Label(props.Label)
	}
	dragging := ui.Local(host, "marquee.dragging", func() bool { return false })
	pending := ui.Local(host, "marquee.pending", func() bool { return false })

	host.HandleInput(func(ev ui.InputEvent) bool {
		switch ev.Kind {
		case ui.InputPointerDown:
			if ev.Button != 0 {
				return false
			}
			*dragging = true
			s.Start, s.End = ui.Point{X: ev.X, Y: ev.Y}, ui.Point{X: ev.X, Y: ev.Y}
			return true
		case ui.InputPointerMove:
			if !*dragging || ev.Button != 0 {
				return false
			}
			s.End = ui.Point{X: ev.X, Y: ev.Y}
			return true
		case ui.InputPointerUp:
			if !*dragging {
				return false
			}
			*dragging = false
			s.End = ui.Point{X: ev.X, Y: ev.Y}
			*pending = !ev.Canceled
			return true
		}
		return false
	})

	var cells []ui.Element
	host.Children(func() {
		row := ui.Row(c.Context).FillWidth().Wrap().Gap(8).AlignItems(ui.Start)
		row.Children(func() {
			for i := range items {
				cell := ui.ButtonBase(c.Context)
				cell.Size(cellW, cellH).Padding(8).Radius(t.R.Medium).
					AlignItems(ui.Center).Justify(ui.Start)
				cell.Children(items[i])
				cells = append(cells, cell)
			}
		})
	})
	// The cells keep their place in the window from the frame before, so
	// the rectangle is measured against those boxes, before their faces
	// are styled.
	if *pending {
		*pending = false
		marqueeSelect(s, cells, host.Bounds())
	}
	for i, cell := range cells {
		switch {
		case s.Selected[i]:
			cell.Background(t.C.BrandBackground2).Border(1, t.C.BrandStroke1)
		case cell.Hovered():
			cell.Background(t.C.NeutralBackground3)
		}
	}
	host.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if !*dragging {
			return
		}
		rect := marqueeRect(r.X, r.Y, s)
		fill := t.C.BrandBackground
		fill.A = 51
		p.Fill(rect, fill, 0)
		p.Stroke(rect, t.C.BrandStroke1, 0, 1)
	})
	return host
}

// marqueeSelect replaces s.Selected with the cells the rectangle between
// s.Start and s.End covers, whose boxes are in the window as host.
func marqueeSelect(s *MarqueeState, cells []ui.Element, host ui.Rect) {
	rect := marqueeRect(host.X, host.Y, s)
	for i := range s.Selected {
		delete(s.Selected, i)
	}
	for i, cell := range cells {
		b := cell.Bounds()
		if b.W <= 0 || b.H <= 0 {
			continue
		}
		if rect.X < b.X+b.W && b.X < rect.X+rect.W &&
			rect.Y < b.Y+b.H && b.Y < rect.Y+rect.H {
			s.Selected[i] = true
		}
	}
}

// marqueeRect returns the rectangle between the state's corners, which are
// in the host's DIPs, moved to the window point ox, oy.
func marqueeRect(ox, oy float32, s *MarqueeState) ui.Rect {
	x, w := s.Start.X, s.End.X-s.Start.X
	if w < 0 {
		x, w = x+w, -w
	}
	y, h := s.Start.Y, s.End.Y-s.Start.Y
	if h < 0 {
		y, h = y+h, -h
	}
	return ui.Rect{X: ox + x, Y: oy + y, W: w, H: h}
}

// OverflowSet lays out up to max items in a row and folds the rest behind
// a More options button, a 32 DIP Fluent menu button opening a menu of
// extra: the caller names there the items that do not fit, and any extra
// command that never shows inline, since an item is an element and not a
// label. It is the v8 overflow set, the same behaviour as the toolbar
// overflow this library folds with a menu.
func OverflowSet(c *Context, max int, items []func(), extra []MenuItem) ui.Element {
	if max < 0 {
		max = 0
	}
	row := ui.Row(c.Context).Gap(8).AlignItems(ui.Center).Role(ui.RoleGroup)
	row.Children(func() {
		for i, item := range items {
			if i >= max {
				break
			}
			if item != nil {
				item()
			}
		}
		if len(items) > max || len(extra) > 0 {
			overflowMenuButton(c, extra)
		}
	})
	return row
}

// overflowMenuButton draws the icon button of an overflow set, which opens
// a Fluent menu of items.
func overflowMenuButton(c *Context, items []MenuItem) ui.Element {
	t := c.Theme
	box := ui.Box(c.Context).Shrink(0)
	open := ui.Local(box, menuOpenKey, func() bool { return false })
	box.Children(func() {
		m := ui.MenuBase(c.Context, open)
		trigger := m.Trigger
		bg, fg, stroke := buttonColors(t, ButtonProps{Appearance: AppearanceSubtle},
			trigger.Hovered(), trigger.Pressed())
		trigger.Size(32, 32).Padding(0).Radius(t.R.Medium).
			AlignItems(ui.Center).Justify(ui.Center).Label("More options")
		if bg != ui.Transparent {
			trigger.Background(bg)
		}
		if stroke != ui.Transparent {
			trigger.Border(1, stroke)
		}
		trigger.Children(func() {
			ui.Icon(c.Context, More).FontSize(16).TextColor(fg)
		})
		m.Popup(menuPopup(c, m, items))
	})
	return box
}

// ResizeGroup shows wide while the window's content is at least threshold
// DIPs wide, and narrow otherwise: the v8 resize group, simplified to the
// window's width, which the context reports while building, rather than to
// the group's own measured width. A threshold of zero or less always shows
// wide.
func ResizeGroup(c *Context, threshold float32, wide, narrow func()) ui.Element {
	box := ui.Box(c.Context).FillWidth()
	width, _ := c.Size()
	box.Children(func() {
		if width >= threshold {
			if wide != nil {
				wide()
			}
			return
		}
		if narrow != nil {
			narrow()
		}
	})
	return box
}

// Breakpoint is the responsive breakpoint of the window's width.
type Breakpoint int

const (
	// BreakpointSmall is a window narrower than 640 DIPs, the zero value.
	BreakpointSmall Breakpoint = iota
	// BreakpointMedium is a window from 640 DIPs wide.
	BreakpointMedium
	// BreakpointLarge is a window from 1008 DIPs wide.
	BreakpointLarge
	// BreakpointXLarge is a window from 1366 DIPs wide.
	BreakpointXLarge
)

// ResponsiveMode returns the v8 breakpoint of the window's content width:
// small under 640 DIPs, medium under 1008, large under 1366, and xlarge at
// or above.
func ResponsiveMode(c *Context) Breakpoint {
	width, _ := c.Size()
	switch {
	case width < 640:
		return BreakpointSmall
	case width < 1008:
		return BreakpointMedium
	case width < 1366:
		return BreakpointLarge
	}
	return BreakpointXLarge
}

// StickyProps change how a sticky region looks. The zero value is 240 DIPs
// high.
type StickyProps struct {
	// Height is the height of the region, 240 when zero.
	Height float32
}

// stickyHeaderHeight is the height of a sticky region's header, in DIPs.
const stickyHeaderHeight = float32(40)

// Sticky creates a Fluent sticky region: header pinned at the top of a box
// Height DIPs high, and body scrolling under it in a ui.Scroll whose top
// padding keeps the first row clear of the header. The header sits on
// NeutralBackground1 with a 1 DIP NeutralStroke2 line under it.
func Sticky(c *Context, header, body func(), p ...StickyProps) ui.Element {
	props := StickyProps{}
	if len(p) > 0 {
		props = p[0]
	}
	height := props.Height
	if height <= 0 {
		height = 240
	}
	t := c.Theme
	box := ui.Box(c.Context).FillWidth().Height(height).Clip()
	box.Children(func() {
		scroll := ui.Scroll(c.Context).Fill()
		scroll.Children(func() {
			column := ui.Column(c.Context).FillWidth().
				Padding(stickyHeaderHeight+8, 12, 12, 12)
			if body != nil {
				column.Children(body)
			}
		})
		head := ui.Box(c.Context).Absolute().Left(0).Top(0).Right(0).Height(stickyHeaderHeight)
		head.Background(t.C.NeutralBackground1).
			BorderWidth(0, 0, 1, 0).BorderColor(t.C.NeutralStroke2).
			AlignItems(ui.Center).Padding(0, 12)
		if header != nil {
			head.Children(header)
		}
	})
	return box
}

// GenerateTheme derives a light Fluent theme from a brand color, as the v8
// ThemeGenerator does: BrandBackground becomes brand, BrandBackgroundHover
// and BrandBackgroundPress mix it 15 and 30 percent toward black,
// BrandBackground2 mixes it 85 percent with white, and the toolkit theme's
// Accent and its states and Focus take the brand. Every other token is the
// light theme's. A transparent brand keeps the light theme's brand.
func GenerateTheme(brand ui.Color) *Theme {
	t := Light()
	if brand.A == 0 {
		return t
	}
	black, white := ui.RGB(0, 0, 0), ui.RGB(255, 255, 255)
	hover := brand.Mix(black, 0.15)
	pressed := brand.Mix(black, 0.30)
	t.C.BrandBackground = brand
	t.C.BrandBackgroundHover = hover
	t.C.BrandBackgroundPress = pressed
	t.C.BrandBackground2 = brand.Mix(white, 0.85)
	t.UI.Accent = brand
	t.UI.AccentHover = hover
	t.UI.AccentPressed = pressed
	t.UI.Focus = brand
	return t
}
