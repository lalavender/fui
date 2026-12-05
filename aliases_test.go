package fui

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestComboBoxChooses(t *testing.T) {
	picked := ""
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		ui.Column(fc.Context).Padding(20).Children(func() {
			ComboBox(fc, &picked, []string{"Free", "Pro", "Team"}, SelectProps{Placeholder: "Pick a plan"})
		})
	}, 320, 240)
	if err := tt.Click("Pick a plan"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(10 * time.Millisecond)
	if err := tt.Click("Pro"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(10 * time.Millisecond)
	if picked != "Pro" {
		t.Fatalf("combo box is %q, texts %v", picked, tt.Texts())
	}
	if !tt.HasText("Pro") {
		t.Fatalf("the field does not show the choice, texts %v", tt.Texts())
	}
}

func TestSpinBoxIncrements(t *testing.T) {
	value := 3.0
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		ui.Column(fc.Context).Padding(20).Children(func() {
			SpinBox(fc, &value, 0, 99, SpinButtonProps{Step: 1, Suffix: "copies"})
		})
	}, 320, 120)
	if err := tt.Click("Increase"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(10 * time.Millisecond)
	if value != 4 {
		t.Fatalf("spin box is %v after a click on Increase, want 4", value)
	}
	if !tt.HasText("copies") {
		t.Fatalf("spin box lost its suffix, texts %v", tt.Texts())
	}
}

func TestRatingControlSelects(t *testing.T) {
	value := 0
	tt := ui.NewTester(func(c *ui.Context) {
		RatingControl(New(c, Light()), &value, 5, RatingProps{Label: "Rating"})
	}, 320, 120)
	box, ok := tt.Find("Rating")
	if !ok {
		t.Fatalf("rating not found, texts %v", tt.Texts())
	}
	// The middle of the first star.
	tt.ClickAt(box.X+10, box.Y+box.H/2)
	tt.Advance(10 * time.Millisecond)
	if value != 1 {
		t.Fatalf("rating is %d after a click on the first star, want 1", value)
	}
}

func TestToggleSwitchToggles(t *testing.T) {
	on := false
	tt := ui.NewTester(func(c *ui.Context) {
		ToggleSwitch(New(c, Light()), &on, "Wi-Fi")
	}, 320, 120)
	if err := tt.Click("Wi-Fi"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(10 * time.Millisecond)
	if !on {
		t.Fatalf("toggle switch stayed off, texts %v", tt.Texts())
	}
}

func TestRadioButtonsSelects(t *testing.T) {
	selected := "small"
	options := []RadioOption[string]{
		{Value: "small", Label: "Small"},
		{Value: "large", Label: "Large"},
	}
	tt := ui.NewTester(func(c *ui.Context) {
		RadioButtons(New(c, Light()), &selected, options)
	}, 320, 160)
	if err := tt.Click("Large"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(10 * time.Millisecond)
	if selected != "large" {
		t.Fatalf("radio buttons selected %q, want large", selected)
	}
}

func TestRadioButtonSelects(t *testing.T) {
	selected := "small"
	tt := ui.NewTester(func(c *ui.Context) {
		RadioButton(New(c, Light()), &selected, "large", "Large")
	}, 320, 120)
	if err := tt.Click("Large"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(10 * time.Millisecond)
	if selected != "large" {
		t.Fatalf("radio button selected %q, want large", selected)
	}
}
