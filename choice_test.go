package fui

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestCheckboxLabelToggles(t *testing.T) {
	checked := false
	tt := ui.NewTester(func(c *ui.Context) {
		Checkbox(New(c, Light()), &checked, "Sync across devices")
	}, 320, 120)
	if err := tt.Click("Sync across devices"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(10 * time.Millisecond)
	if !checked {
		t.Fatalf("check box stayed off, texts %v", tt.Texts())
	}
	if err := tt.Click("Sync across devices"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(10 * time.Millisecond)
	if checked {
		t.Fatal("check box stayed on")
	}
}

func TestRadioGroupSelects(t *testing.T) {
	selected := "small"
	options := []RadioOption[string]{
		{Value: "small", Label: "Small"},
		{Value: "medium", Label: "Medium", Hint: "Fits most people"},
		{Value: "large", Label: "Large"},
	}
	tt := ui.NewTester(func(c *ui.Context) {
		RadioGroup(New(c, Light()), &selected, options)
	}, 320, 200)
	if err := tt.Click("Large"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(10 * time.Millisecond)
	if selected != "large" {
		t.Fatalf("radio group selected %q, want large", selected)
	}
}

func TestSwitchToggles(t *testing.T) {
	on := false
	tt := ui.NewTester(func(c *ui.Context) {
		Switch(New(c, Light()), &on, "Wi-Fi")
	}, 320, 120)
	if err := tt.Click("Wi-Fi"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(10 * time.Millisecond)
	if !on {
		t.Fatalf("switch stayed off, texts %v", tt.Texts())
	}
}

func TestSliderArrowSteps(t *testing.T) {
	value := 5.0
	tt := ui.NewTester(func(c *ui.Context) {
		Slider(New(c, Light()), &value, 0, 10, SliderProps{Step: 1}).Label("Volume")
	}, 320, 120)
	if err := tt.Click("Volume"); err != nil {
		t.Fatal(err)
	}
	before := value
	tt.Key(0, ui.KeyRight)
	tt.Advance(10 * time.Millisecond)
	if value != before+1 {
		t.Fatalf("slider value %v after Right, want %v", value, before+1)
	}
}

func TestSpinButtonIncrements(t *testing.T) {
	value := 3.0
	tt := ui.NewTester(func(c *ui.Context) {
		SpinButton(New(c, Light()), &value, 0, 99, SpinButtonProps{Step: 1, Suffix: "copies"})
	}, 320, 120)
	if err := tt.Click("Increase"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(10 * time.Millisecond)
	if value != 4 {
		t.Fatalf("spin button value %v after a click on Increase, want 4", value)
	}
	if !tt.HasText("copies") {
		t.Fatalf("spin button lost its suffix, texts %v", tt.Texts())
	}
}

func TestSpinButtonTyping(t *testing.T) {
	value := 3.0
	tt := ui.NewTester(func(c *ui.Context) {
		SpinButton(New(c, Light()), &value, 0, 99, SpinButtonProps{Step: 1})
	}, 320, 120)
	tt.Key(0, ui.KeyTab)
	tt.Advance(10 * time.Millisecond)
	tt.Type("42")
	tt.Advance(10 * time.Millisecond)
	if value != 42 {
		t.Fatalf("spin button value %v after typing 42, want 42", value)
	}
	tt.Key(0, ui.KeyUp)
	tt.Advance(10 * time.Millisecond)
	if value != 43 {
		t.Fatalf("spin button value %v after Up, want 43", value)
	}
}

func TestRatingClickSelects(t *testing.T) {
	value := 0
	tt := ui.NewTester(func(c *ui.Context) {
		Rating(New(c, Light()), &value, 5, RatingProps{Label: "Rating"})
	}, 320, 120)
	box, ok := tt.Find("Rating")
	if !ok {
		t.Fatalf("rating not found, texts %v", tt.Texts())
	}
	// The middle of the first star.
	tt.ClickAt(box.X+10, box.Y+box.H/2)
	tt.Advance(10 * time.Millisecond)
	if value != 1 {
		t.Fatalf("rating %d after a click on the first star, want 1", value)
	}
}

func TestRatingArrowChanges(t *testing.T) {
	value := 2
	tt := ui.NewTester(func(c *ui.Context) {
		Rating(New(c, Light()), &value, 5, RatingProps{Label: "Rating"})
	}, 320, 120)
	box, ok := tt.Find("Rating")
	if !ok {
		t.Fatalf("rating not found, texts %v", tt.Texts())
	}
	// A click on a star focuses the rating, as a press does.
	tt.ClickAt(box.X+10, box.Y+box.H/2)
	tt.Advance(10 * time.Millisecond)
	before := value
	tt.Key(0, ui.KeyRight)
	tt.Advance(10 * time.Millisecond)
	if value != before+1 {
		t.Fatalf("rating %d after Right, want %d", value, before+1)
	}
}

func TestChoiceRender(t *testing.T) {
	checked, unchecked, on := true, false, true
	size := "medium"
	volume := 40.0
	price, limit := 25.0, 75.0
	copies := 3.0
	stars := 3
	renderPNG(t, func(c *ui.Context) {
		fc := New(c, Light())
		col := ui.Column(fc.Context).Padding(20).Gap(12)
		col.Background(Light().C.NeutralBackground2)
		col.Children(func() {
			Title2(fc, "Fluent choice")
			Checkbox(fc, &checked, "Sync across devices")
			Checkbox(fc, &unchecked, "Off")
			RadioGroup(fc, &size, []RadioOption[string]{
				{Value: "small", Label: "Small"},
				{Value: "medium", Label: "Medium", Hint: "Fits most people"},
				{Value: "large", Label: "Large"},
				{Value: "huge", Label: "Huge", Disabled: true},
			})
			RadioGroup(fc, &size, []RadioOption[string]{
				{Value: "small", Label: "Small"},
				{Value: "medium", Label: "Medium"},
			}, RadioGroupProps{Horizontal: true})
			Switch(fc, &on, "Wi-Fi")
			Slider(fc, &volume, 0, 100, SliderProps{Step: 5, ShowValue: true}).
				Label("Volume")
			RangeSlider(fc, &price, &limit, 0, 100, SliderProps{ShowValue: true}).
				Label("Price")
			SpinButton(fc, &copies, 1, 99, SpinButtonProps{Step: 1, Suffix: "copies"})
			Rating(fc, &stars, 5, RatingProps{Label: "Rating"})
		})
	}, 560, 560, "/tmp/fui-choice.png")
}
