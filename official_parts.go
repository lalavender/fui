package fui

import (
	"fmt"
	"math"

	"github.com/egoist/mygo/ui"
)

// DataGrid creates the model-backed grid under Fluent UI React v9's name
// for it, which is TableView here: a click chooses a row, a click on a
// header sorts the model by that column and flips its direction, a filter
// hides rows, and an Editable grid edits a cell in place. Pass the state
// the caller owns, so two grids may sort one model differently.
func DataGrid(c *Context, m *TableModel, s *TableViewState, p ...TableViewProps) ui.Element {
	return TableView(c, m, s, p...)
}

// ColorAreaProps change how a color area looks. The zero value is a 160 DIP
// square.
type ColorAreaProps struct {
	// Size is the side of the square in DIPs, 0 for 160.
	Size float32
}

// ColorArea creates the saturation and brightness square of a color
// picker: the hue of color at full saturation and brightness on the right,
// black at the bottom, and a white ring where color's saturation and value
// sit. A press or a drag in the square sets the saturation and the value
// of color, keeping its hue and alpha.
func ColorArea(c *Context, color *ui.Color, p ...ColorAreaProps) ui.Element {
	props := firstProp(p)
	if color == nil {
		color = new(ui.Color)
	}
	size := props.Size
	if size <= 0 {
		size = 160
	}
	t := c.Theme
	box := ui.Box(c.Context).Size(size, size).Radius(t.R.Medium).Focusable()
	box.Role(ui.RoleSlider).Label("Saturation and brightness")
	st := colorPartOf(box, "color.area", color)
	box.Range(0, 100, st.s*100)
	box.Value(fmt.Sprintf("Saturation %d%%, brightness %d%%",
		int(math.Round(st.s*100)), int(math.Round(st.v*100))))
	colorGrab(box, size, size, func(x, y float32) {
		st.s, st.v = float64(x), 1-float64(y)
		st.set(color)
	})
	s, v := st.s, st.v
	switch {
	case box.Shortcut(0, ui.KeyLeft):
		st.s = min(max(st.s-0.01, 0), 1)
	case box.Shortcut(0, ui.KeyRight):
		st.s = min(max(st.s+0.01, 0), 1)
	case box.Shortcut(0, ui.KeyDown):
		st.v = min(max(st.v-0.01, 0), 1)
	case box.Shortcut(0, ui.KeyUp):
		st.v = min(max(st.v+0.01, 0), 1)
	}
	if st.s != s || st.v != v {
		st.set(color)
	}
	box.Draw(func(p *ui.Painter, r ui.Rect) {
		hue := hsvColor(st.h, 1, 1, 255)
		p.FillGradient(r, ui.LinearGradient{
			From: ui.RGBA(255, 255, 255, 1), To: hue, Angle: 90,
		}, t.R.Medium)
		p.FillGradient(r, ui.LinearGradient{
			From: ui.Transparent, To: ui.RGBA(0, 0, 0, 1), Angle: 180,
		}, t.R.Medium)
		colorRing(p,
			r.X+r.W*float32(st.s), r.Y+r.H*float32(1-st.v), 14)
	})
	return box
}

// ColorSliderProps change how a hue strip looks. The zero value is a 160 by
// 16 DIP strip.
type ColorSliderProps struct {
	// Height is the height of the strip in DIPs, 0 for 16.
	Height float32
}

