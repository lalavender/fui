package fui

import (
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/egoist/mygo/ui"
)

// AvatarProps change how an avatar looks. The zero value is a 32 DIP
// circle showing the initials of the name.
type AvatarProps struct {
	// Image fills the circle with a picture, in place of initials.
	Image *ui.Bitmap
	// Size is the diameter in DIPs, 0 for 32.
	Size float32
	// Color fills the circle in place of the tint of the name.
	Color ui.Color
}

// Avatar shows a person as a circle of their initials, or of their
// picture, named by name for assistive technology.
func Avatar(c *Context, name string, p ...AvatarProps) ui.Element {
	props := AvatarProps{}
	if len(p) > 0 {
		props = p[0]
	}
	t := c.Theme
	size := props.Size
	if size <= 0 {
		size = 32
	}
	bg, fg := avatarTint(t, name)
	if props.Color != ui.Transparent {
		bg, fg = props.Color, t.C.NeutralForegroundInvert
	}
	e := ui.Box(c.Context).Size(size, size).Radius(t.R.Circular).Clip()
	e.Background(bg).AlignItems(ui.Center).Justify(ui.Center).Label(name)
	e.Children(func() {
		if props.Image != nil {
			ui.Image(c.Context, props.Image).Size(size, size).Fit(ui.Cover)
			return
		}
		txt := t.T.Body1Strong.Apply(ui.Text(c.Context, avatarInitials(name)))
		txt.TextColor(fg).SingleLine()
	})
	return e
}

// avatarInitials returns the first letters of the first and last words of
// name, in capitals.
func avatarInitials(name string) string {
	words := strings.Fields(name)
	if len(words) == 0 {
		return ""
	}
	first := firstLetter(words[0])
	if len(words) == 1 {
		return first
	}
	return first + firstLetter(words[len(words)-1])
}

func firstLetter(s string) string {
	for _, r := range s {
		return string(unicode.ToUpper(r))
	}
	return ""
}

// avatarTint returns the face and the text of an avatar named name, from a
// small set of Fluent tints picked by the name alone, so that a person
// keeps their tint.
func avatarTint(t *Theme, name string) (face, text ui.Color) {
	tints := [5]struct{ face, text ui.Color }{
		{t.C.BrandBackground2, t.C.BrandForeground1},
		{t.C.SuccessBackground, t.C.SuccessForeground},
		{t.C.WarningBackground, t.C.WarningForeground},
		{t.C.DangerBackground, t.C.DangerForeground},
		{t.C.NeutralBackground5, t.C.NeutralForeground2},
	}
	var sum int
	for _, r := range name {
		sum += int(r)
	}
	pick := tints[sum%len(tints)]
	return pick.face, pick.text
}

// Presence is the availability of a person, as the dot of a persona.
type Presence int

const (
	// PresenceNone leaves the dot out.
	PresenceNone Presence = iota
	// PresenceOnline shows the dot in the success color.
	PresenceOnline
	// PresenceAway shows the dot in the warning color.
	PresenceAway
	// PresenceBusy shows the dot in the danger color.
	PresenceBusy
	// PresenceOffline shows the dot in the neutral color.
	PresenceOffline
)

// PersonaProps change how a persona looks. The zero value is a 40 DIP
// avatar with no presence dot.
type PersonaProps struct {
	// Image fills the avatar with a picture.
	Image *ui.Bitmap
	// Size is the diameter of the avatar in DIPs, 0 for 40.
	Size float32
	// Presence is the dot at the bottom right of the avatar.
	Presence Presence
}

// Persona shows a person as an avatar beside their name, and their
// secondary line under it, with a dot for their presence.
func Persona(c *Context, name, secondary string, p ...PersonaProps) ui.Element {
	props := PersonaProps{}
	if len(p) > 0 {
		props = p[0]
	}
	t := c.Theme
	size := props.Size
	if size <= 0 {
		size = 40
	}
	row := ui.Row(c.Context).Gap(8).AlignItems(ui.Center)
	row.Children(func() {
		holder := ui.Box(c.Context).Size(size, size)
		holder.Children(func() {
			Avatar(c, name, AvatarProps{Image: props.Image, Size: size})
			if props.Presence != PresenceNone {
				dot := ui.Box(c.Context).Absolute().End(0).Bottom(0).Size(10, 10)
				dot.Radius(t.R.Circular).Background(presenceColor(t, props.Presence)).
					Border(2, t.C.NeutralBackground1)
			}
		})
		col := ui.Column(c.Context).Gap(0).Justify(ui.Center)
		col.Children(func() {
			Body1Strong(c, name)
			if secondary != "" {
				Caption1(c, secondary).TextColor(t.C.NeutralForeground3)
			}
		})
	})
	return row
}

