package fui

import (
	"fmt"
	"math"
	"strconv"

	"github.com/egoist/mygo/ui"
)

// AlertProps change how an alert looks or acts. The zero value is an alert
// that shows only its title and stays until the app removes it.
type AlertProps struct {
	// Body is the second line under the title, which explains it.
	Body string
	// Actions builds the buttons under the text, as "Retry" and "Dismiss".
	Actions func()
	// Dismissible shows a button that closes the alert and runs OnDismiss.
	Dismissible bool
	// OnDismiss runs when the alert is dismissed, or nil.
	OnDismiss func()
}

// Alert creates a Fluent 2 inline alert of a level: the level's
// background, border and icon, a title, an optional body, actions and a
// dismiss button. Unlike InfoBar it belongs to the page content it warns
// about, and assistive technology reads it as an alert.
func Alert(c *Context, level MessageLevel, title string, p ...AlertProps) ui.Element {
	props := firstProp(p)
	t := c.Theme
	fg, icon := messageTone(t, level)
	bg, border := messageBarTone(t, level)

	e := ui.Row(c.Context).FillWidth().Padding(10, 12).Gap(10).
		Radius(t.R.Medium).Background(bg).Border(1, border).
		AlignItems(ui.Start).Role(ui.RoleAlert)
	e.Children(func() {
		ui.Icon(c.Context, icon).FontSize(16).TextColor(fg)
		col := ui.Column(c.Context).Gap(4).Grow(1).Shrink(1)
		col.Children(func() {
			styledText(c, t.T.Body1Strong, title, t.C.NeutralForeground1)
			if props.Body != "" {
				styledText(c, t.T.Caption1, props.Body, t.C.NeutralForeground2)
			}
			if props.Actions != nil {
				actions := ui.Row(c.Context).Gap(8).TextColor(t.C.BrandForegroundLink)
				actions.Children(props.Actions)
			}
		})
		if props.Dismissible {
			infoBarDismiss(c, props.OnDismiss)
		}
	})
	return e
}

// InfoButtonProps change how an info button looks. The zero value is a 20
// DIP circle.
type InfoButtonProps struct {
	// Size is the button's diameter in DIPs, 20 when zero.
	Size float32
}

// InfoButton creates a round button showing the info icon, named label for
// assistive technology, which opens a small popover of tip text on a
// click, Enter or Space, and closes it again the same way. Escape and a
// press outside close it.
func InfoButton(c *Context, label, tip string, p ...InfoButtonProps) ui.Element {
	props := firstProp(p)
	size := props.Size
	if size <= 0 {
		size = 20
	}
	t := c.Theme
	box := ui.Box(c.Context).Shrink(0)
	open := ui.Local(box, "fui.infoButton", func() bool { return false })
	var anchor ui.Element
	box.Children(func() {
		anchor = ui.ButtonBase(c.Context).Size(size, size).Padding(0).
			Radius(t.R.Circular).Label(label).
			HasPopup(ui.PopupDialog).Expanded(*open)
		switch {
		case anchor.Pressed():
			anchor.Background(t.C.NeutralBackground5)
		case anchor.Hovered():
			anchor.Background(t.C.NeutralBackground3)
		}
		if anchor.Clicked() {
			*open = !*open
		}
		anchor.Children(func() {
			ui.Icon(c.Context, Info).FontSize(14).TextColor(t.C.NeutralForeground2)
		})
	})
	panel := Popover(c, anchor, open, func() {
		styledText(c, t.T.Body1, tip, t.C.NeutralForeground1)
	}, PopoverProps{Padding: 12})
	panel.MaxWidth(280)
	return box
}

// OverflowProps change how an overflow row looks. The zero value names no
// row.
type OverflowProps struct {
	// Label names the row for assistive technology.
	Label string
}

