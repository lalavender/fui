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
	a := &App{}
	shots := []struct{ name, page string }{
		{"winui-overview", "overview"},
		{"winui-button", "button"},
		{"winui-listview", "listview"},
		{"winui-chart", "chart"},
		{"winui-navigationview", "navigationview"},
	}
	for _, s := range shots {
		a.page = s.page
		tt := ui.NewTester(testView(a), 1240, 840)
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