// presenceColor returns the color of a presence dot.
func presenceColor(t *Theme, p Presence) ui.Color {
	switch p {
	case PresenceOnline:
		return t.C.SuccessForeground
	case PresenceAway:
		return t.C.WarningForeground
	case PresenceBusy:
		return t.C.DangerForeground
	}
	return t.C.NeutralForeground3
}

// PresenceBadgeProps change how a presence badge looks. The zero value is
// 20 DIPs across.
type PresenceBadgeProps struct {
	// Size is its width and height, 20 when zero.
	Size float32
}

// PresenceBadge shows whether a person is online, away, busy or offline,
// as a circle with a symbol.
func PresenceBadge(c *Context, p Presence, props ...PresenceBadgeProps) ui.Element {
	if p == PresenceNone {
		return ui.Box(c.Context)
	}
	opts := PresenceBadgeProps{}
	if len(props) > 0 {
		opts = props[0]
	}
	t := c.Theme
	size := opts.Size
	if size <= 0 {
		size = 20
	}
	bg, icon, name := t.C.NeutralBackground3, (*ui.SVG)(nil), "Offline"
	switch p {
	case PresenceOnline:
		bg, icon, name = t.C.SuccessSolid, Checkmark, "Available"
	case PresenceAway:
		bg, icon, name = t.C.WarningSolid, Clock, "Away"
	case PresenceBusy:
		bg, icon, name = t.C.DangerSolid, Subtract, "Busy"
	}
	e := ui.Box(c.Context).Size(size, size).Shrink(0).Radius(t.R.Circular).
		Background(bg).Label(name)
	if p == PresenceOffline {
		e.Border(1, t.C.NeutralStroke1)
	}
	e.Children(func() {
		if icon != nil {
			ui.Icon(c.Context, icon).FontSize(size * 0.6).TextColor(t.C.BrandText)
		}
	})
	return e
}

// FacepileProps change how a facepile looks. The zero value shows four
// avatars and counts the rest.
type FacepileProps struct {
	// Max is the number of avatars shown before the rest are counted, 0
	// for 4.
	Max int
}

// Facepile shows a row of overlapping avatars, with the number of those
// left out in a circle at its end.
func Facepile(c *Context, names []string, p ...FacepileProps) ui.Element {
	props := FacepileProps{}
	if len(p) > 0 {
		props = p[0]
	}
	t := c.Theme
	max := props.Max
	if max <= 0 {
		max = 4
	}
	row := ui.Row(c.Context).AlignItems(ui.Center)
	row.Children(func() {
		for i, name := range names {
			if i == max {
				break
			}
			ring := facepileRing(c, t)
			if i > 0 {
				ring.MarginStart(-8)
			}
			ring.Children(func() {
				Avatar(c, name, AvatarProps{Size: 28})
			})
		}
		if rest := len(names) - max; rest > 0 {
			ring := facepileRing(c, t).MarginStart(-8)
			ring.Children(func() {
				badge := ui.Box(c.Context).Size(28, 28).Radius(t.R.Circular)
				badge.Background(t.C.NeutralBackground3).
					AlignItems(ui.Center).Justify(ui.Center)
				badge.Children(func() {
					txt := t.T.Caption1.Apply(ui.Text(c.Context, "+"+strconv.Itoa(rest)))
					txt.FontWeight(WeightSemibold).TextColor(t.C.NeutralForeground1).SingleLine()
				})
			})
		}
	})
	return row
}

// facepileRing is the 2 DIP ring the facepile separates its circles with.
func facepileRing(c *Context, t *Theme) ui.Element {
	e := ui.Box(c.Context).Padding(2).Radius(t.R.Circular)
	return e.Background(t.C.NeutralBackground1)
}

// BadgeColor is the tone of a badge.
type BadgeColor int

