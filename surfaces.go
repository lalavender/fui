package fui

import (
	"github.com/egoist/mygo/ui"
)

// AcrylicProps change how an acrylic panel looks. The zero value is the
// Fluent acrylic tint, with no blur and no grain.
type AcrylicProps struct {
	// Tint is the color the acrylic leans toward, transparent for the
	// panel's own neutral background.
	Tint ui.Color
	// TintOpacity is how far it leans toward Tint, 0.7 when zero.
	TintOpacity float32
	// Blur blurs what the panel draws, in DIPs, 0 for a sharp panel.
	Blur float32
	// Noise lays a faint grain over the panel, as acrylic has.
	Noise bool
}

// Acrylic creates a translucent panel of the Fluent acrylic color, a
// NeutralBackground1 tinted toward Tint, with a hairline border, the large
// radius and 8 DIPs of padding. MyGo cannot sample the desktop behind an
// in-window panel, so this tints the Fluent acrylic color rather than
// blurring what is behind it; a window-level material comes from
// mygo.Vibrancy, and Blur blurs what the panel itself draws.
func Acrylic(c *Context, body func(), p ...AcrylicProps) ui.Element {
	props := firstProp(p)
	t := c.Theme
	radius := t.R.Large

	opacity := props.TintOpacity
	if opacity <= 0 {
		opacity = 0.7
	}
	face := t.C.NeutralBackground1
	if props.Tint != ui.Transparent {
		face = mixColor(face, props.Tint, opacity)
	}
	// Glass shows a little of what sits behind it.
	face = withAlpha(face, 0.85)

	e := ui.Column(c.Context).Padding(8).Radius(radius).Background(face)
	e.Border(1, t.C.NeutralStroke2).ClipInset(0, 0, 0, 0, radius)
	if props.Blur > 0 {
		e = e.Blur(props.Blur)
	}
	e.Children(func() {
		if props.Noise {
			acrylicGrain(c)
		}
		if body != nil {
			body()
		}
	})
	return e
}

// acrylicGrain lays the faint grain of an acrylic panel over the box it is
// built in, clipped by the panel's rounded corners.
func acrylicGrain(c *Context) {
	t := c.Theme
	speck := withAlpha(t.C.NeutralForeground1, 0.05)
	e := ui.Box(c.Context).Absolute().Top(0).Right(0).Bottom(0).Left(0)
	e.Draw(func(p *ui.Painter, r ui.Rect) {
		// ponytail: a lattice of specks stands in for the reference's
		// tiled noise.png, which needs a texture; swap it for a grain
		// material when the toolkit has one.
		const step = 6
		dot := ui.Rect{W: 1, H: 1}
		for y := r.Y + 1; y < r.Y+r.H; y += step {
			for x := r.X + 1; x < r.X+r.W; x += step {
				if (int(x)+int(y)*3)%5 != 0 {
					continue
				}
				dot.X, dot.Y = x, y
				p.Fill(dot, speck, 0)
			}
		}
	})
}

// Shadow wraps body in an element casting one of Fluent's elevation
// shadows, its corners rounded at the large radius, and nothing painted
// behind the body, so that what body builds floats. Depth is the token's
// number: 2, 4, 8, 16, 28 or 64.
func Shadow(c *Context, depth float32, body func()) ui.Element {
	t := c.Theme
	e := ui.Column(c.Context).Radius(t.R.Large)
	e = t.Shadow(e, depth)
	e.Children(body)
	return e
}

// ClipProps change how a clip rounds the corners of what it holds. The
// zero value rounds them at the medium radius.
type ClipProps struct {
	// Radius rounds the corners in DIPs, 0 for the medium radius.
	Radius float32
}

// Clip clips body to a box with rounded corners, so that a picture or a
// list inside it cannot spill over them.
func Clip(c *Context, body func(), p ...ClipProps) ui.Element {
	props := firstProp(p)
	radius := props.Radius
	if radius <= 0 {
		radius = c.Theme.R.Medium
	}
	e := ui.Box(c.Context).ClipInset(0, 0, 0, 0, radius)
	e.Children(body)
	return e
}