// Overflow creates a toolbar row of the first max items, and a "More" menu
// button holding extra for the items that do not fit. A max of zero or
// less shows every item and no menu.
func Overflow(c *Context, max int, items []func(), extra []MenuItem, p ...OverflowProps) ui.Element {
	props := firstProp(p)
	row := ui.Row(c.Context).Gap(4).AlignItems(ui.Center).Role(ui.RoleToolbar)
	if props.Label != "" {
		row.Label(props.Label)
	}
	shown := items
	overflowing := max > 0 && len(items) > max
	if overflowing {
		shown = items[:max]
	}
	row.Children(func() {
		for _, build := range shown {
			if build != nil {
				build()
			}
		}
		if overflowing {
			MenuButton(c, "More", extra)
		}
	})
	return row
}

// AvatarGroupProps change how an avatar group looks. The zero value shows
// four avatars of 28 DIPs and counts the rest.
type AvatarGroupProps struct {
	// Max is the number of avatars shown before the rest are counted, 0
	// for 4.
	Max int
	// Size is the diameter of each avatar in DIPs, 0 for 28.
	Size float32
}

// AvatarGroup shows overlapping avatars named by names, and the number
// left out in a circle at their end. Clicking the count opens a popover
// listing every name. The group is named with its count for assistive
// technology.
func AvatarGroup(c *Context, names []string, p ...AvatarGroupProps) ui.Element {
	props := firstProp(p)
	t := c.Theme
	size := props.Size
	if size <= 0 {
		size = 28
	}
	max := props.Max
	if max <= 0 {
		max = 4
	}
	shown := names
	if len(shown) > max {
		shown = shown[:max]
	}
	rest := len(names) - len(shown)

	row := ui.Row(c.Context).AlignItems(ui.Center).Role(ui.RoleGroup).
		Label(fmt.Sprintf("%d people", len(names)))
	open := ui.Local(row, "fui.avatarGroup", func() bool { return false })
	var count ui.Element
	row.Children(func() {
		for i, name := range shown {
			ring := facepileRing(c, t)
			if i > 0 {
				ring.MarginStart(-8)
			}
			ring.Children(func() {
				Avatar(c, name, AvatarProps{Size: size})
			})
		}
		if rest > 0 {
			ring := facepileRing(c, t).MarginStart(-8)
			ring.Children(func() {
				count = ui.ButtonBase(c.Context).Size(size, size).Padding(0).
					Radius(t.R.Circular).Background(t.C.NeutralBackground3).
					Label(fmt.Sprintf("Show all %d people", len(names)))
				if count.Pressed() {
					count.Background(t.C.NeutralBackground5)
				}
				if count.Clicked() {
					*open = !*open
				}
				count.Children(func() {
					txt := t.T.Caption1.Apply(ui.Text(c.Context, "+"+strconv.Itoa(rest)))
					txt.FontWeight(WeightSemibold).TextColor(t.C.NeutralForeground1).SingleLine()
				})
			})
		}
	})
	if rest > 0 {
		Popover(c, count, open, func() {
			ui.Column(c.Context).Gap(6).Children(func() {
				for _, name := range names {
					ui.Row(c.Context).Gap(6).AlignItems(ui.Center).Children(func() {
						Avatar(c, name, AvatarProps{Size: 24})
						styledText(c, t.T.Caption1, name, t.C.NeutralForeground1).SingleLine()
					})
				}
			})
		})
	}
	return row
}

// RatingDisplayProps change how a rating display looks. The zero value is
// 20 DIP stars and no count.
type RatingDisplayProps struct {
	// Count is the number of ratings, shown in parentheses when above
	// zero.
	Count int
	// Size is the diameter of a star in DIPs, 0 for 20.
	Size float32
}

// RatingDisplay shows a rating as stars, the rounded value filled in the
// brand color and the rest outlined, then the value and its count. It is
// display only; Rating is the control a user sets.
func RatingDisplay(c *Context, value float64, max int, p ...RatingDisplayProps) ui.Element {
	props := firstProp(p)
	t := c.Theme
	size := props.Size
	if size <= 0 {
		size = 20
	}
	if max <= 0 {
		max = 5
	}
	filled := int(math.Round(value))
	text := strconv.FormatFloat(value, 'f', -1, 64)

	row := ui.Row(c.Context).Gap(2).AlignItems(ui.Center)
	row.Children(func() {
		for i := 0; i < max; i++ {
			if i < filled {
				ui.Icon(c.Context, Star).FontSize(size).TextColor(t.C.BrandForeground1)
				continue
			}
			ui.Icon(c.Context, StarOutline).FontSize(size).TextColor(t.C.NeutralStroke1)
		}
		styledText(c, t.T.Caption1, text, t.C.NeutralForeground2).MarginStart(4)
		if props.Count > 0 {
			styledText(c, t.T.Caption1, "("+strconv.Itoa(props.Count)+")", t.C.NeutralForeground2)
		}
	})
	return row
}

