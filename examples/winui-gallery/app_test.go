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

// TestCatalogCoverage checks the acceptance table of the port: every page
// of the WinUI 3 Gallery catalog has a demo entry with a status, every
// supported page has a builder, and every guidance or unavailable page
// says why.
func TestCatalogCoverage(t *testing.T) {
	if len(pages) != 127 {
		t.Fatalf("catalog has %d pages, want 127", len(pages))
	}
	groups := map[string]bool{}
	counts := map[Status]int{}
	for _, p := range pages {
		groups[p.Group] = true
		demo, ok := demos[p.ID]
		if !ok {
			t.Errorf("%s (%s) has no demo entry", p.Name, p.ID)
			continue
		}
		counts[demo.Status]++
		if demo.Status == Supported && demo.Build == nil {
			t.Errorf("%s is supported but has no builder", p.ID)
		}
		if (demo.Status == Guidance || demo.Status == Unavailable) && demo.Note == "" {
			t.Errorf("%s is %s without a note", p.ID, demo.Status)
		}
	}
	if len(groups) != 19 {
		t.Fatalf("catalog has %d groups, want 19", len(groups))
	}
	t.Logf("supported=%d equivalent=%d guidance=%d unavailable=%d",
		counts[Supported], counts[Equivalent], counts[Guidance], counts[Unavailable])
}