const (
	// BadgeNeutral is the tone of a badge that only labels.
	BadgeNeutral BadgeColor = iota
	// BadgeBrand is the brand tone.
	BadgeBrand
	// BadgeDanger is the tone of what went wrong.
	BadgeDanger
	// BadgeSuccess is the tone of what worked.
	BadgeSuccess
	// BadgeWarning is the tone of what needs care.
	BadgeWarning
	// BadgeInfo is the tone of what is worth knowing.
	BadgeInfo
)

// BadgeAppearance is the look of a badge.
type BadgeAppearance int

const (
	// BadgeFilled is a badge in the solid color of its tone.
	BadgeFilled BadgeAppearance = iota
	// BadgeTint is a badge in the light background of its tone.
	BadgeTint
	// BadgeOutline is a badge with a border and the text of its tone.
	BadgeOutline
)

// BadgeProps change how a badge looks. The zero value is a filled neutral
// badge.
type BadgeProps struct {
	Color      BadgeColor
	Appearance BadgeAppearance
}

// Badge shows a short text in a pill, as the state of a row or a count.
func Badge(c *Context, text string, p ...BadgeProps) ui.Element {
	props := BadgeProps{}
	if len(p) > 0 {
		props = p[0]
	}
	t := c.Theme
	var bg, fg, border ui.Color
	bw := float32(0)
	switch props.Appearance {
	case BadgeTint:
		fg, bg, _ = badgeTone(t, props.Color)
	case BadgeOutline:
		fg, _, border = badgeTone(t, props.Color)
		bw = 1
	default:
		bg, fg = badgeFace(t, props.Color)
	}
	e := ui.Row(c.Context).Height(20).Padding(0, 6).Radius(t.R.Medium).Shrink(0)
	e.AlignItems(ui.Center).Justify(ui.Center).Background(bg)
	if bw > 0 {
		e.Border(bw, border)
	}
	e.Children(func() {
		txt := t.T.Caption1.Apply(ui.Text(c.Context, text))
		txt.FontWeight(WeightSemibold).TextColor(fg).SingleLine()
	})
	return e
}

// badgeTone returns the text, the background and the border of a tone, for
// a tinted or outlined badge.
func badgeTone(t *Theme, color BadgeColor) (fg, bg, border ui.Color) {
	switch color {
	case BadgeBrand:
		return t.C.BrandForeground1, t.C.BrandBackground2, t.C.BrandStroke1
	case BadgeDanger:
		return t.C.DangerForeground, t.C.DangerBackground, t.C.DangerBorder
	case BadgeSuccess:
		return t.C.SuccessForeground, t.C.SuccessBackground, t.C.SuccessBorder
	case BadgeWarning:
		return t.C.WarningForeground, t.C.WarningBackground, t.C.WarningBorder
	case BadgeInfo:
		return t.C.InfoForeground, t.C.InfoBackground, t.C.InfoBorder
	}
	return t.C.NeutralForeground1, t.C.NeutralBackground3, t.C.NeutralStroke1
}

// badgeFace returns the solid face and its text, for a filled badge.
func badgeFace(t *Theme, color BadgeColor) (bg, fg ui.Color) {
	switch color {
	case BadgeNeutral:
		return t.C.NeutralBackgroundInvert, t.C.NeutralForegroundInvert
	case BadgeBrand:
		return t.C.BrandBackground, t.C.BrandText
	case BadgeDanger:
		return t.C.DangerSolid, t.C.BrandText
	case BadgeSuccess:
		return t.C.SuccessSolid, t.C.BrandText
	case BadgeWarning:
		return t.C.WarningSolid, t.C.BrandText
	case BadgeInfo:
		return t.C.InfoSolid, t.C.BrandText
	}
	return t.C.NeutralBackgroundInvert, t.C.NeutralForegroundInvert
}

// CounterBadgeProps change how a counter badge looks. The zero value is
// the brand tone.
type CounterBadgeProps struct {
	// Color is the tone of the badge, BadgeBrand when left out.
	Color BadgeColor
}

