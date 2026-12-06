package fui

import (
	"strconv"
	"time"

	"github.com/egoist/mygo/ui"
)

// PipsPagerProps change how a pips pager looks. The zero value shows up to
// seven pips.
type PipsPagerProps struct {
	// MaxPips is how many pips show at once, seven when zero.
	MaxPips int
}

// PipsPager pages through count pages, of which *current is the one
// showing: previous and next chevron buttons with a row of 8 DIP pips
// between them, the pip of the chosen page 10 DIPs and BrandBackground.
// At most MaxPips pips show, the window of pips moving with the page. A
// click on a pip or on an arrow sets *current within 0..count-1, and the
// arrows are disabled at the ends. The group is named "Page" for assistive
// technology. The pager is the WinUI PipsPager.
func PipsPager(c *Context, current *int, count int, p ...PipsPagerProps) ui.Element {
	t := c.Theme
	props := PipsPagerProps{}
	if len(p) > 0 {
		props = p[0]
	}
	maxPips := props.MaxPips
	if maxPips <= 0 {
		maxPips = 7
	}
	row := ui.Row(c.Context).Height(24).Gap(4).AlignItems(ui.Center).
		Shrink(0).Role(ui.RoleGroup).Label("Page")
	if count <= 0 {
		return row
	}
	*current = max(0, min(*current, count-1))
	shown := min(maxPips, count)
	start := 0
	if count > shown {
		start = min(max(*current-shown/2, 0), count-shown)
	}

	arrow := func(icon *ui.SVG, name string, disabled bool, move func()) {
		IconButton(c, icon, name, ButtonProps{
			Appearance: AppearanceSubtle,
			Disabled:   disabled,
			OnClick:    move,
		})
	}
	row.Children(func() {
		arrow(ChevronLeft, "Previous page", *current == 0, func() {
			*current = max(*current-1, 0)
		})
		for i := range shown {
			page := start + i
			pip := ui.ButtonBase(c.Context).Size(20, 20).Padding(0).Radius(t.R.Circular)
			pip.Label("Page " + strconv.Itoa(page+1))
			if pip.Clicked() {
				*current = page
			}
			pip.Children(func() {
				size := float32(8)
				color := t.C.NeutralStroke1
				if page == *current {
					size = 10
					color = t.C.BrandBackground
				}
				ui.Box(c.Context).Size(size, size).Radius(t.R.Circular).Background(color)
			})
		}
		arrow(ChevronRight, "Next page", *current == count-1, func() {
			*current = min(*current+1, count-1)
		})
	})
	return row
}

// AnimatedIconProps change how an animated icon looks. The zero value is a
// 16 DIP icon.
type AnimatedIconProps struct {
	// Size is the icon's size in DIPs, 16 when zero.
	Size float32
}

// AnimatedIcon shows rest while the pointer is away, and animated, scaled
// in on hover and spinning on press, while it is over the icon. It is
// decorative; name it with Label on the returned element when it carries a
// meaning. The animation is the WinUI AnimatedIcon's.
func AnimatedIcon(c *Context, rest, animated *ui.SVG, p ...AnimatedIconProps) ui.Element {
	props := AnimatedIconProps{}
	if len(p) > 0 {
		props = p[0]
	}
	size := props.Size
	if size <= 0 {
		size = 16
	}
	box := ui.Box(c.Context).Size(size, size).Center().Shrink(0)
	active := box.Hovered() || box.Pressed()
	target := float32(0)
	if active {
		target = 1
	}
	progress := box.Animate("fui.animatedIcon", target, 140*time.Millisecond)
	box.Children(func() {
		icon := rest
		if active {
			icon = animated
		}
		if icon == nil {
			return
		}
		e := ui.Icon(c.Context, icon).FontSize(size)
		if active {
			scale := 0.8 + 0.2*progress
			e.Scale(scale, scale)
			if box.Pressed() {
				spin := box.Loop("fui.animatedIcon.spin", 800*time.Millisecond, ui.Linear)
				e.Rotate(spin * 360)
			}
		}
	})
	return box
}

// SelectorBarProps change how a selector bar looks. The zero value sizes
// each item to its label.
type SelectorBarProps struct {
	// EqualWidth gives every item the same share of the bar's width.
	EqualWidth bool
}

