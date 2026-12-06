package main

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// openAppPage draws one page of the gallery in a tester, at the window
// size the app opens with.
func openAppPage(t *testing.T, page string) *ui.Tester {
	t.Helper()
	a := &App{page: page}
	return ui.NewTester(testView(a), 1240, 840)
}

// TestAssignedDemosRegistered checks that every page this file owns has a
// demo, that a supported or equivalent page with no example explains
// itself, and that no page claims support without an example.
func TestAssignedDemosRegistered(t *testing.T) {
	for _, id := range appDemoPages {
		if _, ok := pageByID[id]; !ok {
			t.Fatalf("%s is not a page of the catalog", id)
		}
		d, ok := demos[id]
		if !ok {
			t.Fatalf("%s has no demo registered", id)
		}
		switch {
		case d.Status == Supported && d.Build == nil:
			t.Fatalf("%s is supported but has no Build", id)
		case d.Status == Unavailable && d.Build != nil:
			t.Fatalf("%s is unavailable but builds an example", id)
		}
		if d.Build == nil && d.Note == "" {
			t.Fatalf("%s has neither an example nor a note", id)
		}
	}
}

// TestAssignedPagesRender draws every page this file owns through the app
// and checks its name and its status badge reach the frame.
func TestAssignedPagesRender(t *testing.T) {
	for _, id := range appDemoPages {
		p := pageByID[id]
		tt := openAppPage(t, id)
		if !tt.HasText(p.Name) {
			t.Fatalf("%s did not render its name %q, texts %v", id, p.Name, tt.Texts())
		}
		if status := demoFor(id).Status.String(); !tt.HasText(status) {
			t.Fatalf("%s did not render its status %q, texts %v", id, status, tt.Texts())
		}
		if tt.Image() == nil {
			t.Fatalf("%s drew no frame", id)
		}
	}
}

// TestDemoInteractions works the pages that open something or choose
// something: a dialog, a tab, a menu, a popup, a trail and a selector.
func TestDemoInteractions(t *testing.T) {
	const tick = 10 * time.Millisecond

	t.Run("a content dialog opens and closes", func(t *testing.T) {
		tt := openAppPage(t, "contentdialog")
		if err := tt.Click("Show dialog"); err != nil {
			t.Fatal(err)
		}
		tt.Advance(tick)
		if !tt.HasText("Delete this file?") {
			t.Fatalf("the dialog did not open, texts %v", tt.Texts())
		}
		if err := tt.Click("Cancel"); err != nil {
			t.Fatal(err)
		}
		tt.Advance(tick)
		if tt.HasText("Delete this file?") {
			t.Fatalf("the dialog stayed open, texts %v", tt.Texts())
		}
	})

	t.Run("a tab view chooses a tab", func(t *testing.T) {
		tt := openAppPage(t, "tabview")
		if !tt.HasText("The properties page.") {
			t.Fatalf("the first tab did not build, texts %v", tt.Texts())
		}
		if err := tt.Click("History"); err != nil {
			t.Fatal(err)
		}
		tt.Advance(tick)
		if !tt.HasText("The history page.") {
			t.Fatalf("the second tab did not build, texts %v", tt.Texts())
		}
	})

	t.Run("a menu bar opens and runs a command", func(t *testing.T) {
		tt := openAppPage(t, "menubar")
		if err := tt.Click("File"); err != nil {
			t.Fatal(err)
		}
		tt.Advance(tick)
		if !tt.HasText("Save") {
			t.Fatalf("the File menu did not open, texts %v", tt.Texts())
		}
		if err := tt.Click("New"); err != nil {
			t.Fatal(err)
		}
		tt.Advance(tick)
		if !tt.HasText("Last command: New") {
			t.Fatalf("the command did not run, texts %v", tt.Texts())
		}
		if tt.HasText("Save") {
			t.Fatalf("the menu stayed open after a choice, texts %v", tt.Texts())
		}
	})

	t.Run("a popup opens and closes", func(t *testing.T) {
		tt := openAppPage(t, "popup")
		if err := tt.Click("Show popup"); err != nil {
			t.Fatal(err)
		}
		tt.Advance(tick)
		if !tt.HasText("A popup panel") {
			t.Fatalf("the popup did not open, texts %v", tt.Texts())
		}
		if err := tt.Click("Close"); err != nil {
			t.Fatal(err)
		}
		tt.Advance(tick)
		if tt.HasText("A popup panel") {
			t.Fatalf("the popup stayed open, texts %v", tt.Texts())
		}
	})

	t.Run("a breadcrumb bar goes back", func(t *testing.T) {
		tt := openAppPage(t, "breadcrumbbar")
		if !tt.HasText("Chosen: Components (3 of 3)") {
			t.Fatalf("the trail did not start at its last item, texts %v", tt.Texts())
		}
		if err := tt.Click("Library"); err != nil {
			t.Fatal(err)
		}
		tt.Advance(tick)
		if !tt.HasText("Chosen: Library (2 of 3)") {
			t.Fatalf("the trail did not go back, texts %v", tt.Texts())
		}
	})

	t.Run("a selector bar chooses", func(t *testing.T) {
		tt := openAppPage(t, "selectorbar")
		if err := tt.Click("Archived"); err != nil {
			t.Fatal(err)
		}
		tt.Advance(tick)
		if !tt.HasText("Showing: Archived") {
			t.Fatalf("the bar did not choose, texts %v", tt.Texts())
		}
	})
}