// ColorSlider creates the hue strip of a color picker: the spectrum across
// a 160 DIP pill, with a ring at the hue of color. A press or a drag on the
// strip sets the hue of color, keeping its saturation, value and alpha.
func ColorSlider(c *Context, color *ui.Color, p ...ColorSliderProps) ui.Element {
	props := firstProp(p)
	if color == nil {
		color = new(ui.Color)
	}
	height := props.Height
	if height <= 0 {
		height = 16
	}
	t := c.Theme
	box := ui.Box(c.Context).Size(colorPartWidth, height).Radius(t.R.Circular).Focusable()
	box.Role(ui.RoleSlider).Label("Hue")
	st := colorPartOf(box, "color.hue", color)
	box.Range(0, 360, math.Round(st.h))
	box.Value(fmt.Sprintf("%d°", int(math.Round(st.h))))
	colorGrab(box, colorPartWidth, height, func(x, _ float32) {
		st.h = float64(x) * 360
		st.set(color)
	})
	if d := float64(colorStep(box)); d != 0 {
		st.h = math.Mod(math.Mod(st.h+d, 360)+360, 360)
		st.set(color)
	}
	box.Draw(func(p *ui.Painter, r ui.Rect) {
		// The spectrum itself, which no theme carries.
		p.FillGradient(r, ui.LinearGradient{Angle: 90, Stops: []ui.GradientStop{
			{Color: ui.RGBA(255, 0, 0, 1), At: 0},
			{Color: ui.RGBA(255, 255, 0, 1), At: 1.0 / 6},
			{Color: ui.RGBA(0, 255, 0, 1), At: 2.0 / 6},
			{Color: ui.RGBA(0, 255, 255, 1), At: 3.0 / 6},
			{Color: ui.RGBA(0, 0, 255, 1), At: 4.0 / 6},
			{Color: ui.RGBA(255, 0, 255, 1), At: 5.0 / 6},
			{Color: ui.RGBA(255, 0, 0, 1), At: 1},
		}}, height/2)
		colorRing(p,
			r.X+r.W*clamp01(float32(st.h/360)), r.Y+r.H/2, 16)
	})
	return box
}

// AlphaSliderProps change how an alpha strip looks. The zero value is a 160
// by 16 DIP strip.
type AlphaSliderProps struct {
	// Height is the height of the strip in DIPs, 0 for 16.
	Height float32
}

// AlphaSlider creates the opacity strip of a color picker: a checkerboard
// under a gradient from transparent to color, with a ring at its alpha. A
// press or a drag on the strip sets the alpha of color, keeping its hue and
// its red, green and blue.
func AlphaSlider(c *Context, color *ui.Color, p ...AlphaSliderProps) ui.Element {
	props := firstProp(p)
	if color == nil {
		color = new(ui.Color)
	}
	height := props.Height
	if height <= 0 {
		height = 16
	}
	t := c.Theme
	box := ui.Box(c.Context).Size(colorPartWidth, height).Radius(t.R.Circular).Focusable()
	box.Role(ui.RoleSlider).Label("Alpha")
	alpha := float32(color.A) / 255
	box.Range(0, 100, math.Round(float64(alpha)*100))
	box.Value(fmt.Sprintf("%d%%", int(math.Round(float64(alpha)*100))))
	colorGrab(box, colorPartWidth, height, func(x, _ float32) {
		color.A = uint8(math.Round(float64(x) * 255))
	})
	if d := colorStep(box); d != 0 {
		color.A = uint8(math.Round(float64(min(max(alpha+float32(d)*0.01, 0), 1)) * 255))
	}
	box.Draw(func(p *ui.Painter, r ui.Rect) {
		p.Clip(r, height/2, func() {
			colorCheckers(p, t, r)
		})
		opaque := *color
		opaque.A = 255
		p.FillGradient(r, ui.LinearGradient{
			From: opaque.Alpha(0), To: opaque, Angle: 90,
		}, height/2)
		colorRing(p, r.X+r.W*clamp01(float32(color.A)/255), r.Y+r.H/2, 16)
	})
	return box
}

// NavDrawer creates the pane of a navigation view alone, 240 DIPs wide and
// 48 when compact, with the same selection, expanders and keys as
// NavigationView and no content area: the caller places the page beside it.
func NavDrawer(c *Context, s *NavigationState, p ...NavigationViewProps) ui.Element {
	props := firstProp(p)
	props.Content = nil
	width := float32(navigationPaneWidth)
	if s != nil && s.Compact {
		width = navigationCompactWidth
	} else if props.PaneWidth > 0 {
		width = props.PaneWidth
	}
	return NavigationView(c, s, props).Width(width).Shrink(0)
}