// FocusRectangleProps change how a focus rectangle looks. The zero value
// rings the box from outside, 2 DIPs out.
type FocusRectangleProps struct {
	// Radius rounds the ring's corners in DIPs, 0 for the medium radius.
	Radius float32
	// Inset draws the ring just inside the box instead of outside it.
	Inset bool
}

// FocusRectangle draws the Fluent focus rectangle, a 2 DIP BrandStroke1
// ring, around body while something in body has the focus, so that a
// control of one's own rings its whole box rather than the part that
// takes the focus. A click on a focusable control inside it shows the
// ring, as Tab does.
func FocusRectangle(c *Context, body func(), p ...FocusRectangleProps) ui.Element {
	props := firstProp(p)
	t := c.Theme
	radius := props.Radius
	if radius <= 0 {
		radius = t.R.Medium
	}
	// A control of its own, as wide as body.
	box := ui.Box(c.Context).AlignSelf(ui.Start).AlignItems(ui.Center)
	box.Children(body)

	// Read once, as every element of the toolkit reads its state.
	if !box.FocusWithin() {
		return box
	}
	off := float32(2)
	if props.Inset {
		off = -2
	}
	const width = float32(2)
	box.DrawOver(func(p *ui.Painter, r ui.Rect) {
		// The stroke paints inside its rounded rectangle, so the box of
		// the ring is off+width outside the element's.
		out := off + width
		ring := ui.Rect{X: r.X - out, Y: r.Y - out, W: r.W + 2*out, H: r.H + 2*out}
		p.Stroke(ring, t.C.BrandStroke1, radius+out, width)
	})
	return box
}

// FrameProps change how a frame looks. The zero value is a raised panel
// with 12 DIPs of padding.
type FrameProps struct {
	// Color is the face, NeutralBackground1 when transparent.
	Color ui.Color
	// Border is the hairline, NeutralStroke1 when transparent.
	Border ui.Color
	// Radius rounds the corners, the medium radius when zero.
	Radius float32
	// Padding is the room inside the frame, 12 when zero.
	Padding float32
}

// Frame creates a Fluent frame: the neutral face of a page, a hairline
// border and rounded corners, holding body.
func Frame(c *Context, body func(), p ...FrameProps) ui.Element {
	props := firstProp(p)
	t := c.Theme
	radius := props.Radius
	if radius <= 0 {
		radius = t.R.Medium
	}
	pad := props.Padding
	if pad <= 0 {
		pad = 12
	}
	face, stroke := props.Color, props.Border
	if face == ui.Transparent {
		face = t.C.NeutralBackground1
	}
	if stroke == ui.Transparent {
		stroke = t.C.NeutralStroke1
	}
	e := ui.Column(c.Context).Padding(pad).Radius(radius).Background(face)
	e.Border(1, stroke)
	e.Children(body)
	return e
}

// ControlBackgroundProps change how the surface behind a control looks.
// The zero value is a resting 32 DIP surface.
type ControlBackgroundProps struct {
	// Radius rounds the corners, the medium radius when zero.
	Radius float32
	// Color is the face, NeutralBackground1 when transparent. Hover and
	// press change it for the theme's faces.
	Color ui.Color
	// Shadow lifts the surface off the page.
	Shadow bool
}

// ControlBackground creates the surface behind a control: at least 32
// DIPs high, with a hairline border, rounded corners, the hover and
// pressed faces of the theme, and its content centered with 8 DIPs of
// horizontal padding.
func ControlBackground(c *Context, body func(), p ...ControlBackgroundProps) ui.Element {
	props := firstProp(p)
	t := c.Theme
	radius := props.Radius
	if radius <= 0 {
		radius = t.R.Medium
	}
	face := props.Color
	if face == ui.Transparent {
		face = t.C.NeutralBackground1
	}
	box := ui.Row(c.Context).MinHeight(32).Padding(0, 8).Gap(6).Radius(radius)
	box.AlignItems(ui.Center).Justify(ui.Center)
	if box.Hovered() {
		face = t.C.NeutralBackground3
	}
	if box.Pressed() {
		face = t.C.NeutralBackground5
	}
	box.Background(face).Border(1, t.C.NeutralStroke1)
	if props.Shadow {
		t.Shadow(box, 4)
	}
	box.Children(body)
	return box
}

