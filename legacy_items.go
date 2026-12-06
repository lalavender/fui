package fui

import (
	"time"

	"github.com/egoist/mygo/ui"
)

// ActivityItemProps change what an activity item shows around its title.
// The zero value is a row with a person icon and no body.
type ActivityItemProps struct {
	// Body is a second line under the title, left out when empty.
	Body string
	// PersonaName names the person who acted, whose picture or initials
	// the avatar shows in place of the icon.
	PersonaName string
	// Image fills the avatar with a picture of the person.
	Image *ui.Bitmap
	// Icon is the symbol of the avatar when no person is named.
	Icon *ui.SVG
}

// ActivityItem creates a Fluent activity feed row: a 32 DIP avatar, the
// title of what happened with its time beside it, and an optional body
// under them, closed by a hairline.
func ActivityItem(c *Context, title, time string, p ...ActivityItemProps) ui.Element {
	props := firstProp(p)
	t := c.Theme
	row := ui.Row(c.Context).FillWidth().Padding(8, 0).Gap(8).AlignItems(ui.Start)
	row.BorderWidth(0, 0, 1, 0).BorderColor(t.C.NeutralStroke2)
	row.Children(func() {
		activityAvatar(c, props)
		col := ui.Column(c.Context).Gap(2).Grow(1).Shrink(1)
		col.Children(func() {
			head := ui.Row(c.Context).Gap(8).AlignItems(ui.Center).FillWidth()
			head.Children(func() {
				styledText(c, t.T.Body1Strong, title, t.C.NeutralForeground1).
					Shrink(1).SingleLine()
				styledText(c, t.T.Caption1, time, t.C.NeutralForeground3).Shrink(0).SingleLine()
			})
			if props.Body != "" {
				styledText(c, t.T.Body1, props.Body, t.C.NeutralForeground2)
			}
		})
	})
	return row
}

// activityAvatar builds the 32 DIP face of an activity item: a persona
// named by the event, or its icon on a quiet circle.
func activityAvatar(c *Context, p ActivityItemProps) ui.Element {
	t := c.Theme
	if p.PersonaName != "" {
		return Avatar(c, p.PersonaName, AvatarProps{Image: p.Image, Size: 32})
	}
	icon := p.Icon
	if icon == nil {
		icon = PersonIcon
	}
	face := ui.Box(c.Context).Size(32, 32).Shrink(0).Radius(t.R.Circular).
		Background(t.C.NeutralBackground3).AlignItems(ui.Center).Justify(ui.Center)
	face.Children(func() {
		ui.Icon(c.Context, icon).FontSize(16).TextColor(t.C.NeutralForeground2)
	})
	return face
}

// Announced tells assistive technology text when it changes from the frame
// before, and draws nothing: the v8 live region, for news the focus does
// not bring. Give it a stable place in the view, as the first child of the
// page it reports on.
func Announced(c *Context, text string) ui.Element {
	e := ui.Box(c.Context).Hidden(true)
	seen := ui.Local(e, "fui.announced", func() string { return "" })
	if text != "" && text != *seen {
		c.Announce(text)
	}
	*seen = text
	return e
}

// Autofill creates a Fluent field that fills value from suggestions as it
// is typed, with a popup listing those its text filters and Enter or a
// click choosing one. It is AutoSuggestBox, which is the same field under
// the name Fluent 2 uses; suggestions replace the props' Items.
func Autofill(c *Context, value *string, suggestions []string, p ...AutoSuggestBoxProps) ui.Element {
	props := firstProp(p)
	if len(suggestions) > 0 {
		props.Items = suggestions
	}
	return AutoSuggestBox(c, value, props)
}

// ButtonGridItem is one command of a button grid.
type ButtonGridItem struct {
	// Label is the command's visible text, which also names it for
	// assistive technology.
	Label string
	// Icon shows above the label, or nothing when nil.
	Icon *ui.SVG
	// OnClick runs when the command is chosen.
	OnClick func()
}

// ButtonGridProps change how a button grid looks. The zero value is a grid
// of three 96 DIP columns.
type ButtonGridProps struct {
	// Columns is how many cells a row holds, 3 when zero.
	Columns int
	// CellWidth is the width of a cell in DIPs, 96 when zero.
	CellWidth float32
}

// ButtonGrid creates a Fluent grid of equal command buttons, each a 64 DIP
// cell of an icon over its label, for a palette of commands.
func ButtonGrid(c *Context, items []ButtonGridItem, p ...ButtonGridProps) ui.Element {
	props := firstProp(p)
	columns := props.Columns
	if columns <= 0 {
		columns = 3
	}
	width := props.CellWidth
	if width <= 0 {
		width = 96
	}
	grid := ui.Column(c.Context).Gap(0).Shrink(0).Role(ui.RoleGroup)
	grid.Children(func() {
		for i := 0; i < len(items); i += columns {
			end := min(i+columns, len(items))
			row := ui.Row(c.Context).Gap(0).Shrink(0)
			row.Children(func() {
				for _, item := range items[i:end] {
					buttonGridCell(c, item, width)
				}
			})
		}
	})
	return grid
}

