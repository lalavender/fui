package fui

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestMenuBarChoosesItem(t *testing.T) {
	chosen := ""
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		MenuBar(fc, []MenuBarItem{
			{Label: "File", Items: []MenuItem{
				{Label: "New", OnSelect: func() { chosen = "new" }},
				{Label: "Open", OnSelect: func() { chosen = "open" }},
			}},
			{Label: "Edit", Items: []MenuItem{
				{Label: "Copy", OnSelect: func() { chosen = "copy" }},
			}},
		})
	}, 640, 400)

	if err := tt.Click("File"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(10 * time.Millisecond)
	if !tt.HasText("New") {
		t.Fatalf("the File menu did not open, texts %v", tt.Texts())
	}
	if err := tt.Click("New"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(10 * time.Millisecond)
	if chosen != "new" {
		t.Fatalf("OnSelect ran with %q, want new", chosen)
	}
	if tt.HasText("New") {
		t.Fatalf("the menu stayed open after a choice, texts %v", tt.Texts())
	}

	if err := tt.Click("Edit"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(10 * time.Millisecond)
	if !tt.HasText("Copy") {
		t.Fatalf("the Edit menu did not open, texts %v", tt.Texts())
	}
	tt.Key(0, ui.KeyEscape)
	tt.Advance(10 * time.Millisecond)
	if tt.HasText("Copy") {
		t.Fatalf("Escape left the menu open, texts %v", tt.Texts())
	}
}

func TestMenuSeparatorRenders(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		col := ui.Column(fc.Context).Padding(20).Width(240).Gap(4)
		col.Children(func() {
			Text(fc, "Above")
			MenuSeparator(fc)
			Text(fc, "Below")
		})
	}, 320, 140)
	if !tt.HasText("Above") || !tt.HasText("Below") {
		t.Fatalf("the texts around the separator are missing, texts %v", tt.Texts())
	}
	line, ok := tt.AccessByRole(ui.RoleSeparator, "")
	if !ok {
		t.Fatalf("no separator role, texts %v", tt.Texts())
	}
	if line.Bounds.W <= 0 || line.Bounds.H != 1 {
		t.Errorf("separator is %v by %v, want a 1 DIP line", line.Bounds.W, line.Bounds.H)
	}
}

func TestItemDelegateClick(t *testing.T) {
	clicked := 0
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		ui.Column(fc.Context).Padding(20).Width(280).Gap(4).Children(func() {
			ItemDelegate(fc, "Inbox", "12 unread", true, func() { clicked++ })
			ItemDelegate(fc, "Sent", "", false, func() { clicked += 10 })
		})
	}, 360, 160)
	if !tt.HasText("Inbox") || !tt.HasText("12 unread") {
		t.Fatalf("the row is missing its title or subtitle, texts %v", tt.Texts())
	}
	if err := tt.Click("Inbox"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(10 * time.Millisecond)
	if clicked != 1 {
		t.Fatalf("the selected row ran onClick %d times, want once", clicked)
	}
	if err := tt.Click("Sent"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(10 * time.Millisecond)
	if clicked != 11 {
		t.Fatalf("the other row ran onClick %d times in all, want 11", clicked)
	}
}
