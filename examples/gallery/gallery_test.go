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

// TestOfficialCatalogIsVisible renders each category page and checks the
// components of the official catalogs that the page carries show their
// names, which is the acceptance criterion for the official port.
func TestOfficialCatalogIsVisible(t *testing.T) {
	a := newApp()
	for title, names := range officialByPage {
		index := -1
		for i, pageTitle := range pageTitles {
			if pageTitle == title {
				index = i
			}
		}
		if index < 0 {
			t.Fatalf("%q is not a gallery page", title)
		}
		a.page = index
		tt := ui.NewTester(a.view, 1180, 3200)
		tt.Advance(100 * time.Millisecond)
		for _, name := range names {
			if !tt.HasText(name) {
				t.Errorf("%s: %q is not shown", title, name)
			}
		}
	}
}
