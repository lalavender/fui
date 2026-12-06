package main

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"fui"
)

// TestEveryPageRenders draws each page and checks its heading, so a
// component that panics or builds nothing fails here before a window opens.
func TestEveryPageRenders(t *testing.T) {
	a := newApp()
	for i, title := range pageTitles {
		a.page = i
		tt := ui.NewTester(a.view, 1180, 820)
		tt.Advance(50 * time.Millisecond)
		if !tt.HasText(title) {
			t.Fatalf("page %d has no %q heading, texts %v", i, title, tt.Texts())
		}
		if tt.Image() == nil {
			t.Fatalf("page %d drew no frame", i)
		}
	}
}

func TestDarkThemeRenders(t *testing.T) {
	a := newApp()
	a.dark = true
	a.page = 11
	tt := ui.NewTester(a.view, 1180, 820)
	if !tt.HasText("Tokens") || tt.Image() == nil {
		t.Fatal("the dark tokens page did not draw")
	}
}

func TestDialogOpensAndCloses(t *testing.T) {
	a := newApp()
	a.page = 7
	tt := ui.NewTester(a.view, 1180, 820)
	if err := tt.Click("Open dialog"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(20 * time.Millisecond)
	if !a.dialog || !tt.HasText("Rename this file") {
		t.Fatalf("dialog did not open, texts %v", tt.Texts())
	}
	tt.Key(0, ui.KeyEscape)
	tt.Advance(20 * time.Millisecond)
	if a.dialog {
		t.Fatal("Escape left the dialog open")
	}
}

func TestToastStackDismisses(t *testing.T) {
	a := newApp()
	a.page = 7
	tt := ui.NewTester(a.view, 1180, 820)
	if err := tt.Click("Show a toast"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(20 * time.Millisecond)
	if len(a.toasts) != 1 || !tt.HasText("Meeting in 5 minutes") {
		t.Fatalf("toast did not show, %d toasts, texts %v", len(a.toasts), tt.Texts())
	}
	if err := tt.Click("Dismiss"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(20 * time.Millisecond)
	if len(a.toasts) != 0 {
		t.Fatal("dismiss left the toast in the stack")
	}
}

var _ = fui.Light

// TestOfficialCatalogIsVisible renders the three official-catalog pages and
// checks every component of the gap report shows its name, which is the
// acceptance criterion for the official port.
func TestOfficialCatalogIsVisible(t *testing.T) {
	pages := []struct {
		title string
		demos []officialDemo
	}{
		{"Official v9", officialV9Demos},
		{"Legacy v8", legacyDemos},
		{"Windows & web", windowsDemos},
	}
	a := newApp()
	for _, page := range pages {
		index := -1
		for i, title := range pageTitles {
			if title == page.title {
				index = i
			}
		}
		if index < 0 {
			t.Fatalf("%q is not a gallery page", page.title)
		}
		a.page = index
		tt := ui.NewTester(a.view, 1180, 2600)
		tt.Advance(100 * time.Millisecond)
		for _, demo := range page.demos {
			if !tt.HasText(demo.Name) {
				t.Errorf("%s: %q is not shown", page.title, demo.Name)
			}
		}
	}
}
