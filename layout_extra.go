package fui

import (
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"
)

// emptyInbox is the mark of a StatusLayout with nothing to show: an open
// tray.
var emptyInbox = strokeIcon(`<path d="M3 11.5 5.5 4.5h9L17 11.5V16H3z"/><path d="M3 11.5h4l1 2h4l1-2h4"/>`)

// SplitLayoutProps change how a split layout looks. The zero value splits
// with the theme's neutral stroke as the handle.
type SplitLayoutProps struct {
	// HandleColor is the color of the 1 DIP line between the panes,
	// NeutralStroke1 when transparent.
	HandleColor ui.Color
}

// SplitLayout lays first and second side by side on ui.Split, a Fluent 1
// DIP handle between them that the user drags, or moves with the arrow
// keys while it has the keyboard focus, to resize the panes: split is the
// width of first, which the handle keeps 40 DIPs away from either edge.
// Each pane is built on the theme's face, so that the handle's color shows
// in that 1 DIP line alone.
//
//	sidebar := float32(240)
//	fui.SplitLayout(fc, &sidebar, app.files, app.editor).Fill()
func SplitLayout(c *Context, split *float32, first, second func(), p ...SplitLayoutProps) ui.Element {
	t := c.Theme
	props := SplitLayoutProps{}
	if len(p) > 0 {
		props = p[0]
	}
	line := props.HandleColor
	if line.A == 0 {
		line = t.C.NeutralStroke1
	}
	// SplitGap leaves the 1 DIP room between the panes unpainted by the
	// split's own line, so the split's face shows through it as the handle
	// in our color; hovering or dragging the handle still draws the accent.
	// The panes are given the theme's face, so the color shows only in that
	// 1 DIP line.
	pane := func(build func()) func() {
		return func() {
			face := ui.Box(c.Context).FillWidth().FillHeight().
				Background(t.C.NeutralBackground1)
			face.Children(build)
		}
	}
	e := ui.Split(c.Context, split, pane(first), pane(second))
	return e.SplitGap(1).Background(line)
}

// StaggeredLayoutProps change how a staggered layout looks. The zero value
// is a 240 DIP wide item, three columns and a 12 DIP gap.
type StaggeredLayoutProps struct {
	// ItemWidth is the width of an item, 240 when zero.
	ItemWidth float32
	// Columns is how many columns the items are split into, 3 when zero.
	Columns int
	// Gap is the space between items and between columns, 12 when zero.
	Gap float32
}

// StaggeredLayout lays items out as columns of equal width, each in its
// own Fluent face: radius Medium on NeutralBackground1. Item i goes to
// column i/ceil(len(items)/Columns), so the columns fill one after the
// other.
//
// MyGo lays a view out declaratively and does not measure its children
// while building it, so the distribution is column-first rather than by
// each item's measured height, as the QML reference packs them. Choose
// Columns to match the room the layout gets.
func StaggeredLayout(c *Context, items []func(), p ...StaggeredLayoutProps) ui.Element {
	t := c.Theme
	props := StaggeredLayoutProps{}
	if len(p) > 0 {
		props = p[0]
	}
	width := props.ItemWidth
	if width <= 0 {
		width = 240
	}
	gap := props.Gap
	if gap <= 0 {
		gap = 12
	}
	cols := props.Columns
	if cols <= 0 {
		cols = 3
	}
	if cols > len(items) {
		cols = len(items)
	}
	row := ui.Row(c.Context).Gap(gap).AlignItems(ui.Start)
	if cols == 0 {
		return row
	}
	per := (len(items) + cols - 1) / cols
	row.Children(func() {
		for col := range cols {
			stack := ui.Column(c.Context).Width(width).Gap(gap)
			stack.Children(func() {
				for i := col * per; i < min((col+1)*per, len(items)); i++ {
					cell := ui.Column(c.Context).Width(width).
						Radius(t.R.Medium).Background(t.C.NeutralBackground1)
					cell.Children(items[i])
				}
			})
		}
	})
	return row
}

// StatusMode is the state a StatusLayout shows.
type StatusMode int

const (
	// StatusLoading shows a spinner while the content is on its way.
	StatusLoading StatusMode = iota
	// StatusEmpty shows that there is nothing to show.
	StatusEmpty
	// StatusError shows that loading failed, with a retry.
	StatusError
	// StatusSuccess shows the content.
	StatusSuccess
)