// SelectorBar creates the WinUI selector bar: a 36 DIP row of exclusive
// choices over content, each a 32 DIP pill, of which *selected is the one
// chosen. The items are Body1 in NeutralForeground2, NeutralBackground3
// under the pointer, and the chosen one NeutralBackground1 with a 1 DIP
// NeutralStroke1 border and an elevation shadow of 2. A click chooses an
// item, as do the arrows, Home and End while one has the keyboard focus,
// which the base keeps.
func SelectorBar(c *Context, selected *int, labels []string, p ...SelectorBarProps) ui.Element {
	t := c.Theme
	props := SelectorBarProps{}
	if len(p) > 0 {
		props = p[0]
	}
	tabs := ui.TabsBase(c.Context, selected, len(labels))
	list := tabs.List
	list.Height(36).Gap(4).AlignItems(ui.Center)
	if props.EqualWidth {
		list.FillWidth()
	}
	list.Children(func() {
		for i, label := range labels {
			chosen := i == *selected
			item := tabs.Tab(i).Height(32).Padding(0, 12).Radius(t.R.Medium)
			if props.EqualWidth {
				item.Grow(1)
			}
			switch {
			case chosen:
				item.Background(t.C.NeutralBackground1).Border(1, t.C.NeutralStroke1)
				t.Shadow(item, 2)
			case item.Hovered():
				item.Background(t.C.NeutralBackground3)
			}
			item.Children(func() {
				styledText(c, t.T.Body1, label, t.C.NeutralForeground2).SingleLine()
			})
		}
	})
	return list
}

// RepeatButton creates a button that repeats onRepeat: once on a click,
// and again every 120 ms while it is held down, the first repeat 400 ms
// after the press began. The repeats stop when the press ends or the
// button loses the focus. It is the WinUI RepeatButton.
func RepeatButton(c *Context, label string, onRepeat func(), p ...ButtonProps) ui.Element {
	type repeatState struct {
		since, next int64
		hadFocus    bool
		repeated    bool
	}
	e := Button(c, label, p...)
	st := ui.Local(e, "fui.repeatButton", func() repeatState { return repeatState{} })
	if e.Clicked() {
		if st.repeated {
			// The press already repeated: its release is no extra click.
			st.repeated = false
		} else if onRepeat != nil {
			onRepeat()
		}
	}
	now := c.Now().UnixMilli()
	held := e.Pressed()
	if held && st.hadFocus && !e.Focused() {
		held = false
	}
	if !held {
		st.since, st.next, st.hadFocus = 0, 0, false
		return e
	}
	if e.Focused() {
		st.hadFocus = true
	}
	if st.since == 0 {
		st.since, st.next = now, now+400
		st.repeated = false
	}
	if now >= st.next {
		if onRepeat != nil {
			onRepeat()
		}
		st.repeated = true
		st.next += 120
	}
	c.After(time.Duration(max(st.next-now, 1)) * time.Millisecond)
	return e
}

// ToggleSplitButton creates a split button whose leading half toggles
// *pressed and whose trailing chevron half opens a Fluent menu of items:
// one face and one border, the corners rounded on the outside only, the
// leading half in NeutralBackground3 with the border on while pressed, and
// a 1 DIP NeutralStroke2 line between the halves. Assistive technology
// sees the leading half checked while pressed. It is the WinUI
// ToggleSplitButton.
func ToggleSplitButton(c *Context, pressed *bool, label string, items []MenuItem, p ...MenuButtonProps) ui.Element {
	t := c.Theme
	props := menuButtonProps(p)
	row := ui.Row(c.Context).Height(32).AlignItems(ui.Stretch).
		Radius(t.R.Medium).Shrink(0).Role(ui.RoleGroup)
	open := ui.Local(row, menuOpenKey, func() bool { return false })

	bg, fg, stroke := buttonColors(t, ButtonProps{Appearance: props.Appearance, Disabled: props.Disabled}, false, false)
	hoverBg, _, _ := buttonColors(t, ButtonProps{Appearance: props.Appearance, Disabled: props.Disabled}, true, false)
	inner := t.R.Medium
	if stroke != ui.Transparent {
		inner = max(t.R.Medium-1, 0)
		row.Border(1, stroke)
	}
	row.Background(bg)
	row.Children(func() {
		act := ui.ButtonBase(c.Context).Padding(0, 12).Gap(6).TextColor(fg).
			Radius(inner, 0, 0, inner).Disabled(props.Disabled).DimDisabled(false).
			Label(label)
		act.Checked(*pressed)
		switch {
		case *pressed:
			act.Background(t.C.NeutralBackground3)
		case act.Hovered() && !props.Disabled:
			act.Background(hoverBg)
		}
		if act.Clicked() && !props.Disabled {
			*pressed = !*pressed
		}
		act.Children(func() {
			styledText(c, t.T.Body1Strong, label, fg)
		})
		ui.Box(c.Context).Width(1).Shrink(0).FillHeight().Background(t.C.NeutralStroke2)
		m := ui.MenuBase(c.Context, open)
		m.Trigger.Width(32).Padding(0, 0).Radius(0, inner, inner, 0).
			TextColor(fg).Label("More options").Disabled(props.Disabled).DimDisabled(false)
		if m.Trigger.Hovered() && !props.Disabled {
			m.Trigger.Background(hoverBg)
		}
		m.Trigger.Children(func() {
			ui.Icon(c.Context, ChevronDown).FontSize(14).TextColor(fg)
		})
		m.Popup(menuPopup(c, m, items))
	})
	return row
}

