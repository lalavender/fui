package main

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// assignedPages lists the Collections, Layout and Scrolling pages this
// group of demos owns, with the status each maps onto in this port.
var assignedPages = []struct {
	id     string
	status Status
}{
	{"flipview", Supported},
	{"gridview", Supported},
	{"itemsrepeater", Equivalent},
	{"itemsview", Unavailable},
	{"listview", Equivalent},
	{"pulltorefresh", Unavailable},
	{"tableview", Supported},
	{"treeview", Supported},
	{"border", Equivalent},
	{"canvas", Equivalent},
	{"expander", Supported},
	{"grid", Equivalent},
	{"layoutpanel", Unavailable},
	{"relativepanel", Unavailable},
	{"splitview", Equivalent},
	{"stackpanel", Equivalent},
	{"variablesizedwrapgrid", Equivalent},
	{"viewbox", Equivalent},
	{"wrappanel", Equivalent},
	{"annotatedscrollbar", Unavailable},
	{"pagercontrol", Equivalent},
	{"pipspager", Supported},
	{"scrollview", Equivalent},
	{"scrollviewer", Equivalent},
	{"semanticzoom", Unavailable},
}

// TestAssignedPagesRegistered checks that every page of these groups has a
// demo of the status it maps onto, that a supported page has a build, and
// that an unavailable one says what is missing.
func TestAssignedPagesRegistered(t *testing.T) {
	for _, want := range assignedPages {
		d, ok := demos[want.id]
		if !ok {
			t.Fatalf("%s has no demo registered", want.id)
		}
		if d.Status != want.status {
			t.Errorf("%s is %v, want %v", want.id, d.Status, want.status)
		}
		if d.Status == Supported && d.Build == nil {
			t.Errorf("%s is supported but has no build", want.id)
		}
		if (d.Status == Guidance || d.Status == Unavailable) && d.Build != nil {
			t.Errorf("%s is %v but builds a view", want.id, d.Status)
		}
		if d.Status == Unavailable && d.Note == "" {
			t.Errorf("%s is unavailable but names nothing missing", want.id)
		}
	}
}

// TestAssignedPagesRender draws every page of these groups through the
// app, and checks its name is on the frame.
func TestAssignedPagesRender(t *testing.T) {
	for _, p := range assignedPages {
		page, ok := pageByID[p.id]
		if !ok {
			t.Fatalf("%s is not in the catalog", p.id)
		}
		a := &App{page: p.id}
		tt := ui.NewTester(testView(a), 1240, 840)
		if !tt.HasText(page.Name) {
			t.Errorf("%s did not render its name", p.id)
		}
		if tt.Image() == nil {
			t.Errorf("%s drew no frame", p.id)
		}
		d := demoFor(p.id)
		if d.Build != nil {
			if !tt.HasText("Example") {
				t.Errorf("%s built no example", p.id)
			}
		} else if !tt.HasText(statusTitle(d.Status, page.Name)) {
			t.Errorf("%s shows no message for its status", p.id)
		}
	}
}

// TestAssignedPagesInteract drives four of the demos through the app: a
// cell chosen in the grid view, an expander opened, a pips pager moved,
// and a flip view paged.
func TestAssignedPagesInteract(t *testing.T) {
	t.Run("gridview selects a cell", func(t *testing.T) {
		a := &App{page: "gridview"}
		tt := ui.NewTester(testView(a), 1240, 840)
		if !tt.HasText("Selected: Item 1") {
			t.Fatalf("the grid view showed no selection, texts %v", tt.Texts())
		}
		if err := tt.Click("Item 3"); err != nil {
			t.Fatal(err)
		}
		tt.Advance(50 * time.Millisecond)
		if !tt.HasText("Selected: Item 3") {
			t.Fatalf("the click did not choose the cell, texts %v", tt.Texts())
		}
	})
	t.Run("expander opens", func(t *testing.T) {
		a := &App{page: "expander"}
		tt := ui.NewTester(testView(a), 1240, 840)
		if tt.HasText("The body shows while the header is open.") {
			t.Fatalf("a closed expander showed its body, texts %v", tt.Texts())
		}
		if err := tt.Click("Advanced options"); err != nil {
			t.Fatal(err)
		}
		tt.Advance(300 * time.Millisecond)
		if !tt.HasText("The body shows while the header is open.") {
			t.Fatalf("the header did not open the expander, texts %v", tt.Texts())
		}
	})
	t.Run("pipspager moves", func(t *testing.T) {
		a := &App{page: "pipspager"}
		tt := ui.NewTester(testView(a), 1240, 840)
		if !tt.HasText("Showing page 1 of 5") {
			t.Fatalf("the pips pager started elsewhere, texts %v", tt.Texts())
		}
		if err := tt.Click("Next page"); err != nil {
			t.Fatal(err)
		}
		tt.Advance(50 * time.Millisecond)
		if !tt.HasText("Showing page 2 of 5") {
			t.Fatalf("the next arrow did not move a page, texts %v", tt.Texts())
		}
	})
	t.Run("flipview pages", func(t *testing.T) {
		a := &App{page: "flipview"}
		tt := ui.NewTester(testView(a), 1240, 840)
		if !tt.HasText("Slide one") || tt.HasText("Slide two") {
			t.Fatalf("the flip view started on the wrong page, texts %v", tt.Texts())
		}
		if err := tt.Click("Next page"); err != nil {
			t.Fatal(err)
		}
		tt.Advance(50 * time.Millisecond)
		if !tt.HasText("Slide two") {
			t.Fatalf("the next arrow did not flip the page, texts %v", tt.Texts())
		}
	})
}