// CounterBadge shows a count in a circle, and nothing at all for zero.
func CounterBadge(c *Context, n int, p ...CounterBadgeProps) ui.Element {
	if n <= 0 {
		return ui.Box(c.Context)
	}
	props := CounterBadgeProps{}
	if len(p) > 0 {
		props = p[0]
	}
	color := props.Color
	if color == BadgeNeutral {
		color = BadgeBrand
	}
	e := Badge(c, strconv.Itoa(n), BadgeProps{Color: color})
	return e.Radius(c.Theme.R.Circular).MinWidth(20).MinHeight(20)
}

// CardProps change how a card looks. The zero value is a resting card,
// 12 DIPs of padding, with a shadow.
type CardProps struct {
	// Selected marks the card as chosen, with a brand border.
	Selected bool
	// Interactive makes the card clickable and focusable, with a deeper
	// shadow while the pointer is over it.
	Interactive bool
	// Padding is the room inside the card, 0 for 12.
	Padding float32
	// NoShadow leaves the card flat.
	NoShadow bool
}

// Card shows content on a raised surface. Ask the returned element's
// Clicked whether an interactive card was chosen.
func Card(c *Context, body func(), p ...CardProps) ui.Element {
	props := CardProps{}
	if len(p) > 0 {
		props = p[0]
	}
	t := c.Theme
	pad := props.Padding
	if pad <= 0 {
		pad = 12
	}
	var e ui.Element
	if props.Interactive {
		e = ui.ButtonBase(c.Context).Column().AlignItems(ui.Stretch).Justify(ui.Start)
	} else {
		e = ui.Column(c.Context).AlignItems(ui.Stretch)
	}
	e.Padding(pad).Radius(t.R.XLarge).Background(t.C.NeutralBackground1)
	stroke, width, depth := t.C.NeutralStroke2, float32(1), float32(4)
	if props.Interactive && e.Hovered() {
		stroke, depth = t.C.NeutralStroke1, 8
	}
	if props.Selected {
		stroke, width = t.C.BrandStroke1, 2
	}
	e.Border(width, stroke).AccessSelected(props.Selected)
	if !props.NoShadow {
		e = t.Shadow(e, depth)
	}
	e.Children(body)
	return e
}

// TableColumn is a column of a table. The zero value shares the width of
// the table with the other columns that have none.
type TableColumn struct {
	// Header is the title of the column.
	Header string
	// Width is the column's width in DIPs, 0 to share the room left.
	Width float32
}

// TableProps change how a table looks or acts. The zero value is an
// unselected table 320 DIPs high.
type TableProps struct {
	// Selected is the row chosen, which a click of the rows sets, -1 for
	// none.
	Selected *int
	// Height is the height of the table, header included, 0 for 320.
	Height float32
	// Label names the table for assistive technology.
	Label string
}

// Table shows rows of text in columns, under a header that stays while
// the rows scroll, choosing one when Selected is given.
func Table(c *Context, columns []TableColumn, rows [][]string, p ...TableProps) ui.Element {
	props := TableProps{}
	if len(p) > 0 {
		props = p[0]
	}
	t := c.Theme
	height := props.Height
	if height <= 0 {
		height = 320
	}
	// The header is the first row of the list, which pins it: the rows
	// chosen count it too, so the choice is moved back to the caller's.
	row := -1
	if props.Selected != nil && *props.Selected >= 0 && *props.Selected < len(rows) {
		row = *props.Selected + 1
	}
	box := ui.Box(c.Context)
	st := ui.Local(box, "table", func() ui.ListState { return ui.ListState{} })
	st.Selected = nil
	if props.Selected != nil {
		st.Selected = &row
	}
	st.SelectionColor = t.C.BrandBackground2
	st.Header = func(i int) bool { return i == 0 }
	box.Children(func() {
		list := ui.List(c.Context, st, len(rows)+1).Height(height)
		list.Role(ui.RoleTable).ColumnCount(len(columns)).Label(props.Label)
		list.Rows(func(r ui.ListRow) {
			if r.Index == 0 {
				head := ui.Row(r.Context).Height(36).FillWidth().AlignItems(ui.Center).Shrink(0)
				head.Background(t.C.NeutralBackground2)
				head.BorderWidth(0, 0, 1, 0).BorderColor(t.C.NeutralStroke2)
				head.Children(func() {
					for _, col := range columns {
						txt := t.T.Caption1.Apply(ui.Text(r.Context, col.Header))
						txt.FontWeight(WeightSemibold).TextColor(t.C.NeutralForeground2)
						txt.SingleLine().Role(ui.RoleColumnHeader)
						tableCell(txt, col)
					}
				})
				return
			}
			line := rows[r.Index-1]
			lineRow := ui.Row(r.Context).Height(40).FillWidth().AlignItems(ui.Center).Shrink(0)
			lineRow.BorderWidth(0, 0, 1, 0).BorderColor(t.C.NeutralStroke2)
			if r.Hovered() && !r.Selected() {
				lineRow.Background(t.C.NeutralBackground2)
			}
			lineRow.Children(func() {
				if r.Selected() {
					bar := ui.Box(r.Context).Absolute().Start(0).Top(0).Bottom(0).Width(2)
					bar.Background(t.C.BrandStroke1)
				}
				for i, col := range columns {
					txt := t.T.Body1.Apply(ui.Text(r.Context, tableText(line, i)))
					txt.TextColor(t.C.NeutralForeground1).SingleLine().Role(ui.RoleCell)
					tableCell(txt, col)
				}
			})
		})
	})
	if props.Selected != nil {
		if row > 0 && row <= len(rows) {
			*props.Selected = row - 1
		} else {
			*props.Selected = -1
		}
	}
	return box
}