// ListItemProps change how a list item looks. The zero value is an enabled,
// unselected row without a secondary line.
type ListItemProps struct {
	// Secondary is the caption under the title, as a role or an address.
	Secondary string
	// Selected fills the row and marks it with the brand bar.
	Selected bool
	// Disabled greys the row and takes its clicks away.
	Disabled bool
}

// ListItem creates one row of a list, 48 DIPs high: a title with an
// optional secondary line, the row's hover and selection faces and the
// brand bar of the row chosen, all of it one button running onClick. It is
// the composable row that List builds its rows from.
func ListItem(c *Context, title string, onClick func(), p ...ListItemProps) ui.Element {
	props := firstProp(p)
	t := c.Theme
	e := ui.ButtonBase(c.Context).Height(48).FillWidth().Padding(0, 12).
		Gap(8).Radius(t.R.Medium).AlignItems(ui.Center).Justify(ui.Start).
		Label(title).Disabled(props.Disabled).DimDisabled(false)
	e.Role(ui.RoleListItem).AccessSelected(props.Selected)
	bg := ui.Transparent
	switch {
	case props.Disabled:
		bg = t.C.NeutralBackground2
	case props.Selected || e.Hovered():
		bg = t.C.NeutralBackground3
	}
	if bg != ui.Transparent {
		e.Background(bg)
	}
	titleInk, secondInk := t.C.NeutralForeground1, t.C.NeutralForeground3
	if props.Disabled {
		titleInk, secondInk = t.C.NeutralForegroundDisabled, t.C.NeutralForegroundDisabled
	}
	if onClick != nil && !props.Disabled {
		e.OnClick(onClick)
	}
	e.Children(func() {
		if props.Selected && !props.Disabled {
			bar := ui.Box(c.Context).Absolute().Start(0).Top(0).Bottom(0).Width(2)
			bar.Background(t.C.BrandStroke1)
		}
		col := ui.Column(c.Context).Gap(0).Justify(ui.Center).Shrink(1)
		col.Children(func() {
			styledText(c, t.T.Body1, title, titleInk).SingleLine()
			if props.Secondary != "" {
				styledText(c, t.T.Caption1, props.Secondary, secondInk).SingleLine()
			}
		})
	})
	return e
}

// colorPartWidth is the width of a ColorSlider or an AlphaSlider.
const colorPartWidth float32 = 160

// colorPartState is the hue, saturation and value a color part edits. A
// color of red, green and blue loses the hue of a white, black or gray
// one, so the part keeps the last values it wrote while the color no
// longer carries them.
type colorPartState struct {
	last    ui.Color
	h, s, v float64
}

// colorPartOf returns the state of color part e, which follows color when
// the app sets another one.
func colorPartOf(e ui.Element, key string, color *ui.Color) *colorPartState {
	st := ui.Local(e, key, func() colorPartState {
		h, s, v := colorHSV(*color)
		return colorPartState{last: *color, h: h, s: s, v: v}
	})
	if st.last != *color {
		st.h, st.s, st.v = colorHSV(*color)
		st.last = *color
	}
	return st
}

// set writes the state's hue, saturation and value into color, keeping its
// alpha.
func (st *colorPartState) set(color *ui.Color) {
	*color = hsvColor(st.h, st.s, st.v, color.A)
	st.last = *color
}

// colorGrab reports where a press or a drag puts the pointer on e, a part
// w by h DIPs, from 0 to 1 across and down. Only the primary button takes
// part.
func colorGrab(e ui.Element, w, h float32, set func(x, y float32)) {
	drag := ui.Local(e, "color.grab", func() bool { return false })
	e.HandleInput(func(ev ui.InputEvent) bool {
		switch ev.Kind {
		case ui.InputPointerDown:
			if ev.Button != 0 {
				return false
			}
			*drag = true
		case ui.InputPointerMove:
			if !*drag {
				return false
			}
		case ui.InputPointerUp:
			if !*drag {
				return false
			}
			*drag = false
		default:
			return false
		}
		if w > 0 && h > 0 {
			set(clamp01(ev.X/w), clamp01(ev.Y/h))
		}
		return true
	})
}

