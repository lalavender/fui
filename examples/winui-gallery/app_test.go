package main

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"fui"
)

// testView adapts the app to a tester, which renders a plain ui view.
func testView(a *App) func(*ui.Context) {
	return func(c *ui.Context) {
		a.view(fui.Auto(c))
	}
}

// TestEveryPageRenders draws every page of the WinUI 3 Gallery catalog and
// checks its name is on the frame.
func TestEveryPageRenders(t *testing.T) {
	a := &App{}
	for _, p := range pages {
		a.page = p.ID
		tt := ui.NewTester(testView(a), 1240, 840)
		if !tt.HasText(p.Name) {
			t.Fatalf("%s (%s) did not render its name", p.Name, p.ID)
		}
		if tt.Image() == nil {
			t.Fatalf("%s drew no frame", p.ID)
		}
	}
}

// TestSearchFiltersNavigation checks that typing a query narrows the pane.
func TestSearchFiltersNavigation(t *testing.T) {
	a := &App{page: "overview", query: "slider"}
	tt := ui.NewTester(testView(a), 1240, 840)
	if !tt.HasText("Slider") {
		t.Fatal("the slider page is not in the filtered pane")
	}
	if tt.HasText("ColorPicker") {
		t.Fatal("an unrelated page survived the filter")
	}
}