// tableText returns cell i of line, empty when the line is short of it.
func tableText(line []string, i int) string {
	if i < len(line) {
		return line[i]
	}
	return ""
}

// tableCell places a cell in its column: as wide as the column, or
// sharing the room the others leave.
func tableCell(e ui.Element, col TableColumn) ui.Element {
	e = e.Padding(0, 12)
	if col.Width > 0 {
		return e.Width(col.Width)
	}
	return e.Basis(0).Grow(1).Shrink(1)
}

// ListProps change how a list looks or acts. The zero value is an
// unselected list as high as its rows.
type ListProps struct {
	// Selected is the row chosen, which a click of the rows sets, -1 for
	// none.
	Selected *int
	// Height bounds the list, which scrolls inside it, 0 to be as high as
	// its rows.
	Height float32
	// Label names the list for assistive technology.
	Label string
}

// List shows rows of text that a click chooses, given a Selected pointer
// to set.
func List(c *Context, items []string, p ...ListProps) ui.Element {
	props := ListProps{}
	if len(p) > 0 {
		props = p[0]
	}
	t := c.Theme
	box := ui.Box(c.Context).FillWidth()
	st := ui.Local(box, "list", func() ui.ListState { return ui.ListState{} })
	st.Selected = props.Selected
	st.SelectionColor = t.C.NeutralBackground3
	box.Children(func() {
		list := ui.List(c.Context, st, len(items)).FillWidth()
		list.Role(ui.RoleListBox).Label(props.Label)
		if props.Height > 0 {
			list.Height(props.Height)
		}
		list.Rows(func(r ui.ListRow) {
			itemRow(c, t, r, 32, items[r.Index])
		})
	})
	return box
}

// ListGroup is a section of a grouped list.
type ListGroup struct {
	// Header heads the section.
	Header string
	// Items are the rows of the section.
	Items []string
}

// GroupedList shows sections of rows of text under their headers, which a
// click chooses, the choice counted over the items of every section that
// Selected holds.
func GroupedList(c *Context, groups []ListGroup, p ...ListProps) ui.Element {
	props := ListProps{}
	if len(p) > 0 {
		props = p[0]
	}
	t := c.Theme
	// The list has a row for each item and one for each header, in order:
	// lines names the section and the item of each, an item of -1 for a
	// header, and rowOfItem tells where the item the caller counts is.
	type line struct{ group, item int }
	var lines []line
	var itemOfRow []int
	rowOfItem := map[int]int{}
	total := 0
	for g, group := range groups {
		lines = append(lines, line{g, -1})
		itemOfRow = append(itemOfRow, -1)
		for i := range group.Items {
			rowOfItem[total] = len(lines)
			lines = append(lines, line{g, i})
			itemOfRow = append(itemOfRow, total)
			total++
		}
	}
	row := -1
	if props.Selected != nil && *props.Selected >= 0 && *props.Selected < total {
		row = rowOfItem[*props.Selected]
	}
	box := ui.Box(c.Context).FillWidth()
	st := ui.Local(box, "list", func() ui.ListState { return ui.ListState{} })
	st.Selected = nil
	if props.Selected != nil {
		st.Selected = &row
	}
	st.SelectionColor = t.C.NeutralBackground3
	st.Header = func(i int) bool { return lines[i].item < 0 }
	box.Children(func() {
		list := ui.List(c.Context, st, len(lines)).FillWidth()
		list.Role(ui.RoleListBox).Label(props.Label)
		if props.Height > 0 {
			list.Height(props.Height)
		}
		list.Rows(func(r ui.ListRow) {
			ln := lines[r.Index]
			if ln.item < 0 {
				groupHeader(c, t, groups[ln.group].Header)
				return
			}
			itemRow(c, t, r, 32, groups[ln.group].Items[ln.item])
		})
	})
	if props.Selected != nil {
		// The choice is the item the caller counts, and -1 for none or a
		// header.
		if row >= 0 && row < len(itemOfRow) && itemOfRow[row] >= 0 {
			*props.Selected = itemOfRow[row]
		} else {
			*props.Selected = -1
		}
	}
	return box
}

