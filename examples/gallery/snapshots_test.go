package main

import (
	"image/png"
	"os"
	"testing"

	"github.com/egoist/mygo/ui"
)

// TestSnapshots regenerates the screenshots in docs/screenshots. Run it
// with FUI_SNAPSHOTS=1 from the repository root.
func TestSnapshots(t *testing.T) {
	if os.Getenv("FUI_SNAPSHOTS") == "" {
		t.Skip("set FUI_SNAPSHOTS=1 to regenerate docs/screenshots")
	}
	a := newApp()
	shots := []struct {
		name string
		page int
		dark bool
	}{
		{"light-overview", 0, false},
		{"light-choice", 3, false},
		{"light-display", 8, false},
		{"light-surfaces", 11, false},
		{"light-layout", 12, false},
		{"light-media", 13, false},
		{"light-menus", 14, false},
		{"light-shell", 15, false},
		{"light-official", 16, false},
		{"light-legacy", 17, false},
		{"light-windows", 18, false},
		{"light-tokens", 19, false},
		{"dark-display", 8, true},
		{"dark-media", 13, true},
		{"dark-shell", 15, true},
		{"dark-official", 16, true},
	}
	for _, s := range shots {
		a.page, a.dark = s.page, s.dark
		tt := ui.NewTester(a.view, 1180, 820)
		tt.Advance(60e6)
		f, err := os.Create("../../docs/screenshots/" + s.name + ".png")
		if err != nil {
			t.Fatal(err)
		}
		if err := png.Encode(f, tt.Image()); err != nil {
			t.Fatal(err)
		}
		f.Close()
	}
}
