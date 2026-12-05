package fui

import (
	"crypto/rand"

	"github.com/egoist/mygo/ui"
)

// CaptchaProps change how a captcha looks. The zero value is 180 by 80
// DIPs, its characters 28 DIPs high.
type CaptchaProps struct {
	// Width is the width in DIPs, 0 for 180.
	Width float32
	// Height is the height in DIPs, 0 for 80.
	Height float32
	// FontSize is the size of the characters in DIPs, 0 for 28.
	FontSize float32
}

// captchaAlphabet is the letters and digits a captcha code is made of,
// without the ones that read as another: I, O, B, S, Z, 1, 0, 5, 8 and 2.
const captchaAlphabet = "ACDEFGHJKLMNPQRTUVWXY34679"

// NewCaptchaCode returns a code of n letters and digits, from crypto/rand,
// without the characters that look alike.
func NewCaptchaCode(n int) string {
	if n <= 0 {
		return ""
	}
	raw := make([]byte, n)
	if _, err := rand.Read(raw); err != nil {
		return ""
	}
	code := make([]byte, n)
	for i, b := range raw {
		code[i] = captchaAlphabet[int(b)%len(captchaAlphabet)]
	}
	return string(code)
}

// Captcha draws code for a person to read and type back, as a challenge:
// its characters turned and jittered in their places, over dots and lines
// of noise, on a tinted ground. Ask NewCaptchaCode for the code.
func Captcha(c *Context, code string, p ...CaptchaProps) ui.Element {
	props := firstProp(p)
	t := c.Theme
	width, height := props.Width, props.Height
	if width <= 0 {
		width = 180
	}
	if height <= 0 {
		height = 80
	}
	size := props.FontSize
	if size <= 0 {
		size = 28
	}
	e := ui.Box(c.Context).Size(width, height).Radius(t.R.Medium).Clip()
	e.Background(t.C.BrandBackground2).Role(ui.RoleImage).Label("Captcha")
	e.Draw(func(p *ui.Painter, r ui.Rect) {
		drawCaptcha(p, r, t, code, size)
	})
	return e
}

// captchaRandom returns a deterministic pseudo random source from seed, so
// that a code draws the same noise every time it is shown.
func captchaRandom(seed uint32) func() float32 {
	state := seed
	return func() float32 {
		state = state*1664525 + 1013904223
		return float32(state>>8) / float32(1<<24)
	}
}

// drawCaptcha draws the characters of code over the noise of a captcha.
func drawCaptcha(p *ui.Painter, r ui.Rect, t *Theme, code string, size float32) {
	var seed uint32 = 2166136261
	for i := 0; i < len(code); i++ {
		seed = (seed ^ uint32(code[i])) * 16777619
	}
	next := captchaRandom(seed)

	// Noise: dots of two tones, then two lines across the characters.
	for range 60 {
		x, y := r.X+next()*r.W, r.Y+next()*r.H
		color := t.C.NeutralForeground3
		if next() < 0.4 {
			color = t.C.BrandStroke1
		}
		p.Fill(ui.Rect{X: x, Y: y, W: 1.5, H: 1.5}, color.Alpha(0.35), 1)
	}
	for range 2 {
		y0 := r.Y + r.H*(0.15+next()*0.7)
		y1 := r.Y + r.H*(0.15+next()*0.7)
		p.Fill(ui.Rect{X: r.X, Y: y0, W: r.W, H: 1}, t.C.BrandStroke1.Alpha(0.45), 0)
		p.Fill(ui.Rect{X: r.X, Y: y1, W: r.W, H: 1}, t.C.NeutralStroke1.Alpha(0.8), 0)
	}

	// Characters: evenly spread, each turned on its own.
	runes := []rune(code)
	count := len(runes)
	if count == 0 {
		return
	}
	cell := r.W / float32(count+1)
	for i := 0; i < count; i++ {
		ch := string(runes[i])
		x := r.X + cell*float32(i+1) - size*0.3
		y := r.Y + (r.H-size)/2
		x += (next() - 0.5) * size * 0.3
		y += (next() - 0.5) * size * 0.35
		angle := (next() - 0.5) * 44
		color := t.C.NeutralForeground1
		if i%3 == 1 {
			color = t.C.BrandForeground1
		}
		cx, cy := x+size*0.3, y+size*0.5
		p.Transform(ui.Rotation(angle), cx, cy, func() {
			p.Text(x, y, ch, size, color)
		})
	}
}