// InteractionTagProps change how an interaction tag looks or acts. The
// zero value is a tag whose text is not a button and which cannot be
// dismissed.
type InteractionTagProps struct {
	// Icon shows before the text, 12 DIPs wide.
	Icon *ui.SVG
	// OnClick runs when the tag's text is pressed or activated from the
	// keyboard.
	OnClick func()
	// SecondaryIcon adds a small action button at the tag's end showing
	// it.
	SecondaryIcon *ui.SVG
	// OnSecondary runs when the secondary action is pressed.
	OnSecondary func()
	// Dismissible adds a button dismissing the tag.
	Dismissible bool
	// OnDismiss runs when the tag is dismissed, or nil.
	OnDismiss func()
}

// InteractionTag creates a Fluent interaction tag: an optional icon, the
// text as a focusable button running OnClick, an optional secondary action
// and an optional dismiss button.
func InteractionTag(c *Context, text string, p ...InteractionTagProps) ui.Element {
	props := firstProp(p)
	t := c.Theme
	tag := ui.Row(c.Context).Height(24).Radius(t.R.Medium).
		Background(t.C.NeutralBackground3).AlignItems(ui.Center).Shrink(0)
	tag.Children(func() {
		main := ui.ButtonBase(c.Context).Height(24).Padding(0, 6).Gap(4).
			Radius(t.R.Medium).Label(text)
		if main.Hovered() || main.Pressed() {
			main.Background(t.C.NeutralBackground5)
		}
		if props.OnClick != nil {
			main.OnClick(props.OnClick)
		}
		main.Children(func() {
			if props.Icon != nil {
				ui.Icon(c.Context, props.Icon).FontSize(12).TextColor(t.C.NeutralForeground2)
			}
			styledText(c, t.T.Caption1, text, t.C.NeutralForeground1).SingleLine()
		})
		if props.SecondaryIcon != nil {
			secondary := ui.ButtonBase(c.Context).Size(20, 20).Padding(0).
				Radius(t.R.Small).Label("More options")
			if secondary.Hovered() || secondary.Pressed() {
				secondary.Background(t.C.NeutralBackground5)
			}
			if props.OnSecondary != nil {
				secondary.OnClick(props.OnSecondary)
			}
			secondary.Children(func() {
				ui.Icon(c.Context, props.SecondaryIcon).FontSize(12).TextColor(t.C.NeutralForeground2)
			})
		}
		if props.Dismissible {
			smallIconButton(c, "Dismiss "+text, Dismiss, 16, t.C.NeutralBackground5, props.OnDismiss)
		}
	})
	return tag
}

// AnchorButton creates a button that opens url, drawn as an outlined
// medium button and exposed to assistive technology as a link, with an
// icon after its label when External.
func AnchorButton(c *Context, label, url string, p ...LinkProps) ui.Element {
	props := firstProp(p)
	t := c.Theme
	e := ui.ButtonBase(c.Context).Height(32).Padding(0, 12).Gap(6).
		Radius(t.R.Medium).Label(label).Role(ui.RoleLink).
		Background(t.C.NeutralBackground1).Border(1, t.C.NeutralStroke1)
	switch {
	case e.Pressed():
		e.Background(t.C.NeutralBackground5)
	case e.Hovered():
		e.Background(t.C.NeutralBackground3)
	}
	e.OnClick(func() { c.OpenURL(url) })
	e.Children(func() {
		fg := t.C.NeutralForeground1
		styledText(c, t.T.Body1Strong, label, fg).SingleLine()
		if props.External {
			ui.Icon(c.Context, Open).FontSize(12).TextColor(fg)
		}
	})
	return e
}