// TextBoxBackground creates the shell of a Fluent text field: at least 32
// DIPs high, rounded at the medium radius, with 10 DIPs of horizontal
// padding and the border of the field's state, a 2 DIP bottom border
// while it is focused. It is for an input that brings its own text
// element, as a search field with a leading icon.
func TextBoxBackground(c *Context, body func(), focused, disabled, invalid bool) ui.Element {
	t := c.Theme
	box := ui.Box(c.Context).MinHeight(32).Padding(0, 10).Radius(t.R.Medium)
	box.Justify(ui.Center)
	box.Children(func() {
		if body != nil {
			body()
		}
		styleFieldBox(box, t, invalid, disabled, focused)
	})
	return box
}

// ControlProps change how a control surface looks or acts. The zero value
// is an enabled, unnamed surface.
type ControlProps struct {
	// Label names the control for assistive technology.
	Label string
	// Disabled grays it out and keeps the keys off it.
	Disabled bool
}

// Control creates a focusable surface for a control that draws itself: 32
// DIPs high, rounded at the medium radius, with the subtle hover face of a
// tool button, named by Label for assistive technology. Ask the returned
// element's Clicked and Hovered as for any button.
func Control(c *Context, body func(), p ...ControlProps) ui.Element {
	props := firstProp(p)
	t := c.Theme
	e := ui.ButtonBase(c.Context).Height(32).Padding(0, 8).Gap(6).Radius(t.R.Medium)
	e.AlignItems(ui.Center).Disabled(props.Disabled)
	if !props.Disabled {
		if e.Hovered() {
			e.Background(t.C.NeutralBackground3)
		}
		if e.Pressed() {
			e.Background(t.C.NeutralBackground5)
		}
	}
	if props.Label != "" {
		e.Label(props.Label)
	}
	e.Children(body)
	return e
}

// GroupBoxProps change how a group box looks. The zero value rounds its
// corners at the large radius.
type GroupBoxProps struct {
	// Radius rounds the border box, the large radius when zero.
	Radius float32
}

// GroupBox creates a Fluent group box: title above a hairline box of the
// large radius and 12 DIPs of padding, which holds body.
func GroupBox(c *Context, title string, body func(), p ...GroupBoxProps) ui.Element {
	props := firstProp(p)
	t := c.Theme
	radius := props.Radius
	if radius <= 0 {
		radius = t.R.Large
	}
	col := ui.Column(c.Context).Gap(8)
	col.Children(func() {
		Subtitle1(c, title)
		box := ui.Column(c.Context).Padding(12).Radius(radius)
		box.Border(1, t.C.NeutralStroke2)
		if body != nil {
			box.Children(body)
		}
	})
	return col
}

// ExpanderProps change how an expander looks. The zero value has no hint
// under its title.
type ExpanderProps struct {
	// Hint is a caption under the title, as the summary of what opening
	// it shows.
	Hint string
}

