package fui

import (
	"image"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestMessageBarDismiss(t *testing.T) {
	dismissed, calls := false, 0
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		col := ui.Column(fc.Context).Padding(20).Gap(8)
		col.Children(func() {
			if dismissed {
				Caption1(fc, "Dismissed")
				return
			}
			MessageBar(fc, MessageError, "Upload failed", MessageBarProps{
				Dismissible: true,
				OnDismiss: func() {
					calls++
					dismissed = true
				},
				Actions: func() { Body1Strong(fc, "Retry") },
			})
		})
	}, 420, 140)
	if !tt.HasText("Upload failed") || !tt.HasText("Retry") {
		t.Fatalf("no bar; texts %v", tt.Texts())
	}
	if err := tt.Click("Dismiss"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(16 * time.Millisecond)
	if calls != 1 {
		t.Errorf("OnDismiss ran %d times, want once", calls)
	}
	if tt.HasText("Upload failed") || !tt.HasText("Dismissed") {
		t.Fatalf("the bar stayed; texts %v", tt.Texts())
	}
}

func TestProgressBarValue(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		col := ui.Column(fc.Context).Padding(20).Gap(12)
		col.Children(func() {
			ProgressBar(fc, 0.25, ProgressBarProps{Label: "Uploading"})
			ProgressBar(fc, 0, ProgressBarProps{Indeterminate: true, Label: "Connecting"})
		})
	}, 320, 120)

	done, ok := tt.AccessByRole(ui.RoleProgress, "Uploading")
	if !ok {
		t.Fatalf("no progress bar named Uploading; texts %v", tt.Texts())
	}
	if done.Min != 0 || done.Max != 1 || done.Now != 0.25 {
		t.Errorf("bar reads %v of %v to %v, want 0.25 of 0 to 1", done.Now, done.Min, done.Max)
	}
	busy, ok := tt.AccessByRole(ui.RoleProgress, "Connecting")
	if !ok {
		t.Fatalf("no progress bar named Connecting; texts %v", tt.Texts())
	}
	if busy.Now >= busy.Min {
		t.Errorf("the bar of unknown length reads %v, want below %v", busy.Now, busy.Min)
	}
}

func TestInfoLabelTip(t *testing.T) {
	const tip = "Syncs with the server every five minutes."
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		ui.Column(fc.Context).Padding(20).Children(func() {
			InfoLabel(fc, "Sync", tip)
		})
	}, 400, 120)
	if tt.HasText(tip) {
		t.Fatalf("the tip shows before the pointer rests; texts %v", tt.Texts())
	}
	r, ok := tt.Find("More information")
	if !ok {
		t.Fatalf("no info icon; texts %v", tt.Texts())
	}
	tt.Move(r.X+r.W/2, r.Y+r.H/2)
	tt.Advance(600 * time.Millisecond)
	if !tt.HasText(tip) {
		t.Fatalf("no tip after the pointer rested; texts %v", tt.Texts())
	}
}

// bands counts how many groups of rows hold a pixel unlike the page around
// them, between x0 and x1: the bars a tester draws.
func bands(img *image.RGBA, x0, x1 int) int {
	count, inBand := 0, false
	b := img.Bounds()
	x1 = min(x1, b.Max.X)
	for y := b.Min.Y; y < b.Max.Y; y++ {
		band := false
		for x := max(x0, b.Min.X); x < x1; x++ {
			r, _, _, _ := img.At(x, y).RGBA()
			if r>>8 < 250 {
				band = true
				break
			}
		}
		if band && !inBand {
			count++
		}
		inBand = band
	}
	return count
}

func TestShimmerLines(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		ui.Column(fc.Context).Padding(20).Children(func() {
			Shimmer(fc, ShimmerProps{Width: 200, Height: 16, Lines: 2})
		})
	}, 280, 140)
	img := tt.Image()
	if img == nil {
		t.Fatal("no frame")
	}
	if got := bands(img, 25, 215); got != 2 {
		t.Fatalf("the frame shows %d bars, want 2", got)
	}
}

func TestFieldsetLegend(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		ui.Column(fc.Context).Padding(20).Children(func() {
			Fieldset(fc, "Network", func() {
				Input(fc, new(string), InputProps{Placeholder: "Proxy address"})
			}, FieldsetProps{Hint: "Used on the office network."})
		})
	}, 400, 200)
	if !tt.HasText("Network") {
		t.Fatalf("no legend; texts %v", tt.Texts())
	}
	if !tt.HasText("Used on the office network.") {
		t.Fatalf("no hint; texts %v", tt.Texts())
	}
}
