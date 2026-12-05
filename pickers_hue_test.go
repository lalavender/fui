package fui

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestColorPickerHueWritesColor(t *testing.T) {
	color := Light().C.BrandBackground
	before := color
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		ui.Column(fc.Context).Padding(20).Children(func() {
			ColorPicker(fc, &color, ColorPickerProps{Label: "Tint", Hue: true})
		})
	}, 420, 520)
	if err := tt.Click("Tint"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(10 * time.Millisecond)
	square, ok := tt.AccessByRole(ui.RoleSlider, "Saturation and brightness")
	if !ok {
		t.Fatalf("the hue picker shows no saturation square, texts %v", tt.Texts())
	}
	tt.ClickAt(square.Bounds.X+square.Bounds.W*0.9, square.Bounds.Y+square.Bounds.H*0.2)
	tt.Advance(10 * time.Millisecond)
	if color == before {
		t.Fatalf("the saturation square left the color %s", colorName(color))
	}
}