// itemRow builds one row of a list, with the brand bar of the row chosen.
func itemRow(c *Context, t *Theme, r ui.ListRow, height float32, label string) ui.Element {
	row := ui.Row(r.Context).Height(height).FillWidth().AlignItems(ui.Center)
	row.Padding(0, 12).Shrink(0)
	row.Children(func() {
		if r.Selected() {
			bar := ui.Box(r.Context).Absolute().Start(0).Top(0).Bottom(0).Width(2)
			bar.Background(t.C.BrandStroke1)
		}
		t.T.Body1.Apply(ui.Text(r.Context, label)).SingleLine()
	})
	return row
}

// groupHeader builds the header of a section of a grouped list.
func groupHeader(c *Context, t *Theme, header string) ui.Element {
	e := ui.Row(c.Context).Padding(8, 12, 4).FillWidth().Shrink(0)
	e.AlignItems(ui.Center)
	e.Children(func() {
		txt := t.T.Caption1.Apply(ui.Text(c.Context, header))
		txt.FontWeight(WeightSemibold).TextColor(t.C.NeutralForeground3).SingleLine()
	})
	return e
}

// TreeNode is an item of a tree, with the items inside it.
type TreeNode struct {
	// Label is the text of the item, and the name it is chosen by.
	Label string
	// Icon shows before the label, 16 DIPs wide.
	Icon *ui.SVG
	// Children are the items inside this one, which open and close.
	Children []TreeNode
}

// TreeProps change how a tree looks or acts. The zero value is a tree
// with nothing chosen.
type TreeProps struct {
	// Selected is the label of the item chosen, which a click sets.
	Selected *string
	// Label names the tree for assistive technology.
	Label string
}

// Tree shows items that open and close, choosing one by a click.
func Tree(c *Context, nodes []TreeNode, p ...TreeProps) ui.Element {
	props := TreeProps{}
	if len(p) > 0 {
		props = p[0]
	}
	t := c.Theme
	tree := ui.TreeBase(c.Context)
	tree.Root.FillWidth()
	if props.Label != "" {
		tree.Root.Label(props.Label)
	}
	opened := ui.Local(tree.Root, "open", func() map[string]*bool { return map[string]*bool{} })
	var build func(nodes []TreeNode, path string, depth int)
	build = func(nodes []TreeNode, path string, depth int) {
		for i, n := range nodes {
			key := path + "." + strconv.Itoa(i)
			var open *bool
			if len(n.Children) > 0 {
				open = openedFlag(opened, key)
			}
			c.Key(key)
			item := tree.Item(open)
			chosen := props.Selected != nil && *props.Selected == n.Label
			row := item.Row.Height(32).FillWidth().Padding(0, 8).Radius(t.R.Medium).Gap(6)
			row.PaddingStart(8 + 16*float32(depth)).AlignItems(ui.Center).Shrink(0)
			if chosen || row.Hovered() {
				row.Background(t.C.NeutralBackground3)
			}
			row.AccessSelected(chosen)
			if row.Clicked() && props.Selected != nil {
				*props.Selected = n.Label
			}
			row.Children(func() {
				treeArrow(c, t, open, n.Label)
				if n.Icon != nil {
					ui.Icon(c.Context, n.Icon).FontSize(16)
				}
				txt := t.T.Body1.Apply(ui.Text(c.Context, n.Label))
				txt.TextColor(t.C.NeutralForeground1).SingleLine()
			})
			if len(n.Children) > 0 {
				item.Group(func() {
					build(n.Children, key, depth+1)
				})
			}
		}
	}
	tree.Root.Children(func() {
		build(nodes, "", 0)
	})
	return tree.Root
}

