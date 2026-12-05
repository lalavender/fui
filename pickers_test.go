package fui

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestTagPickerAddsAndDismisses(t *testing.T) {
	var tags []string
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		ui.Column(fc.Context).Padding(20).Children(func() {
			TagPicker(fc, &tags, TagPickerProps{Placeholder: "Add a tag"})
		})
	}, 320, 160)
	tt.ClickAt(60, 36)
	tt.Type("go")
	tt.Key(0, ui.KeyEnter)
	tt.Advance(10 * time.Millisecond)
	if len(tags) != 1 || tags[0] != "go" {
		t.Fatalf("tags are %v, texts %v", tags, tt.Texts())
	}
	if err := tt.Click("Dismiss go"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(10 * time.Millisecond)
	if len(tags) != 0 {
		t.Fatalf("tags are %v after the dismiss, texts %v", tags, tt.Texts())
	}
}

func TestTagPickerAddsSuggestion(t *testing.T) {
	var tags []string
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		ui.Column(fc.Context).Padding(20).Children(func() {
			TagPicker(fc, &tags, TagPickerProps{
				Placeholder: "Add a tag",
				Suggestions: []string{"react", "reason"},
			})
		})
	}, 320, 240)
	tt.ClickAt(60, 36)
	tt.Type("rea")
	tt.Advance(10 * time.Millisecond)
	if err := tt.Click("reason"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(10 * time.Millisecond)
	if len(tags) != 1 || tags[0] != "reason" {
		t.Fatalf("tags are %v, texts %v", tags, tt.Texts())
	}
}

func TestDatePickerChoosesDay(t *testing.T) {
	date := time.Date(2026, time.January, 2, 0, 0, 0, 0, time.Local)
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		ui.Column(fc.Context).Padding(20).Children(func() {
			DatePicker(fc, &date)
		})
	}, 400, 480)
	if !tt.HasText("Jan 2, 2026") {
		t.Fatalf("the field shows %v", tt.Texts())
	}
	if err := tt.Click("Jan 2, 2026"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(10 * time.Millisecond)
	if err := tt.Click("15"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(10 * time.Millisecond)
	if got := date.Format("2006-01-02"); got != "2026-01-15" {
		t.Fatalf("date is %s, texts %v", got, tt.Texts())
	}
}

func TestTimePickerChangesTime(t *testing.T) {
	tm := time.Date(2026, time.January, 2, 9, 30, 0, 0, time.Local)
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		ui.Column(fc.Context).Padding(20).Children(func() {
			TimePicker(fc, &tm)
		})
	}, 320, 240)
	if err := tt.Click("9:30 AM"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(10 * time.Millisecond)
	if err := tt.Click("9"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyUp)
	tt.Advance(10 * time.Millisecond)
	if tm.Hour() != 10 || tm.Minute() != 30 {
		t.Fatalf("time is %s, texts %v", tm.Format("15:04"), tt.Texts())
	}
	if !tt.HasText("10:30 AM") {
		t.Fatalf("the field does not show the time, texts %v", tt.Texts())
	}
}

func TestColorPickerPicksColor(t *testing.T) {
	palette := []ui.Color{Light().C.BrandBackground, Light().C.DangerBorder}
	color := palette[0]
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		ui.Column(fc.Context).Padding(20).Children(func() {
			ColorPicker(fc, &color, ColorPickerProps{Label: "Tint", Colors: palette})
		})
	}, 320, 300)
	if err := tt.Click("Tint"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(10 * time.Millisecond)
	if err := tt.Click(colorName(palette[1])); err != nil {
		t.Fatal(err)
	}
	tt.Advance(10 * time.Millisecond)
	if color != palette[1] {
		t.Fatalf("color is %s, want %s", colorName(color), colorName(palette[1]))
	}
}

func TestColorPickerClears(t *testing.T) {
	color := Light().C.BrandBackground
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		ui.Column(fc.Context).Padding(20).Children(func() {
			ColorPicker(fc, &color, ColorPickerProps{Label: "Tint"})
		})
	}, 320, 320)
	if err := tt.Click("Tint"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(10 * time.Millisecond)
	if err := tt.Click("Clear"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(10 * time.Millisecond)
	if color != ui.Transparent {
		t.Fatalf("color is %s, want transparent", colorName(color))
	}
}

func TestSwatchColorPickerPicksColor(t *testing.T) {
	palette := []ui.Color{Light().C.SuccessForeground, Light().C.WarningBorder}
	color := palette[0]
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		ui.Column(fc.Context).Padding(20).Children(func() {
			SwatchColorPicker(fc, &color, palette, SwatchColorPickerProps{Label: "Status", Columns: 4})
		})
	}, 320, 160)
	if err := tt.Click(colorName(palette[1])); err != nil {
		t.Fatal(err)
	}
	tt.Advance(10 * time.Millisecond)
	if color != palette[1] {
		t.Fatalf("color is %s, want %s", colorName(color), colorName(palette[1]))
	}
	if _, ok := tt.AccessByRole(ui.RoleGroup, "Status"); !ok {
		t.Fatal("the group is not named")
	}
}
