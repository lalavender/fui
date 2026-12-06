package fui

import (
	"image"
	"image/color"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestPipsPagerArrowsAndPips(t *testing.T) {
	current := 0
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		PipsPager(fc, &current, 5)
	}, 360, 80)
	if !tt.HasText("Page 1") || !tt.HasText("Page 5") {
		t.Fatalf("pips missing, texts %v", tt.Texts())
	}
	if err := tt.Click("Next page"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(10 * time.Millisecond)
	if current != 1 {
		t.Fatalf("next arrow chose page %d", current)
	}
	if err := tt.Click("Page 4"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(10 * time.Millisecond)
	if current != 3 {
		t.Fatalf("the page 4 pip chose page %d", current)
	}
	if err := tt.Click("Previous page"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(10 * time.Millisecond)
	if current != 2 {
		t.Fatalf("previous arrow chose page %d", current)
	}
}

func TestAnimatedIconRendersOnHover(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		AnimatedIcon(fc, Heart, Star, AnimatedIconProps{Size: 24}).Label("Play animation")
	}, 120, 80)
	r, ok := tt.Find("Play animation")
	if !ok {
		t.Fatalf("the icon did not render, texts %v", tt.Texts())
	}
	tt.Move(r.X+r.W/2, r.Y+r.H/2)
	tt.Advance(200 * time.Millisecond)
	if _, ok := tt.Find("Play animation"); !ok {
		t.Fatal("the hovered icon did not render")
	}
}

func TestSelectorBarChooses(t *testing.T) {
	selected := 0
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		SelectorBar(fc, &selected, []string{"Overview", "Activity", "Settings"})
	}, 480, 80)
	if !tt.HasText("Activity") {
		t.Fatalf("the bar shows no items, texts %v", tt.Texts())
	}
	if err := tt.Click("Activity"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(10 * time.Millisecond)
	if selected != 1 {
		t.Fatalf("the bar chose item %d", selected)
	}
	tt.Key(0, ui.KeyRight)
	tt.Advance(10 * time.Millisecond)
	if selected != 2 {
		t.Fatalf("the right arrow chose item %d", selected)
	}
}

func TestRepeatButtonClicksOnce(t *testing.T) {
	calls := 0
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		RepeatButton(fc, "Repeat", func() { calls++ })
	}, 240, 80)
	if err := tt.Click("Repeat"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(300 * time.Millisecond)
	if calls != 1 {
		t.Fatalf("a click ran the action %d times", calls)
	}
}

func TestToggleSplitButtonTogglesAndOpensMenu(t *testing.T) {
	pressed := false
	chosen := ""
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		ToggleSplitButton(fc, &pressed, "Bold", []MenuItem{
			{Label: "Italic", OnSelect: func() { chosen = "italic" }},
			{Label: "Underline", OnSelect: func() { chosen = "underline" }},
		})
	}, 400, 240)
	if err := tt.Click("Bold"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(10 * time.Millisecond)
	if !pressed {
		t.Fatal("the leading half did not toggle")
	}
	if err := tt.Click("More options"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(10 * time.Millisecond)
	if !tt.HasText("Italic") {
		t.Fatalf("the menu did not open, texts %v", tt.Texts())
	}
	if err := tt.Click("Italic"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(10 * time.Millisecond)
	if chosen != "italic" {
		t.Fatalf("the menu ran %q", chosen)
	}
}

func TestGridViewSelects(t *testing.T) {
	selected := -1
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		GridView(fc, 6, func(i int) {
			Text(fc, "Cell "+string(rune('0'+i)))
		}, &selected, GridViewProps{Cols: 3})
	}, 480, 300)
	if !tt.HasText("Cell 0") || !tt.HasText("Cell 5") {
		t.Fatalf("the grid shows no cells, texts %v", tt.Texts())
	}
	if err := tt.Click("Cell 4"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(10 * time.Millisecond)
	if selected != 4 {
		t.Fatalf("the grid chose cell %d", selected)
	}
}

func TestSwipeControlRevealsAndRunsAction(t *testing.T) {
	ran := 0
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		SwipeControl(fc, []SwipeAction{
			{Label: "Archive", Icon: Folder, OnSelect: func() { ran++ }},
			{Label: "Delete", Icon: Delete, OnSelect: func() { ran++ }},
		}, func() {
			Text(fc, "Message from Ada")
		})
	}, 480, 160)
	r, ok := tt.Find("Message from Ada")
	if !ok {
		t.Fatalf("the body did not render, texts %v", tt.Texts())
	}
	x, y := r.X+r.W/2, r.Y+r.H/2
	tt.Move(x, y)
	tt.Press(x, y)
	tt.Advance(10 * time.Millisecond)
	tt.Move(x-60, y)
	tt.Advance(10 * time.Millisecond)
	tt.Move(x-140, y)
	tt.Advance(10 * time.Millisecond)
	tt.Release(x-140, y)
	tt.Advance(400 * time.Millisecond)
	if err := tt.Click("Archive"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(10 * time.Millisecond)
	if ran != 1 {
		t.Fatalf("the swipe action ran %d times", ran)
	}
	tt.Advance(400 * time.Millisecond)
	if err := tt.Click("Delete"); err == nil {
		t.Fatal("the row stayed open after its action ran")
	}
}

func TestPlayAnimatedVisualAdvances(t *testing.T) {
	frames := make([]*ui.Bitmap, 6)
	for i := range frames {
		img := image.NewRGBA(image.Rect(0, 0, 16, 16))
		img.Set(0, 0, color.RGBA{R: uint8(i * 40), A: 255})
		frames[i] = ui.NewBitmap(img)
	}
	player := &AnimatedVisualPlayer{Frames: frames, FPS: 30, Playing: true}
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		PlayAnimatedVisual(fc, player)
	}, 200, 200)
	tt.Advance(120 * time.Millisecond)
	if player.Frame == 0 {
		t.Fatal("the player did not advance")
	}
}