// buttonGridCell builds one command of a button grid.
func buttonGridCell(c *Context, item ButtonGridItem, width float32) {
	t := c.Theme
	e := ui.ButtonBase(c.Context)
	e.Width(width).Height(64).Padding(0).Radius(t.R.Medium).
		Background(t.C.NeutralBackground1).Border(1, t.C.NeutralStroke2).
		Justify(ui.Center).AlignItems(ui.Center).Label(item.Label)
	switch {
	case e.Pressed():
		e.Background(t.C.NeutralBackground5)
	case e.Hovered():
		e.Background(t.C.NeutralBackground3)
	}
	if item.OnClick != nil {
		e.OnClick(item.OnClick)
	}
	e.Children(func() {
		col := ui.Column(c.Context).Gap(2).AlignItems(ui.Center).Justify(ui.Center)
		col.Children(func() {
			if item.Icon != nil {
				ui.Icon(c.Context, item.Icon).FontSize(18).TextColor(t.C.NeutralForeground1)
			}
			styledText(c, t.T.Caption1, item.Label, t.C.NeutralForeground1).SingleLine()
		})
	})
}

// DocumentCardProps change what a document card shows. The zero value is a
// card of an empty preview, a title and nothing else.
type DocumentCardProps struct {
	// Preview builds the content of the 120 DIP picture area.
	Preview func()
	// Subtitle is a quiet line under the title, left out when empty.
	Subtitle string
	// Actions builds the buttons under the title.
	Actions func()
}

// DocumentCard creates a Fluent document tile: a 220 DIP card of a preview
// area, a title with its subtitle and actions under them.
func DocumentCard(c *Context, title string, p ...DocumentCardProps) ui.Element {
	props := firstProp(p)
	t := c.Theme
	card := ui.Column(c.Context).Width(220).Shrink(0).Radius(t.R.XLarge).
		Background(t.C.NeutralBackground1).Border(1, t.C.NeutralStroke2).Clip()
	t.Shadow(card, 4)
	card.Children(func() {
		preview := ui.Box(c.Context).Height(120).FillWidth().Background(t.C.NeutralBackground3)
		preview.Children(func() {
			if props.Preview != nil {
				props.Preview()
			}
		})
		info := ui.Column(c.Context).Padding(12).Gap(2).FillWidth().Grow(1)
		info.Children(func() {
			styledText(c, t.T.Body1Strong, title, t.C.NeutralForeground1).SingleLine()
			if props.Subtitle != "" {
				styledText(c, t.T.Caption1, props.Subtitle, t.C.NeutralForeground3).SingleLine()
			}
			if props.Actions != nil {
				actions := ui.Row(c.Context).Gap(8).Margin(8, 0, 0, 0)
				actions.Children(props.Actions)
			}
		})
	})
	return card
}

// HoverCard shows a rich card beside anchor while the pointer rests on it
// or the keyboard focus comes to it, drawn by body, and hides it with
// Escape. It returns anchor.
func HoverCard(c *Context, anchor ui.Element, body func()) ui.Element {
	t := c.Theme
	ui.TooltipBase(c.Context, anchor, func(card ui.Element) {
		card.Width(300).Padding(12).Gap(8).Radius(t.R.Large).
			Background(t.C.NeutralBackground1).Border(1, t.C.NeutralStroke2)
		card.AttachTo(anchor, ui.AnchorEnd, ui.AnchorStart).MarginStart(8)
		t.Shadow(card, 16)
		if body != nil {
			body()
		}
	})
	return anchor
}

// WeeklyDayPickerProps change how a weekly day picker looks. The zero value
// starts the week on Sunday.
type WeeklyDayPickerProps struct {
	// WeekStart is the first day of the week, Sunday when zero.
	WeekStart time.Weekday
}

// WeeklyDayPicker creates a strip of one week: the chevrons that page the
// weeks and the seven days of the week holding date. A day is chosen by a
// click, which sets date to it at noon, and today is outlined. Each day is
// named by its full date for assistive technology.
func WeeklyDayPicker(c *Context, date *time.Time, p ...WeeklyDayPickerProps) ui.Element {
	props := firstProp(p)
	t := c.Theme
	first := props.WeekStart

	var cur time.Time
	if date != nil {
		cur = *date
	}
	seed := cur
	if seed.IsZero() {
		seed = time.Now()
	}

	strip := ui.Row(c.Context).Gap(0).AlignItems(ui.Center).Shrink(0).Role(ui.RoleGroup)
	// week is the first day shown, which the chevrons move, and seen is
	// the date the view last followed, so that a date the app set moves the
	// week without undoing the chevrons.
	week := ui.Local(strip, "week", func() time.Time { return weekStartOf(seed, first) })
	seen := ui.Local(strip, "seen", func() time.Time { return cur })
	if !cur.IsZero() && !cur.Equal(*seen) {
		*week = weekStartOf(cur, first)
	}
	*seen = cur

	loc := seed.Location()
	now := time.Now().In(loc)
	strip.Label("Week of " + week.Format("January 2, 2006"))
	strip.Children(func() {
		if IconButton(c, ChevronLeft, "Previous week", ButtonProps{Appearance: AppearanceSubtle}).Clicked() {
			*week = week.AddDate(0, 0, -7)
		}
		for i := 0; i < 7; i++ {
			day := week.AddDate(0, 0, i)
			weeklyDayCell(c, t, day, date, now)
		}
		if IconButton(c, ChevronRight, "Next week", ButtonProps{Appearance: AppearanceSubtle}).Clicked() {
			*week = week.AddDate(0, 0, 7)
		}
	})
	return strip
}

