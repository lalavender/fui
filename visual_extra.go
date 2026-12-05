package fui

import (
	"strconv"
	"time"

	"github.com/egoist/mygo/ui"
)

// ScrollBarProps describe a scroll bar indicator. The zero value is a
// horizontal bar at the start with a thumb as long as the track.
type ScrollBarProps struct {
	// Fraction is how far the content is scrolled, from 0 at the start to
	// 1 at the end.
	Fraction float32
	// Visible is the share of the content that fits, from 0 to 1; 0 draws
	// a thumb as long as the track.
	Visible float32
	// Vertical draws the bar down the side of the content rather than
	// across the bottom of it.
	Vertical bool
	// Height is the bar's height: its length when vertical, its thickness
	// when horizontal. It fills the room it is given when zero.
	Height float32
}

// ScrollBar draws a Fluent scroll bar as a read-only indicator: a 6 DIP
// thumb, radius Circular, in NeutralStroke1 over a transparent track,
// placed by Fraction and sized by Visible. MyGo's own Scroll draws and
// handles its bars, so use this for a custom scroll surface that keeps its
// own offset, or as a static scroll position hint.
func ScrollBar(c *Context, p ...ScrollBarProps) ui.Element {
	props := ScrollBarProps{}
	if len(p) > 0 {
		props = p[0]
	}
	return scrollBar(c, props, 6, c.Theme.C.NeutralStroke1)
}

// ScrollIndicator draws the reference's thin scroll indicator: a 3 DIP
// NeutralForeground3 thumb over a transparent track, placed and sized by
// the same props as ScrollBar.
func ScrollIndicator(c *Context, p ...ScrollBarProps) ui.Element {
	props := ScrollBarProps{}
	if len(p) > 0 {
		props = p[0]
	}
	return scrollBar(c, props, 3, c.Theme.C.NeutralForeground3)
}

// scrollBar builds an indicator of the given thickness and thumb color.
func scrollBar(c *Context, props ScrollBarProps, thickness float32, thumbColor ui.Color) ui.Element {
	t := c.Theme
	visible := min(max(props.Visible, 0), 1)
	if visible <= 0 {
		visible = 1
	}
	// The thumb travels the track less its own length, so it stays inside.
	offset := min(max(props.Fraction, 0), 1) * (1 - visible) * 100
	height := thickness
	if props.Height > 0 {
		height = props.Height
	}

	track := ui.Box(c.Context)
	if props.Vertical {
		track.Width(thickness).Height(height)
		if props.Height <= 0 {
			track.FillHeight()
		}
	} else {
		track.FillWidth().Height(height)
	}
	track.Children(func() {
		thumb := ui.Box(c.Context).Absolute().Radius(t.R.Circular).Background(thumbColor)
		if props.Vertical {
			thumb.Width(thickness).Left(0).TopPercent(offset).
				HeightPercent(visible * 100).MinHeight(24)
			return
		}
		thumb.Height(height).Top(0).LeftPercent(offset).
			WidthPercent(visible * 100).MinWidth(24)
	})
	return track
}

// CarouselProps change how a carousel looks or moves. The zero value does
// not autoplay and shows no dots.
type CarouselProps struct {
	// LoopTime advances to the next slide every LoopTime while positive,
	// through the toolkit's animation, and never when zero.
	LoopTime time.Duration
	// ShowIndicator draws the row of dots under the slides.
	ShowIndicator bool
}

// carouselHeight is the height of a carousel's slide area.
const carouselHeight float32 = 260

// Carousel pages slides, of which *current is the one shown, in a
// full-width slide area with rounded corners and, when ShowIndicator is
// set, a row of 20 DIP dot buttons under it, each holding an 8 DIP dot,
// the current one BrandBackground and the rest NeutralStroke1. A click on
// a dot, or on an arrow at the edge of the slide area, moves *current.
// LoopTime > 0 turns the pages itself, keeping the frame's height so that
// the page under it does not jump.
func Carousel(c *Context, current *int, slides []func(), p ...CarouselProps) ui.Element {
	t := c.Theme
	props := CarouselProps{}
	if len(p) > 0 {
		props = p[0]
	}
	if len(slides) == 0 {
		return ui.Box(c.Context).FillWidth().Height(carouselHeight)
	}
	*current = max(0, min(*current, len(slides)-1))
	frame := ui.Column(c.Context).FillWidth().Gap(8)

	if props.LoopTime > 0 && len(slides) > 1 {
		// The loop runs once per slide: the build after the phase wraps
		// moves to the next slide, so a long frame does not skip one.
		phase := frame.Loop("fui.carousel", props.LoopTime, ui.Linear)
		last := ui.Local(frame, "fui.carousel.phase", func() float32 { return phase })
		if phase < *last {
			*current = (*current + 1) % len(slides)
		}
		*last = phase
	}

	frame.Children(func() {
		stage := ui.Box(c.Context).FillWidth().Height(carouselHeight).
			Radius(t.R.Large).Background(t.C.NeutralBackground1).Clip()
		stage.Children(func() {
			slides[*current]()
			arrow := func(icon *ui.SVG, label string, back bool, move func()) {
				disabled := *current == 0
				if !back {
					disabled = *current == len(slides)-1
				}
				e := IconButton(c, icon, label, ButtonProps{
					Appearance: AppearanceSecondary,
					Disabled:   disabled,
					OnClick:    move,
				})
				e.Absolute().Top(carouselHeight/2 - 16)
				if back {
					e.Left(8)
				} else {
					e.Right(8)
				}
			}
			arrow(ChevronLeft, "Previous slide", true, func() {
				*current = max(*current-1, 0)
			})
			arrow(ChevronRight, "Next slide", false, func() {
				*current = min(*current+1, len(slides)-1)
			})
		})
		if props.ShowIndicator {
			pageDots(c, current, len(slides), "Slide").FillWidth().Justify(ui.Center)
		}
	})
	return frame
}