// StatusLayoutProps change the words and the body of a status page. The
// zero value is a loading page and a retry that does nothing.
type StatusLayoutProps struct {
	// LoadingText is the line under the spinner, "Loading..." when empty.
	LoadingText string
	// EmptyText is the line under the empty mark, "Empty" when empty.
	EmptyText string
	// ErrorText is the line under the error mark, "Error" when empty.
	ErrorText string
	// RetryText is the retry button's label, "Reload" when empty.
	RetryText string
	// OnRetry runs when the retry button is pressed.
	OnRetry func()
	// Body builds the content shown in StatusSuccess.
	Body func()
}

// StatusLayout fills its place with the page of mode: a centered spinner
// and LoadingText, an empty mark and EmptyText, an error mark, ErrorText
// and a retry button, or Body on success. It is at least 280 DIPs high, so
// that the state holds its place as the page switches.
func StatusLayout(c *Context, mode StatusMode, p ...StatusLayoutProps) ui.Element {
	t := c.Theme
	props := StatusLayoutProps{}
	if len(p) > 0 {
		props = p[0]
	}
	page := ui.Column(c.Context).FillWidth().MinHeight(280).
		Justify(ui.Center).AlignItems(ui.Center).Gap(12)
	switch mode {
	case StatusLoading:
		page.Children(func() {
			Spinner(c, SpinnerProps{Size: 32})
			styledText(c, t.T.Body1, firstNonEmpty(props.LoadingText, "Loading..."), t.C.NeutralForeground2)
		})
	case StatusEmpty:
		page.Children(func() {
			ui.Icon(c.Context, emptyInbox).FontSize(40).TextColor(t.C.NeutralForeground3)
			styledText(c, t.T.Body1Strong, firstNonEmpty(props.EmptyText, "Empty"), t.C.NeutralForeground2)
		})
	case StatusError:
		page.Children(func() {
			ui.Icon(c.Context, ErrorCircle).FontSize(40).TextColor(t.C.DangerForeground)
			styledText(c, t.T.Body1Strong, firstNonEmpty(props.ErrorText, "Error"), t.C.NeutralForeground1)
			Button(c, firstNonEmpty(props.RetryText, "Reload"), ButtonProps{
				Appearance: AppearanceTransparent,
				OnClick:    props.OnRetry,
			})
		})
	default:
		page.Children(props.Body)
	}
	return page
}

// TimelineItem is one entry of a Timeline: a title, a time and a body,
// each optional but the title.
type TimelineItem struct {
	// Title is the entry's heading.
	Title string
	// Time is the moment it happened, shown beside the title.
	Time string
	// Body is the entry's text, under the title.
	Body string
}

// TimelineProps change how a timeline looks. The zero value draws the line
// in NeutralStroke3.
type TimelineProps struct {
	// LineColor is the color of the line joining the dots.
	LineColor ui.Color
}

// Timeline lists items top to bottom as a Fluent timeline: a 2 DIP line
// through 10 DIP brand dots, each entry a title with its time, and its
// body under them, 16 DIPs apart.
func Timeline(c *Context, items []TimelineItem, p ...TimelineProps) ui.Element {
	t := c.Theme
	props := TimelineProps{}
	if len(p) > 0 {
		props = p[0]
	}
	lineColor := props.LineColor
	if lineColor.A == 0 {
		lineColor = t.C.NeutralStroke3
	}
	box := ui.Box(c.Context).FillWidth()
	box.Children(func() {
		// The line runs the whole height of the entries, behind the dots.
		line := ui.Box(c.Context).Absolute().Left(4).Top(6).Bottom(6).Width(2)
		line.Background(lineColor)
		list := ui.Column(c.Context).FillWidth().Gap(16)
		list.Children(func() {
			for _, item := range items {
				row := ui.Row(c.Context).FillWidth().Gap(12).AlignItems(ui.Start)
				row.Children(func() {
					ui.Box(c.Context).Width(10).Height(10).Radius(t.R.Circular).
						Background(t.C.BrandBackground).Margin(5, 0, 0, 0)
					ui.Column(c.Context).Grow(1).Gap(2).Children(func() {
						ui.Row(c.Context).FillWidth().Gap(8).AlignItems(ui.Center).Children(func() {
							styledText(c, t.T.Body1Strong, item.Title, t.C.NeutralForeground1).
								SingleLine().Grow(1)
							if item.Time != "" {
								styledText(c, t.T.Caption1, item.Time, t.C.NeutralForeground3)
							}
						})
						if item.Body != "" {
							styledText(c, t.T.Body1, item.Body, t.C.NeutralForeground2)
						}
					})
				})
			}
		})
	})
	return box
}