// Expander creates a disclosure in the Fluent style: a 40 DIP header
// titled in Body1Strong with a chevron that turns as it opens and a hover
// face, and below it the body while *open is true. A click on the header,
// or Enter or Space while it has the focus, toggles *open.
func Expander(c *Context, title string, open *bool, body func(), p ...ExpanderProps) ui.Element {
	props := firstProp(p)
	t := c.Theme
	col := ui.Column(c.Context).FillWidth()
	col.Children(func() {
		parts := ui.CollapsibleBase(c.Context, open)
		header := parts.Trigger.Height(40).FillWidth().Padding(0, 12).Gap(8).Radius(t.R.Medium)
		header.AlignItems(ui.Center)
		if header.Hovered() {
			header.Background(t.C.NeutralBackground3)
		}
		header.Children(func() {
			ui.Column(c.Context).Gap(0).Justify(ui.Center).Grow(1).Children(func() {
				styledText(c, t.T.Body1Strong, title, t.C.NeutralForeground1).SingleLine()
				if props.Hint != "" {
					styledText(c, t.T.Caption1, props.Hint, t.C.NeutralForeground3).SingleLine()
				}
			})
			// Pointing down while open, up while closed.
			ui.Icon(c.Context, ChevronDown).FontSize(16).Rotate(180 * (1 - parts.Progress()))
		})
		parts.Panel(func() {
			inner := ui.Column(c.Context).Gap(8)
			if body != nil {
				inner.Children(body)
			}
		}).Padding(0, 12, 12)
	})
	return col
}

// SheetProps change how a sheet looks. The zero value is 520 DIPs wide.
type SheetProps struct {
	// Width is the panel's width, 520 when zero.
	Width float32
}

// Sheet creates a Fluent bottom sheet over the window while *open is true:
// a panel anchored to the bottom edge, 520 DIPs wide unless Width says
// otherwise, no taller than 80% of the window, with the top corners of
// the extra-large radius, a title, a dismiss button and a body that
// scrolls if it is long. Escape, the dismiss button and a press on the
// backdrop set *open to false. It returns the panel, or the zero element
// while closed.
func Sheet(c *Context, open *bool, title string, body func(), p ...SheetProps) ui.Element {
	props := firstProp(p)
	t := c.Theme
	width := props.Width
	if width <= 0 {
		width = 520
	}
	panel := ui.DialogBase(c.Context, open, func(backdrop, panel ui.Element) {
		backdrop.Background(t.C.Backdrop).Justify(ui.End)
		panel.Width(width).MaxHeightPercent(80).Padding(20).Gap(16).
			Radius(t.R.XLarge, t.R.XLarge, 0, 0).
			Background(t.C.NeutralBackground1).Label(title)
		t.Shadow(panel, 64)
		panel.Children(func() {
			ui.Row(c.Context).Gap(8).AlignItems(ui.Center).Children(func() {
				styledText(c, t.T.Title2, title, t.C.NeutralForeground1).Grow(1)
				if IconButton(c, Dismiss, "Close", ButtonProps{Appearance: AppearanceSubtle}).Clicked() {
					*open = false
				}
			})
			if body != nil {
				ui.Scroll(c.Context).Grow(1).Shrink(1).Children(body)
			}
		})
	})
	return panel
}

// LoaderProps change what a loader says while it covers a box. The zero
// value shows only the spinner.
type LoaderProps struct {
	// Text is a caption under the spinner, in the muted text color.
	Text string
}

// Loader covers body with a translucent neutral veil while loading, with
// a spinner and the optional caption in the middle, and lets the veil
// take the clicks that would reach what it covers. It returns the box
// holding both, whether or not it is loading.
func Loader(c *Context, loading bool, body func(), p ...LoaderProps) ui.Element {
	props := firstProp(p)
	t := c.Theme
	box := ui.Box(c.Context)
	box.Children(func() {
		if body != nil {
			body()
		}
		if !loading {
			return
		}
		veil := ui.Box(c.Context).Absolute().Top(0).Right(0).Bottom(0).Left(0).Center()
		veil.Background(withAlpha(t.C.NeutralBackground1, 0.6))
		// A clickable veil stops the clicks under it.
		veil.OnClick(func() {})
		veil.Children(func() {
			ui.Column(c.Context).Gap(8).AlignItems(ui.Center).Children(func() {
				ui.Spinner(c.Context).FontSize(20).Label("Loading")
				if props.Text != "" {
					styledText(c, t.T.Caption1, props.Text, t.C.NeutralForeground2)
				}
			})
		})
	})
	return box
}

// RemoteLoaderStatus is where a RemoteLoader is in loading what it shows.
type RemoteLoaderStatus int