// FlipViewProps change how a flip view looks. The zero value flips across,
// with the arrow buttons on the left and right edges.
type FlipViewProps struct {
	// Vertical puts the arrows at the top and bottom edges and moves the
	// page with Up and Down instead of Left and Right.
	Vertical bool
}

// flipViewHeight is the height of a flip view's page area.
const flipViewHeight float32 = 300

// FlipView flips through pages, of which *current is the one shown, with
// large previous and next buttons at the edges, a row of dots under them,
// and the keyboard: while the view or a control in it has the focus, Left
// and Right (Up and Down when Vertical) move a page. A click on a dot
// moves there too. It is one group named "Pages" for assistive technology.
func FlipView(c *Context, current *int, pages []func(), p ...FlipViewProps) ui.Element {
	t := c.Theme
	props := FlipViewProps{}
	if len(p) > 0 {
		props = p[0]
	}
	if len(pages) == 0 {
		return ui.Box(c.Context).FillWidth().Height(flipViewHeight)
	}
	*current = max(0, min(*current, len(pages)-1))
	frame := ui.Box(c.Context).FillWidth().Height(flipViewHeight).
		Role(ui.RoleGroup).Label("Pages").Focusable()

	frame.Children(func() {
		pages[*current]()
		arrow := func(icon *ui.SVG, label string, back bool, move func()) {
			disabled := *current == 0
			if !back {
				disabled = *current == len(pages)-1
			}
			button := func() ui.Element {
				return IconButton(c, icon, label, ButtonProps{
					Appearance: AppearanceSecondary,
					Size:       SizeLarge,
					Disabled:   disabled,
					OnClick:    move,
				}).Radius(t.R.Circular)
			}
			if props.Vertical {
				// The arrow sits in a full-width row, centered across it.
				bar := ui.Row(c.Context).Absolute().Left(0).Right(0).Height(40).Justify(ui.Center)
				if back {
					bar.Top(8)
				} else {
					bar.Bottom(8)
				}
				bar.Children(func() { button() })
				return
			}
			e := button()
			e.Absolute().Top(flipViewHeight/2 - 20)
			if back {
				e.Left(8)
			} else {
				e.Right(8)
			}
		}
		arrow(ChevronLeft, "Previous page", true, func() {
			*current = max(*current-1, 0)
		})
		arrow(ChevronRight, "Next page", false, func() {
			*current = min(*current+1, len(pages)-1)
		})
		pageDots(c, current, len(pages), "Page").Absolute().
			Left(0).Right(0).Bottom(8)
	})

	back, forth := ui.KeyLeft, ui.KeyRight
	if props.Vertical {
		back, forth = ui.KeyUp, ui.KeyDown
	}
	if frame.Shortcut(0, back) {
		*current = max(*current-1, 0)
	}
	if frame.Shortcut(0, forth) {
		*current = min(*current+1, len(pages)-1)
	}
	return frame
}

// pageDots is the row of page dots under a carousel or flip view: one 20
// DIP round button for each page, holding an 8 DIP dot, the current one
// BrandBackground and the rest NeutralStroke1. A click chooses its page.
func pageDots(c *Context, current *int, count int, noun string) ui.Element {
	t := c.Theme
	row := ui.Row(c.Context).Height(20).Gap(4).AlignItems(ui.Center)
	row.Children(func() {
		for i := range count {
			i := i
			dot := ui.ButtonBase(c.Context).Size(20, 20).Padding(0).Radius(t.R.Circular)
			dot.Label(noun + " " + strconv.Itoa(i+1))
			if dot.Clicked() {
				*current = i
			}
			dot.Children(func() {
				color := t.C.NeutralStroke1
				if i == *current {
					color = t.C.BrandBackground
				}
				ui.Box(c.Context).Size(8, 8).Radius(t.R.Circular).Background(color)
			})
		}
	})
	return row
}