// TourStep is one stop of a Tour: the element it points at, and what the
// callout says about it.
type TourStep struct {
	// Target is the element the callout sits beside. A step without one
	// shows its callout centered over the backdrop.
	Target ui.Element
	// Title heads the callout.
	Title string
	// Body is the callout's text.
	Body string
}

// TourState is where a Tour is: whether it shows, and the step it is on.
type TourState struct {
	// Open draws the tour while true; Done, Close and leaving it set it
	// to false.
	Open bool
	// Index is the step shown, from 0.
	Index int
}

// Tour walks the user through steps while s.Open is true: a dimmed
// backdrop over the window, and a callout beside the current step's
// Target with its title, body, a close button, and Previous and
// Next (Done on the last step). Moving between steps changes s.Index
// only; Done and the close button set s.Open to false, as do Escape and a
// press outside the callout. It returns the callout, or the zero element
// while closed.
func Tour(c *Context, s *TourState, steps []TourStep) ui.Element {
	if s == nil || !s.Open || len(steps) == 0 {
		return ui.Element{}
	}
	t := c.Theme
	if s.Index < 0 {
		s.Index = 0
	}
	if s.Index >= len(steps) {
		s.Index = len(steps) - 1
	}
	step := steps[s.Index]
	last := s.Index == len(steps)-1
	popover := func(panel ui.Element) {
		panel.Width(320).Padding(16).Gap(12).Margin(8).Radius(t.R.Large).
			Background(t.C.NeutralBackground1).Border(1, t.C.NeutralStroke2)
		t.Shadow(panel, 16)
		panel.Children(func() {
			ui.Row(c.Context).Gap(8).AlignItems(ui.Start).Children(func() {
				styledText(c, t.T.Subtitle1, step.Title, t.C.NeutralForeground1).Grow(1)
				IconButton(c, Dismiss, "Close tour", ButtonProps{
					Appearance: AppearanceSubtle,
					Size:       SizeSmall,
					OnClick:    func() { s.Open = false },
				})
			})
			if step.Body != "" {
				styledText(c, t.T.Body1, step.Body, t.C.NeutralForeground2)
			}
			ui.Row(c.Context).Gap(8).Justify(ui.End).Children(func() {
				if s.Index > 0 && Button(c, "Previous").Clicked() {
					s.Index--
				}
				label := "Next"
				if last {
					label = "Done"
				}
				if Button(c, label, ButtonProps{Appearance: AppearancePrimary}).Clicked() {
					if last {
						s.Open = false
					} else {
						s.Index++
					}
				}
			})
		})
	}
	var panel ui.Element
	if step.Target.ID() == 0 {
		// Without a target there is nothing to anchor to, so the dialog
		// base gives the dim, the centering and the dismissal.
		panel = ui.DialogBase(c.Context, &s.Open, func(backdrop, panel ui.Element) {
			backdrop.Background(t.C.Backdrop)
			popover(panel)
		})
		return panel
	}
	ui.Overlay(c.Context, func() {
		ui.Box(c.Context).Absolute().Left(0).Top(0).Right(0).Bottom(0).
			Background(t.C.Backdrop)
		panel = ui.PopoverBase(c.Context, step.Target, &s.Open, popover)
	})
	return panel
}

// PivotItem is one page of a Pivot: the title of its header, and the body
// shown while it is the page chosen.
type PivotItem struct {
	// Title names the item in its header.
	Title string
	// Body builds the item's content while it is chosen.
	Body func()
}

// Pivot creates a Fluent pivot over labels: tab headers with the underline
// look of Tabs, of which a click, or the arrow keys from the keyboard,
// chooses one, and the content built under them. content builds for
// whichever tab is chosen, reading *current; pass nil for a header-only
// pivot.
func Pivot(c *Context, current *int, labels []string, content func()) ui.Element {
	return pivot(c, current, labels, content)
}