// GridViewProps change how a grid view looks. The zero value lays four
// cells of 120 by 100 DIPs per row.
type GridViewProps struct {
	// Cols is the number of cells in a row, four when zero.
	Cols int
	// CellWidth and CellHeight size a cell, 120 by 100 when zero.
	CellWidth, CellHeight float32
}

// GridView lays n items in a grid of Cols per row, each cell built by
// item, of which *selected is the one chosen. A cell is 120 by 100 DIPs,
// radius Medium, hovered in NeutralBackground3, and the chosen one
// NeutralBackground2 with a 2 DIP BrandStroke1 border. A click chooses a
// cell. Assistive technology sees a list of options, each saying whether
// it is chosen. It is the WinUI GridView.
func GridView(c *Context, n int, item func(i int), selected *int, p ...GridViewProps) ui.Element {
	t := c.Theme
	props := GridViewProps{}
	if len(p) > 0 {
		props = p[0]
	}
	cols := props.Cols
	if cols <= 0 {
		cols = 4
	}
	cellW, cellH := props.CellWidth, props.CellHeight
	if cellW <= 0 {
		cellW = 120
	}
	if cellH <= 0 {
		cellH = 100
	}
	grid := ui.Column(c.Context).Gap(8).Role(ui.RoleList)
	grid.Children(func() {
		for row := 0; row*cols < n; row++ {
			r := ui.Row(c.Context).Gap(8)
			r.Children(func() {
				for col := range cols {
					i := row*cols + col
					if i >= n {
						break
					}
					cell := ui.ButtonBase(c.Context).Width(cellW).Height(cellH).
						Padding(8).Radius(t.R.Medium).Role(ui.RoleOption).
						PositionInSet(i+1, n)
					chosen := selected != nil && i == *selected
					cell.Checked(chosen)
					switch {
					case chosen:
						cell.Background(t.C.NeutralBackground2).
							Border(2, t.C.BrandStroke1)
					case cell.Hovered():
						cell.Background(t.C.NeutralBackground3)
					}
					if cell.Clicked() && selected != nil {
						*selected = i
					}
					cell.Children(func() {
						if item != nil {
							item(i)
						}
					})
				}
			})
		}
	})
	return grid
}

// SwipeAction is one action a swipe control reveals: a caption, an icon,
// and what choosing it runs.
type SwipeAction struct {
	Label    string
	Icon     *ui.SVG
	OnSelect func()
}

// SwipeControlProps change how a swipe control looks. The zero value is a
// 64 DIP row revealing at most 160 DIPs of actions.
type SwipeControlProps struct {
	// Height is the row's height, 64 when zero.
	Height float32
	// RevealWidth is how far the body slides, 160 when zero.
	RevealWidth float32
}

