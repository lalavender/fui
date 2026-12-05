package fui

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestDialogOpensAndClosesWithEscape(t *testing.T) {
	open := false
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		if Button(fc, "Rename").Clicked() {
			open = true
		}
		Dialog(fc, &open, "Rename file", func() {
			Text(fc, "Choose a new name for the note.")
		})
	}, 640, 480)
	if err := tt.Click("Rename"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(10 * time.Millisecond)
	if !open {
		t.Fatalf("dialog did not open, texts %v", tt.Texts())
	}
	if !tt.HasText("Choose a new name for the note.") {
		t.Fatalf("dialog body missing, texts %v", tt.Texts())
	}
	tt.Key(0, ui.KeyEscape)
	tt.Advance(10 * time.Millisecond)
	if open {
		t.Fatalf("Escape left the dialog open, texts %v", tt.Texts())
	}
}

func TestDialogKeepsOpenWhenBackdropDoesNotClose(t *testing.T) {
	open := true
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		Dialog(fc, &open, "Unsaved changes", func() {
			Text(fc, "Save before closing.")
		}, DialogProps{CloseOnBackdrop: false})
	}, 640, 480)
	tt.Advance(10 * time.Millisecond)
	if !tt.HasText("Save before closing.") {
		t.Fatalf("dialog body missing, texts %v", tt.Texts())
	}
	tt.ClickAt(4, 4)
	tt.Advance(10 * time.Millisecond)
	if !open {
		t.Fatal("a press on the backdrop closed the dialog")
	}
}

func TestMenuButtonChoosesItem(t *testing.T) {
	chosen := ""
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		MenuButton(fc, "More", []MenuItem{
			{Label: "Rename", OnSelect: func() { chosen = "rename" }},
			{Label: "Duplicate", OnSelect: func() { chosen = "duplicate" }},
		})
	}, 480, 360)
	if err := tt.Click("More"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(10 * time.Millisecond)
	if !tt.HasText("Rename") {
		t.Fatalf("menu did not open, texts %v", tt.Texts())
	}
	if err := tt.Click("Rename"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(10 * time.Millisecond)
	if chosen != "rename" {
		t.Fatalf("OnSelect did not run, chosen %q", chosen)
	}
}

func TestPopoverOpensAndCloses(t *testing.T) {
	open := false
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		anchor := Button(fc, "Filters")
		if anchor.Clicked() {
			open = !open
		}
		Popover(fc, anchor, &open, func() {
			Text(fc, "No filters yet.")
		})
	}, 480, 320)
	if err := tt.Click("Filters"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(10 * time.Millisecond)
	if !open || !tt.HasText("No filters yet.") {
		t.Fatalf("popover did not open, open %v, texts %v", open, tt.Texts())
	}
	tt.Key(0, ui.KeyEscape)
	tt.Advance(10 * time.Millisecond)
	if open {
		t.Fatalf("Escape left the popover open, texts %v", tt.Texts())
	}
}

func TestSplitButtonPrimaryAndMenu(t *testing.T) {
	primary := 0
	chosen := ""
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		SplitButton(fc, "Save", func() { primary++ }, []MenuItem{
			{Label: "Save as", OnSelect: func() { chosen = "save-as" }},
			{Label: "Save a copy", OnSelect: func() { chosen = "save-copy" }},
		}, MenuButtonProps{Appearance: AppearancePrimary})
	}, 480, 320)
	if err := tt.Click("Save"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(10 * time.Millisecond)
	if primary != 1 {
		t.Fatalf("primary action ran %d times", primary)
	}
	if err := tt.Click("More options"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(10 * time.Millisecond)
	if !tt.HasText("Save as") {
		t.Fatalf("split button menu did not open, texts %v", tt.Texts())
	}
	if err := tt.Click("Save as"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(10 * time.Millisecond)
	if chosen != "save-as" {
		t.Fatalf("menu OnSelect did not run, chosen %q", chosen)
	}
}

func TestDrawerDismissCloses(t *testing.T) {
	open := true
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		Drawer(fc, &open, "Filters", func() {
			Text(fc, "Filter body")
		}, DrawerProps{Placement: DrawerLeft})
	}, 640, 420)
	if !tt.HasText("Filter body") {
		t.Fatalf("drawer body missing, texts %v", tt.Texts())
	}
	if err := tt.Click("Close"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(10 * time.Millisecond)
	if open {
		t.Fatal("the dismiss button left the drawer open")
	}
}

func TestTooltipShowsOnHover(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		Tooltip(fc, Button(fc, "Share"), "Share with others")
	}, 320, 120)
	r, ok := tt.Find("Share")
	if !ok {
		t.Fatalf("no Share button, texts %v", tt.Texts())
	}
	tt.Move(r.X+r.W/2, r.Y+r.H/2)
	tt.Advance(900 * time.Millisecond)
	if !tt.HasText("Share with others") {
		t.Fatalf("tip did not show, texts %v", tt.Texts())
	}
}

func TestMenuAnchoredToElement(t *testing.T) {
	chosen := ""
	open := true
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		Menu(fc, &open, Button(fc, "Anchor"), []MenuItem{
			{Label: "Rename", OnSelect: func() { chosen = "rename" }},
		})
	}, 480, 320)
	if !tt.HasText("Rename") {
		t.Fatalf("menu did not show, texts %v", tt.Texts())
	}
	if err := tt.Click("Rename"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(10 * time.Millisecond)
	if chosen != "rename" {
		t.Fatalf("OnSelect did not run, chosen %q", chosen)
	}
}

func TestContextMenuChoosesItem(t *testing.T) {
	chosen := ""
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		ContextMenu(fc, Button(fc, "Row"), []MenuItem{
			{Label: "Duplicate", OnSelect: func() { chosen = "duplicate" }},
		})
	}, 480, 320)
	if err := tt.RightClick("Row"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(10 * time.Millisecond)
	if !tt.HasText("Duplicate") {
		t.Fatalf("context menu did not open, texts %v", tt.Texts())
	}
	if err := tt.Click("Duplicate"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(10 * time.Millisecond)
	if chosen != "duplicate" {
		t.Fatalf("OnSelect did not run, chosen %q", chosen)
	}
}

func TestTeachingBubbleCloses(t *testing.T) {
	open := true
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		TeachingBubble(fc, Button(fc, "Start"), &open, "New here?", "Pick a note.")
	}, 480, 320)
	if !tt.HasText("Pick a note.") {
		t.Fatalf("bubble did not show, texts %v", tt.Texts())
	}
	if err := tt.Click("Got it"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(10 * time.Millisecond)
	if open {
		t.Fatal("Got it left the bubble open")
	}
}

func TestCoachmarkShowsBubble(t *testing.T) {
	open := true
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		Coachmark(fc, Button(fc, "Target"), &open, "Look here", "The beacon marks it.")
	}, 480, 320)
	if !tt.HasText("The beacon marks it.") {
		t.Fatalf("coachmark did not show its bubble, texts %v", tt.Texts())
	}
	if err := tt.Click("Got it"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(10 * time.Millisecond)
	if open {
		t.Fatal("Got it left the coachmark open")
	}
}
