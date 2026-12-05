package main

import (
	"image/png"
	"os"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestSnapshots(t *testing.T) {
	a := newApp()
	shots := []struct {
		name string
		page int
		dark bool
	}{
		{"light-overview", 0, false},
		{"light-choice", 3, false},
		{"light-display", 8, false},
		{"light-tokens", 11, false},
		{"dark-display", 8, true},
		{"dark-overlays", 7, true},
	}
	for _, s := range shots {
		a.page, a.dark = s.page, s.dark
		tt := ui.NewTester(a.view, 1180, 820)
		img := tt.Image()
		if img == nil {
			t.Fatalf("%s: no frame", s.name)
		}
		f, err := os.Create("../../docs/screenshots/" + s.name + ".png")
		if err != nil {
			t.Fatal(err)
		}
		if err := png.Encode(f, img); err != nil {
			t.Fatal(err)
		}
		f.Close()
	}
}