// weeklyDayCell builds the cell of one day of a weekly day picker: its
// weekday over its number, filled while chosen and outlined while it is
// today.
func weeklyDayCell(c *Context, t *Theme, day time.Time, date *time.Time, today time.Time) {
	e := ui.ButtonBase(c.Context).Width(40).Height(48).Padding(0).
		Radius(t.R.Medium).Label(day.Format("Monday, January 2, 2006"))
	fg := t.C.NeutralForeground1
	chosen := date != nil && sameDate(*date, day)
	hovered := e.Hovered()
	switch {
	case chosen:
		e.Background(t.C.BrandBackground)
		fg = t.C.BrandText
	case sameDate(today, day):
		e.Border(1, t.C.BrandStroke1)
	case hovered:
		e.Background(t.C.NeutralBackground3)
	}
	if e.Clicked() && date != nil {
		*date = time.Date(day.Year(), day.Month(), day.Day(), 12, 0, 0, 0, day.Location())
	}
	e.Children(func() {
		col := ui.Column(c.Context).Gap(0).AlignItems(ui.Center).Justify(ui.Center)
		col.Children(func() {
			styledText(c, t.T.Caption1, day.Format("Mon"), fg)
			styledText(c, t.T.Body1, day.Format("2"), fg)
		})
	})
}

// weekStartOf returns the first day of the week holding d, for a week that
// starts on start.
func weekStartOf(d time.Time, start time.Weekday) time.Time {
	back := (int(d.Weekday()) - int(start) + 7) % 7
	return time.Date(d.Year(), d.Month(), d.Day()-back, 0, 0, 0, 0, d.Location())
}

// sameDate reports whether a and b fall on the same day.
func sameDate(a, b time.Time) bool {
	if a.IsZero() || b.IsZero() {
		return false
	}
	ay, am, ad := a.Date()
	by, bm, bd := b.Date()
	return ay == by && am == bm && ad == bd
}

// ShimmeredDetailsList shows the rows of m as a TableView, or, while
// loading, the header of m over five shimmer placeholder rows in a 240 DIP
// body and no real rows. The props' height applies once the rows show.
func ShimmeredDetailsList(c *Context, m *TableModel, s *TableViewState, loading bool, p ...TableViewProps) ui.Element {
	props := firstProp(p)
	if !loading {
		return TableView(c, m, s, props)
	}
	t := c.Theme
	var columns []TableColumn
	if m != nil {
		columns = m.Columns
	}
	box := ui.Box(c.Context).FillWidth().Shrink(0)
	box.Children(func() {
		head := ui.Row(c.Context).Height(36).FillWidth().AlignItems(ui.Center).Shrink(0)
		head.Background(t.C.NeutralBackground2)
		head.BorderWidth(0, 0, 1, 0).BorderColor(t.C.NeutralStroke2)
		head.Role(ui.RoleRow)
		head.Children(func() {
			for _, col := range columns {
				cell := tableCell(ui.Row(c.Context).Height(36).AlignItems(ui.Center), col)
				cell.Role(ui.RoleColumnHeader)
				cell.Children(func() {
					txt := t.T.Caption1.Apply(ui.Text(c.Context, col.Header))
					txt.FontWeight(WeightSemibold).TextColor(t.C.NeutralForeground2).SingleLine()
				})
			}
		})
		body := ui.Column(c.Context).Height(240).FillWidth().Shrink(0).Busy(true)
		body.Children(func() {
			for row := 0; row < 5; row++ {
				line := ui.Row(c.Context).Height(40).FillWidth().AlignItems(ui.Center).Shrink(0)
				line.BorderWidth(0, 0, 1, 0).BorderColor(t.C.NeutralStroke2)
				line.Role(ui.RoleRow)
				line.Children(func() {
					for _, col := range columns {
						cell := tableCell(ui.Row(c.Context).Height(40).AlignItems(ui.Center), col)
						cell.Children(func() {
							Skeleton(c, SkeletonProps{Height: 12})
						})
					}
				})
			}
		})
	})
	return box
}