// SwipeControl creates the WinUI swipe control: a row of Height DIPs whose
// body slides left as the pointer drags it, revealing action buttons at
// the right, each 40 DIPs wide and captioned, the last in the danger
// color. Let go past halfway, the row stays open; let go before it, the
// body snaps back. A click on an action runs its OnSelect and closes the
// row.
func SwipeControl(c *Context, actions []SwipeAction, body func(), p ...SwipeControlProps) ui.Element {
	t := c.Theme
	props := SwipeControlProps{}
	if len(p) > 0 {
		props = p[0]
	}
	height := props.Height
	if height <= 0 {
		height = 64
	}
	reveal := props.RevealWidth
	if reveal <= 0 {
		reveal = 160
	}
	row := ui.Box(c.Context).FillWidth().Height(height).Clip().
		Radius(t.R.Medium).Background(t.C.NeutralBackground1)
	if len(actions) == 0 {
		if body != nil {
			row.Children(body)
		}
		return row
	}
	type swipeState struct {
		offset  ui.Point
		settled bool
	}
	state := ui.Local(row, "fui.swipeControl", func() swipeState { return swipeState{} })
	offset := &state.offset
	row.Children(func() {
		acts := ui.Row(c.Context).Absolute().Top(0).Right(0).Height(height).Shrink(0)
		acts.Children(func() {
			for i, action := range actions {
				a := action
				a.OnSelect = func() {
					*offset = ui.Point{}
					state.settled = true
					if action.OnSelect != nil {
						action.OnSelect()
					}
				}
				swipeAction(c, a, height, i == len(actions)-1)
			}
		})
		slide := ui.Box(c.Context).Absolute().Top(0).Left(0).Right(0).Height(height).
			Background(t.C.NeutralBackground1)
		slide.Draggable(offset, ui.DraggableOptions{
			Axis:   ui.Horizontal,
			Bounds: &ui.Rect{X: -reveal, W: reveal},
		})
		// Once the pointer lets go, a body past halfway stays open and one
		// before it goes back, as the WinUI swipe control does.
		if slide.Dragging() {
			state.settled = false
		} else if !state.settled {
			if offset.X <= -reveal/2 {
				offset.X = -reveal
			} else if offset.X != 0 {
				*offset = ui.Point{}
			}
			state.settled = true
		}
		slide.Children(func() {
			if body != nil {
				body()
			}
		})
	})
	return row
}

// swipeAction draws one action of a swipe control: a 40 DIP button of the
// row's height, the icon over the caption, in the danger color when last.
func swipeAction(c *Context, action SwipeAction, height float32, danger bool) ui.Element {
	t := c.Theme
	bg, fg := t.C.NeutralBackground3, t.C.NeutralForeground1
	if danger {
		bg, fg = t.C.DangerSolid, t.C.NeutralBackground1
	}
	e := ui.ButtonBase(c.Context).Width(40).Height(height).Radius(0).
		Justify(ui.Center).AlignItems(ui.Center).Gap(2).
		Background(bg).TextColor(fg).Label(action.Label)
	if action.OnSelect != nil {
		e.OnClick(action.OnSelect)
	}
	e.Children(func() {
		if action.Icon != nil {
			ui.Icon(c.Context, action.Icon).FontSize(16).TextColor(fg)
		}
		styledText(c, t.T.Caption1, action.Label, fg).SingleLine()
	})
	return e
}

// AnimatedVisualPlayerProps change how a frame player looks. The zero
// value draws a frame at its own size.
type AnimatedVisualPlayerProps struct {
	// Width and Height size the player; a frame's own size when zero.
	Width, Height float32
}

// AnimatedVisualPlayer plays supplied raster frames, the Go stand-in for
// the WinUI AnimatedVisualPlayer. It does not parse Lottie or any other
// animation format: the app supplies the frames, as PNGs decoded into
// bitmaps.
type AnimatedVisualPlayer struct {
	Frames  []*ui.Bitmap
	FPS     float64
	Frame   int
	Playing bool
}

// PlayAnimatedVisual shows the current frame of player, advancing
// player.Frame one frame every 1/FPS seconds while Playing, 30 FPS when
// FPS is zero, and wrapping at the end; it asks the view for frames while
// it plays. It draws nothing while the player has no frames. This plays
// supplied raster frames and does not parse Lottie. Name it with Label on
// the returned element.
func PlayAnimatedVisual(c *Context, player *AnimatedVisualPlayer, p ...AnimatedVisualPlayerProps) ui.Element {
	props := AnimatedVisualPlayerProps{}
	if len(p) > 0 {
		props = p[0]
	}
	box := ui.Box(c.Context).Shrink(0)
	n := len(player.Frames)
	if n == 0 {
		return box
	}
	fps := player.FPS
	if fps <= 0 {
		fps = 30
	}
	period := time.Duration(float64(time.Second) / fps)
	player.Frame = ((player.Frame % n) + n) % n
	last := ui.Local(box, "fui.animatedVisual", func() time.Time { return time.Time{} })
	now := c.Now()
	if player.Playing {
		if last.IsZero() {
			*last = now
		} else if steps := int(now.Sub(*last) / period); steps > 0 {
			player.Frame = (player.Frame + steps) % n
			*last = last.Add(time.Duration(steps) * period)
		}
		c.AnimationFrame()
	} else {
		*last = time.Time{}
	}
	img := ui.Image(c.Context, player.Frames[player.Frame])
	if props.Width > 0 {
		img.Width(props.Width)
	}
	if props.Height > 0 {
		img.Height(props.Height)
	}
	return box
}