// PivotItems creates a Fluent pivot over items, showing the header titles
// and, under them, the body of the item chosen. Go has no overloading, so
// it stands beside Pivot, which takes plain labels; the two differ only in
// how the content is given.
func PivotItems(c *Context, current *int, items []PivotItem, p ...TabsProps) ui.Element {
	labels := make([]string, len(items))
	for i := range items {
		labels[i] = items[i].Title
	}
	return pivot(c, current, labels, func() {
		if *current >= 0 && *current < len(items) && items[*current].Body != nil {
			items[*current].Body()
		}
	}, p...)
}

func pivot(c *Context, current *int, labels []string, content func(), p ...TabsProps) ui.Element {
	col := ui.Column(c.Context).FillWidth().Gap(16)
	// The tabs clamp current before the content reads it.
	col.Children(func() {
		Tabs(c, current, labels, p...)
	})
	if content != nil {
		col.Children(content)
	}
	return col
}

// TabViewTab is one tab of a TabView: its title, whether it closes, and
// what its page builds.
type TabViewTab struct {
	// Title names the tab.
	Title string
	// Closable shows a close button on the tab.
	Closable bool
	// Body builds the page while the tab is chosen.
	Body func()
}

// TabViewState is a TabView's tabs and the one chosen among them.
type TabViewState struct {
	// Current is the index of the tab chosen; a TabView clamps it to a
	// tab that exists.
	Current int
	// Tabs are the tabs, left to right.
	Tabs []TabViewTab
}

// TabView creates a Fluent tab view: a 40 DIP header row of tabs, each
// taking a hover face and the chosen one NeutralBackground1 with a 2 DIP
// brand line under it, a close button on a closable tab, and a plus button
// after them that appends a closable "New tab" and chooses it. Closing a
// tab takes it out and clamps Current to a tab that is left; the chosen
// tab's Body builds below the header.
func TabView(c *Context, s *TabViewState) ui.Element {
	if s == nil {
		return ui.Element{}
	}
	t := c.Theme
	if n := len(s.Tabs); n == 0 {
		s.Current = 0
	} else {
		s.Current = max(0, min(s.Current, n-1))
	}
	col := ui.Column(c.Context).FillWidth()
	col.Children(func() {
		header := ui.Row(c.Context).Height(40).FillWidth().AlignItems(ui.Center).
			BorderWidth(0, 0, 1, 0).BorderColor(t.C.NeutralStroke2).
			Role(ui.RoleTabList).Label("Tabs")
		header.Children(func() {
			for i := range s.Tabs {
				i := i
				tab := s.Tabs[i]
				chosen := i == s.Current
				e := ui.ButtonBase(c.Context).Height(40).Padding(0, 12).Gap(6).
					Radius(t.R.Large, t.R.Large, 0, 0).
					BorderWidth(0, 0, 2, 0).BorderColor(ui.Transparent)
				e.Role(ui.RoleTab).AccessSelected(chosen)
				if chosen {
					e.Background(t.C.NeutralBackground1).BorderColor(t.C.BrandStroke1)
				} else if e.Hovered() {
					e.Background(t.C.NeutralBackground3)
				}
				if e.Clicked() {
					s.Current = i
				}
				e.Children(func() {
					style, fg := t.T.Body1, t.C.NeutralForeground2
					if chosen {
						style, fg = t.T.Body1Strong, t.C.NeutralForeground1
					}
					style.Apply(ui.Text(c.Context, tab.Title)).SingleLine().TextColor(fg)
					if tab.Closable {
						IconButton(c, Dismiss, "Close "+tab.Title, ButtonProps{
							Appearance: AppearanceSubtle,
							Size:       SizeSmall,
							OnClick:    func() { closeTab(s, i) },
						})
					}
				})
			}
			IconButton(c, Add, "Add tab", ButtonProps{
				Appearance: AppearanceSubtle,
				OnClick: func() {
					s.Tabs = append(s.Tabs, TabViewTab{Title: "New tab", Closable: true})
					s.Current = len(s.Tabs) - 1
				},
			})
		})
		if s.Current >= 0 && s.Current < len(s.Tabs) && s.Tabs[s.Current].Body != nil {
			rect := ui.Column(c.Context).FillWidth().Padding(12)
			rect.Children(s.Tabs[s.Current].Body)
		}
	})
	return col
}

