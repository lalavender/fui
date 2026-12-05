package fui

import (
	"image/png"
	"os"
	"testing"

	"github.com/egoist/mygo/ui"
)

func renderPNG(t *testing.T, view func(*ui.Context), w, h int, path string) {
	t.Helper()
	tt := ui.NewTester(view, w, h)
	img := tt.Image()
	if img == nil {
		t.Fatal("no frame")
	}
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
}

func TestButtonsRender(t *testing.T) {
	renderPNG(t, func(c *ui.Context) {
		fc := New(c, Light())
		col := ui.Column(fc.Context).Padding(20).Gap(12)
		col.Background(Light().C.NeutralBackground2)
		col.Children(func() {
			Title2(fc, "Fluent buttons")
			ui.Row(fc.Context).Gap(8).Children(func() {
				Button(fc, "Save", ButtonProps{Appearance: AppearancePrimary})
				Button(fc, "Secondary")
				Button(fc, "Outline", ButtonProps{Appearance: AppearanceOutline})
				Button(fc, "Subtle", ButtonProps{Appearance: AppearanceSubtle})
				Button(fc, "Transparent", ButtonProps{Appearance: AppearanceTransparent})
				Button(fc, "Delete", ButtonProps{Danger: true})
				Button(fc, "Off", ButtonProps{Disabled: true})
			})
			Field(fc, "Name", func() ui.Element {
				return Input(fc, new(string), InputProps{Placeholder: "Ada Lovelace"})
			}, FieldProps{Required: true, Hint: "As it appears on your ID."})
			Field(fc, "Email", func() ui.Element {
				return Input(fc, new(string), InputProps{Invalid: true})
			}, FieldProps{Message: "Enter a valid email address.", Level: MessageError})
			Textarea(fc, new(string), InputProps{Placeholder: "Notes"})
			Divider(fc, "Details")
		})
	}, 560, 420, "/tmp/fui-buttons.png")
}
