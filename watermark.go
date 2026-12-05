package fui

import (
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
)

// WatermarkProps change how a watermark looks. The zero value is 12 DIP
// text at -30 degrees, in the disabled foreground at a low alpha, tiles a
// 100 DIP gap apart.
type WatermarkProps struct {
	// Text is repeated across the box.
	Text string
	// Color paints the text, the theme's disabled foreground at a low
	// alpha when left out.
	Color ui.Color
	// FontSize is the size of the text in DIPs, 0 for 12.
	FontSize float32
	// Gap is the room between two copies of the text in DIPs, 0 for 100.
	Gap float32
	// Angle is the rotation of the text in degrees, -30 when zero.
	Angle float32
}

// Watermark lays the body out with text repeated diagonally over it, as a
// draft or an owner's mark across a page. The cover takes no pointer: what
// is under it stays usable, and the text is hidden from assistive
// technology.
func Watermark(c *Context, body func(), p ...WatermarkProps) ui.Element {
	props := firstProp(p)
	t := c.Theme
	size := props.FontSize
	if size <= 0 {
		size = 12
	}
	gap := props.Gap
	if gap <= 0 {
		gap = 100
	}
	angle := props.Angle
	if angle == 0 {
		angle = -30
	}
	color := props.Color
	if color == (ui.Color{}) {
		color = t.C.NeutralForegroundDisabled.Alpha(0.6)
	}

	col := ui.Column(c.Context).AlignItems(ui.Stretch)
	col.Children(func() {
		if body != nil {
			body()
		}
		if props.Text == "" {
			return
		}
		cover := ui.Box(c.Context).Absolute().Left(0).Right(0).Top(0).Bottom(0)
		cover.PassThrough().Clip().AccessHidden(true)
		cover.Draw(func(p *ui.Painter, r ui.Rect) {
			drawWatermark(p, r, props.Text, size, gap, angle, color)
		})
	})
	return col
}

// drawWatermark tiles text over r, each copy turned by angle around its
// middle.
func drawWatermark(p *ui.Painter, r ui.Rect, text string, size, gap, angle float32, color ui.Color) {
	width := float32(utf8.RuneCountInString(text)) * size * 0.62
	height := size * 1.4
	stepX, stepY := width+gap, height+gap
	if stepX <= 0 || stepY <= 0 {
		return
	}
	// Turned, the tiles reach past the box: start a box size before it,
	// and go on a box size after it.
	for y := r.Y - r.H; y < r.Y+2*r.H; y += stepY {
		for x := r.X - r.W; x < r.X+2*r.W; x += stepX {
			cx, cy := x+width/2, y+height/2
			p.Transform(ui.Rotation(angle), cx, cy, func() {
				p.Text(cx-width/2, cy-height/2, text, size, color)
			})
		}
	}
}