// openedFlag returns the open state of the item at key, made closed once.
func openedFlag(flags *map[string]*bool, key string) *bool {
	if open, ok := (*flags)[key]; ok {
		return open
	}
	open := false
	(*flags)[key] = &open
	return &open
}

// treeArrow builds the arrow of a tree item, which opens and closes it,
// and a space as wide as it for an item without children.
func treeArrow(c *Context, t *Theme, open *bool, label string) ui.Element {
	if open == nil {
		return ui.Box(c.Context).Width(12).Height(12)
	}
	arrow := ui.Icon(c.Context, ChevronRight).FontSize(12).TextColor(t.C.NeutralForeground2)
	if *open {
		arrow.Rotate(90).Label("Collapse " + label)
	} else {
		arrow.Label("Expand " + label)
	}
	if arrow.Clicked() {
		*open = !*open
	}
	return arrow
}

// SkeletonProps change how a skeleton looks. The zero value is a12 DIP
// block with a small radius, still.
type SkeletonProps struct {
	// Width is the width in DIPs, 0 to fill the parent.
	Width float32
	// Height is the height in DIPs, 0 for 12.
	Height float32
	// Radius rounds the corners, 0 for the theme's small radius.
	Radius float32
	// Animated pulses the block while the content comes.
	Animated bool
}

// Skeleton stands in for content that has not loaded yet.
func Skeleton(c *Context, p ...SkeletonProps) ui.Element {
	props := SkeletonProps{}
	if len(p) > 0 {
		props = p[0]
	}
	t := c.Theme
	height := props.Height
	if height <= 0 {
		height = 12
	}
	radius := props.Radius
	if radius <= 0 {
		radius = t.R.Small
	}
	// The recess of the light theme is too dark to see on the dark one.
	fill := t.C.NeutralBackground3
	if t.Dark {
		fill = t.C.NeutralStroke3
	}
	e := ui.Box(c.Context).Height(height).Radius(radius).Background(fill)
	if props.Width > 0 {
		e.Width(props.Width)
	} else {
		e.FillWidth()
	}
	if props.Animated {
		// One pulse from opaque to 45% and back, every 1.6 seconds.
		pulse := e.Loop("pulse", 1600*time.Millisecond, ui.EaseInOut)
		if pulse > 0.5 {
			pulse = 1 - pulse
		}
		e.Opacity(1 - 0.9*pulse)
	}
	return e
}

// ImageProps change how an image looks. The zero value covers its box and
// rounds its corners at the theme's medium radius.
type ImageProps struct {
	// Width is the width in DIPs, 0 for the picture's own.
	Width float32
	// Height is the height in DIPs, 0 for the picture's own.
	Height float32
	// Radius rounds the corners, 0 for the theme's medium radius.
	Radius float32
	// Fit places the picture in the box, ui.Cover when left out.
	Fit ui.Fit
}

// Image shows a picture or an SVG rounded as Fluent rounds it, covering
// its box by default.
func Image(c *Context, src ui.ImageSource, p ...ImageProps) ui.Element {
	props := ImageProps{}
	if len(p) > 0 {
		props = p[0]
	}
	t := c.Theme
	radius := props.Radius
	if radius <= 0 {
		radius = t.R.Medium
	}
	fit := props.Fit
	if fit == ui.Contain {
		// The zero Fit is Contain, which shares its value with the
		// default here: ask for ui.FillBox, ui.ScaleDown or
		// ui.NaturalSize to show a picture another way.
		fit = ui.Cover
	}
	e := ui.Image(c.Context, src).Fit(fit).Radius(radius)
	if props.Width > 0 {
		e.Width(props.Width)
	}
	if props.Height > 0 {
		e.Height(props.Height)
	}
	return e
}