// closeTab takes tab i out of s and keeps Current on a tab that is left.
func closeTab(s *TabViewState, i int) {
	if i < 0 || i >= len(s.Tabs) {
		return
	}
	s.Tabs = append(s.Tabs[:i], s.Tabs[i+1:]...)
	if i < s.Current {
		s.Current--
	}
	if s.Current >= len(s.Tabs) {
		s.Current = len(s.Tabs) - 1
	}
	s.Current = max(s.Current, 0)
}

// PaginationProps change how a pagination looks. The zero value is a
// single page without a page field.
type PaginationProps struct {
	// PageCount is how many pages there are, at least one.
	PageCount int
	// Editable adds a text field that jumps to a typed page.
	Editable bool
}

// Pagination creates a Fluent pagination: previous and next buttons, the
// page numbers around *current with an ellipsis for the gaps, at most
// seven of them, the page chosen filled with BrandBackground, and, when
// Editable, a text field for a page number. The numbers are shown one
// based; *current holds the zero based index and is clamped to a page that
// exists.
func Pagination(c *Context, current *int, p ...PaginationProps) ui.Element {
	t := c.Theme
	props := PaginationProps{}
	if len(p) > 0 {
		props = p[0]
	}
	count := props.PageCount
	if count < 1 {
		count = 1
	}
	*current = max(0, min(*current, count-1))

	row := ui.Row(c.Context).Gap(4).AlignItems(ui.Center).
		Role(ui.RoleNavigation).Label("Pagination")
	row.Children(func() {
		IconButton(c, ChevronLeft, "Previous page", ButtonProps{
			Appearance: AppearanceSubtle,
			Disabled:   *current == 0,
			OnClick:    func() { *current = max(*current-1, 0) },
		})
		for _, page := range pageWindow(*current, count) {
			if page == 0 {
				box := ui.Box(c.Context).Width(24).Height(32).Center()
				box.Children(func() {
					styledText(c, t.T.Body1, "…", t.C.NeutralForeground3)
				})
				continue
			}
			num := page
			chosen := num-1 == *current
			b := ui.ButtonBase(c.Context).Width(32).Height(32).Radius(t.R.Medium)
			if chosen {
				b.Background(t.C.BrandBackground).TextColor(t.C.BrandText)
			} else if b.Hovered() {
				b.Background(t.C.NeutralBackground3)
			}
			if b.Clicked() {
				*current = num - 1
			}
			b.Children(func() {
				fg := t.C.NeutralForeground1
				if chosen {
					fg = t.C.BrandText
				}
				styledText(c, t.T.Body1, strconv.Itoa(num), fg)
			})
		}
		IconButton(c, ChevronRight, "Next page", ButtonProps{
			Appearance: AppearanceSubtle,
			Disabled:   *current == count-1,
			OnClick:    func() { *current = min(*current+1, count-1) },
		})
		if props.Editable {
			// The field follows the page, and a page typed into it moves
			// the choice.
			text := ui.Local(row, "fui.pagination.page", func() string { return strconv.Itoa(*current + 1) })
			shown := ui.Local(row, "fui.pagination.shown", func() int { return *current })
			if *shown != *current {
				*shown = *current
				*text = strconv.Itoa(*current + 1)
			}
			field := Input(c, text, InputProps{
				Placeholder: "Page",
				OnChanged: func(v string) {
					n, err := strconv.Atoi(strings.TrimSpace(v))
					if err != nil {
						return
					}
					*current = max(0, min(n-1, count-1))
				},
			})
			field.Width(64).Label("Page number")
		}
	})
	return row
}

// pageWindow returns the page numbers shown around a current page, 0
// standing for an ellipsis in a gap. It never lists more than seven
// numbers.
func pageWindow(current, count int) []int {
	if count <= 7 {
		pages := make([]int, count)
		for i := range pages {
			pages[i] = i + 1
		}
		return pages
	}
	switch {
	case current < 4:
		return []int{1, 2, 3, 4, 5, 0, count}
	case current > count-5:
		return []int{1, 0, count - 4, count - 3, count - 2, count - 1, count}
	default:
		return []int{1, 0, current, current + 1, current + 2, 0, count}
	}
}