const (
	// RemoteIdle has not loaded yet, and loads on the next frame.
	RemoteIdle RemoteLoaderStatus = iota
	// RemoteLoading shows a spinner until the load lands.
	RemoteLoading
	// RemoteReady shows the loaded content.
	RemoteReady
	// RemoteError shows why the load failed, with a Retry button.
	RemoteError
)

// RemoteLoaderState is the state of a RemoteLoader, which the caller owns
// so that it outlives the frames around it: where the load is, and why it
// failed. The zero value is RemoteIdle, which loads on the first frame.
//
// Set Status to RemoteLoading before a load of your own that takes longer
// than a frame, and to RemoteReady or RemoteError when it lands; leave it
// Idle and RemoteLoader loads on the spot instead.
type RemoteLoaderState struct {
	// Status is where the load is.
	Status RemoteLoaderStatus
	// Err is why the last load failed, which RemoteError shows.
	Err error
}

// RemoteLoader loads a piece of a view and shows where it is: a spinner
// while loading, the error and a Retry button when the load fails, and
// the loaded content when it lands. An Idle state loads once, on the
// frame it is first seen in; a failure keeps the message until Retry is
// pressed.
//
// ponytail: the state remembers the outcome, not the element, since a
// ui.Element lives for one frame; a Ready load is asked for its content
// again on each frame, as every body of the toolkit is. Fetch once in the
// caller and return the view of what it fetched, or hold a builder in the
// app's state when the view itself is expensive.
func RemoteLoader(c *Context, s *RemoteLoaderState, load func() (ui.Element, error)) ui.Element {
	if s == nil {
		s = &RemoteLoaderState{}
	}
	t := c.Theme
	area := ui.Column(c.Context).FillWidth().Gap(8).Center()
	area.Children(func() {
		run := func() {
			// The element attaches where load builds it, here.
			if _, err := load(); err != nil {
				s.Status, s.Err = RemoteError, err
				remoteError(c, t, s)
				return
			}
			s.Status, s.Err = RemoteReady, nil
		}
		switch s.Status {
		case RemoteReady:
			if load != nil {
				run()
			}
		case RemoteError:
			remoteError(c, t, s)
		case RemoteLoading:
			remoteSpinner(c, t)
		default:
			s.Status = RemoteLoading
			if load == nil {
				remoteSpinner(c, t)
				return
			}
			run()
		}
	})
	return area
}

// remoteSpinner shows that a remote load is on its way.
func remoteSpinner(c *Context, t *Theme) {
	ui.Column(c.Context).Gap(8).AlignItems(ui.Center).Children(func() {
		ui.Spinner(c.Context).FontSize(20).Label("Loading")
		styledText(c, t.T.Caption1, "Loading…", t.C.NeutralForeground3)
	})
}

// remoteError shows why a remote load failed, with the button that asks
// for it again.
func remoteError(c *Context, t *Theme, s *RemoteLoaderState) {
	message := "Something went wrong."
	if s.Err != nil {
		message = s.Err.Error()
	}
	ui.Column(c.Context).Gap(8).AlignItems(ui.Center).Children(func() {
		ui.Icon(c.Context, ErrorCircle).FontSize(20).TextColor(t.C.DangerForeground)
		styledText(c, t.T.Body1, message, t.C.NeutralForeground2)
		if Button(c, "Retry", ButtonProps{Appearance: AppearancePrimary, Icon: Refresh}).Clicked() {
			s.Status, s.Err = RemoteIdle, nil
		}
	})
}

// mixColor returns a moved t of the way from a to b.
func mixColor(a, b ui.Color, t float32) ui.Color {
	t = max(0, min(t, 1))
	mix := func(x, y uint8) uint8 {
		return uint8(float32(x)*(1-t) + float32(y)*t + 0.5)
	}
	return ui.RGB(mix(a.R, b.R), mix(a.G, b.G), mix(a.B, b.B))
}

// withAlpha returns c at alpha, between 0 and 1.
func withAlpha(c ui.Color, alpha float32) ui.Color {
	return ui.RGBA(c.R, c.G, c.B, alpha)
}