// colorStep returns the arrow key pressed on e: -1 back, 1 forward, 0 none.
func colorStep(e ui.Element) float32 {
	switch {
	case e.Shortcut(0, ui.KeyLeft), e.Shortcut(0, ui.KeyDown):
		return -1
	case e.Shortcut(0, ui.KeyRight), e.Shortcut(0, ui.KeyUp):
		return 1
	}
	return 0
}

// colorRing paints the ring that marks a color part's value, a dark halo
// under a white ring so that it reads on any color.
func colorRing(p *ui.Painter, cx, cy, d float32) {
	p.Stroke(ui.Rect{X: cx - d/2, Y: cy - d/2, W: d, H: d},
		ui.RGBA(0, 0, 0, 0.3), d/2, 1)
	const in = float32(1)
	p.Stroke(ui.Rect{X: cx - d/2 + in, Y: cy - d/2 + in, W: d - 2*in, H: d - 2*in},
		ui.RGBA(255, 255, 255, 1), (d-2*in)/2, 2)
}

// colorCheckers paints the checkerboard of an alpha strip, in the theme's
// two neutral backgrounds. The caller clips it.
func colorCheckers(p *ui.Painter, t *Theme, r ui.Rect) {
	const cell = float32(4)
	for y := r.Y; y < r.Y+r.H; y += cell {
		for x := r.X; x < r.X+r.W; x += cell {
			ink := t.C.NeutralBackground1
			if (int((x-r.X)/cell)+int((y-r.Y)/cell))%2 == 1 {
				ink = t.C.NeutralBackground3
			}
			p.Fill(ui.Rect{
				X: x, Y: y,
				W: min(cell, r.X+r.W-x), H: min(cell, r.Y+r.H-y),
			}, ink, 0)
		}
	}
}

// colorHSV returns the hue of c in degrees, and its saturation and value,
// both from 0 to 1. A gray has no hue and reports 0.
func colorHSV(c ui.Color) (h, s, v float64) {
	r, g, b := float64(c.R)/255, float64(c.G)/255, float64(c.B)/255
	hi, lo := max(r, g, b), min(r, g, b)
	delta := hi - lo
	switch {
	case delta == 0:
	case hi == r:
		h = 60 * math.Mod((g-b)/delta, 6)
	case hi == g:
		h = 60 * ((b-r)/delta + 2)
	default:
		h = 60 * ((r-g)/delta + 4)
	}
	if h < 0 {
		h += 360
	}
	if hi > 0 {
		s = delta / hi
	}
	return h, s, hi
}

// hsvColor returns the color of hue h in degrees and saturation s and
// value v, both from 0 to 1, at alpha a.
func hsvColor(h, s, v float64, a uint8) ui.Color {
	s, v = clamp01f(s), clamp01f(v)
	h = math.Mod(math.Mod(h, 360)+360, 360)
	chroma := v * s
	x := chroma * (1 - math.Abs(math.Mod(h/60, 2)-1))
	var r, g, b float64
	switch {
	case h < 60:
		r, g = chroma, x
	case h < 120:
		r, g = x, chroma
	case h < 180:
		g, b = chroma, x
	case h < 240:
		g, b = x, chroma
	case h < 300:
		r, b = x, chroma
	default:
		r, b = chroma, x
	}
	m := v - chroma
	return ui.Color{
		R: byte8(r + m), G: byte8(g + m), B: byte8(b + m), A: a,
	}
}

// clamp01 bounds a value to 0 and 1.
func clamp01(v float32) float32 { return min(max(v, 0), 1) }

// clamp01f bounds a value to 0 and 1.
func clamp01f(v float64) float64 { return min(max(v, 0), 1) }

// byte8 returns v, from 0 to 1, as a byte of 255.
func byte8(v float64) uint8 {
	return uint8(math.Round(clamp01f(v) * 255))
}
