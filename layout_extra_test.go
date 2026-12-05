package fui

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestSplitLayoutRendersBothPanes(t *testing.T) {
	split := float32(200)
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		SplitLayout(fc, &split, func() {
			Text(fc, "Files")
		}, func() {
			Text(fc, "Editor")
		})
	}, 640, 320)
	for _, want := range []string{"Files", "Editor"} {
		if !tt.HasText(want) {
			t.Errorf("no %q among %v", want, tt.Texts())
		}
	}
	if split != 200 {
		t.Errorf("split moved to %v without input", split)
	}
}

func TestStatusLayoutSwitchesText(t *testing.T) {
	mode := StatusLoading
	retried := 0
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		StatusLayout(fc, mode, StatusLayoutProps{
			OnRetry: func() { retried++ },
			Body:    func() { Text(fc, "Loaded body") },
		})
	}, 480, 320)
	if !tt.HasText("Loading...") {
		t.Fatalf("no loading text, texts %v", tt.Texts())
	}
	mode = StatusEmpty
	tt.Frame()
	if !tt.HasText("Empty") || tt.HasText("Loading...") {
		t.Fatalf("empty state not shown, texts %v", tt.Texts())
	}
	mode = StatusError
	tt.Frame()
	if !tt.HasText("Error") {
		t.Fatalf("no error text, texts %v", tt.Texts())
	}
	if err := tt.Click("Reload"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if retried != 1 {
		t.Fatalf("retry ran %d times", retried)
	}
	mode = StatusSuccess
	tt.Frame()
	if !tt.HasText("Loaded body") {
		t.Fatalf("no success body, texts %v", tt.Texts())
	}
	if tt.HasText("Error") || tt.HasText("Reload") {
		t.Fatalf("error state stayed on success, texts %v", tt.Texts())
	}
}

func TestCarouselAutoplayAdvances(t *testing.T) {
	current := 0
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		Carousel(fc, &current, []func(){
			func() { Text(fc, "First slide") },
			func() { Text(fc, "Second slide") },
		}, CarouselProps{LoopTime: 200 * time.Millisecond})
	}, 480, 360)
	tt.Advance(250 * time.Millisecond)
	if current != 1 {
		t.Fatalf("current %d after one loop, want 1", current)
	}
	tt.Advance(250 * time.Millisecond)
	if current != 0 {
		t.Fatalf("current %d after the last slide, want 0", current)
	}
}

func TestStaggeredLayoutPutsItemsInColumns(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		StaggeredLayout(fc, []func(){
			func() { Text(fc, "One") },
			func() { Text(fc, "Two") },
			func() { Text(fc, "Three") },
		}, StaggeredLayoutProps{Columns: 2})
	}, 640, 320)
	for _, want := range []string{"One", "Two", "Three"} {
		if !tt.HasText(want) {
			t.Errorf("no %q among %v", want, tt.Texts())
		}
	}
}

func TestCarouselDotClickChangesSlide(t *testing.T) {
	current := 0
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		Carousel(fc, &current, []func(){
			func() { Text(fc, "First slide") },
			func() { Text(fc, "Second slide") },
			func() { Text(fc, "Third slide") },
		}, CarouselProps{ShowIndicator: true})
	}, 480, 360)
	if !tt.HasText("First slide") {
		t.Fatalf("first slide missing, texts %v", tt.Texts())
	}
	if err := tt.Click("Slide 2"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if current != 1 {
		t.Fatalf("current %d, want 1", current)
	}
	if !tt.HasText("Second slide") || tt.HasText("First slide") {
		t.Fatalf("slide did not change, texts %v", tt.Texts())
	}
}

func TestFlipViewArrowChangesPage(t *testing.T) {
	current := 0
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		FlipView(fc, &current, []func(){
			func() { Text(fc, "First page") },
			func() { Text(fc, "Second page") },
		})
	}, 480, 380)
	if err := tt.Click("Next page"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if current != 1 {
		t.Fatalf("current %d, want 1", current)
	}
	if !tt.HasText("Second page") {
		t.Fatalf("page did not change, texts %v", tt.Texts())
	}
	// The dots take the focus, and the view takes Left and Right from
	// there.
	if err := tt.Click("Page 1"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if current != 0 {
		t.Fatalf("current %d after the first dot, want 0", current)
	}
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	if current != 1 {
		t.Fatalf("current %d after Right, want 1", current)
	}
	tt.Key(0, ui.KeyLeft)
	tt.Frame()
	if current != 0 {
		t.Fatalf("current %d after Left, want 0", current)
	}
}

func TestTabViewCloseAndAppend(t *testing.T) {
	s := TabViewState{
		Current: 1,
		Tabs: []TabViewTab{
			{Title: "Alpha", Closable: true, Body: func() {}},
			{Title: "Beta", Closable: true, Body: func() {}},
		},
	}
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		TabView(fc, &s)
	}, 480, 240)
	if err := tt.Click("Close Beta"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if len(s.Tabs) != 1 || s.Tabs[0].Title != "Alpha" {
		t.Fatalf("tabs after close: %+v", s.Tabs)
	}
	if s.Current != 0 {
		t.Fatalf("current %d after close, want 0", s.Current)
	}
	if err := tt.Click("Add tab"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if len(s.Tabs) != 2 || s.Tabs[1].Title != "New tab" {
		t.Fatalf("tabs after append: %+v", s.Tabs)
	}
	if s.Current != 1 {
		t.Fatalf("current %d after append, want 1", s.Current)
	}
	if !tt.HasText("New tab") {
		t.Fatalf("new tab not drawn, texts %v", tt.Texts())
	}
}

func TestPivotSwitchesContent(t *testing.T) {
	current := 0
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		Pivot(fc, &current, []string{"Overview", "Activity"}, func() {
			Text(fc, []string{"Overview body", "Activity body"}[current])
		})
	}, 420, 240)
	if !tt.HasText("Overview body") {
		t.Fatalf("no first body, texts %v", tt.Texts())
	}
	if err := tt.Click("Activity"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if current != 1 || !tt.HasText("Activity body") {
		t.Fatalf("pivot stayed on %d, texts %v", current, tt.Texts())
	}
}

func TestPivotItemsShowChosenBody(t *testing.T) {
	current := 1
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		PivotItems(fc, &current, []PivotItem{
			{Title: "One", Body: func() { Text(fc, "Body one") }},
			{Title: "Two", Body: func() { Text(fc, "Body two") }},
		})
	}, 420, 240)
	if !tt.HasText("Body two") || tt.HasText("Body one") {
		t.Fatalf("wrong pivot body, texts %v", tt.Texts())
	}
}

func TestPaginationNextChangesPage(t *testing.T) {
	current := 0
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		Pagination(fc, &current, PaginationProps{PageCount: 9, Editable: true})
	}, 560, 120)
	if err := tt.Click("Next page"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if current != 1 {
		t.Fatalf("current %d after next, want 1", current)
	}
	if err := tt.Click("4"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if current != 3 {
		t.Fatalf("current %d after page 4, want 3", current)
	}
}

func TestPaginationClampsCurrent(t *testing.T) {
	current := 12
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		Pagination(fc, &current, PaginationProps{PageCount: 3})
	}, 320, 120)
	if current != 2 {
		t.Fatalf("current %d clamped, want 2", current)
	}
	if err := tt.Click("3"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if current != 2 {
		t.Fatalf("current %d after the last page, want 2", current)
	}
}

func TestTimelineRendersEntries(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		Timeline(fc, []TimelineItem{
			{Title: "Shipped", Time: "09:12", Body: "The build went out."},
			{Title: "Reviewed", Time: "Yesterday", Body: "Two approvals."},
		})
	}, 420, 320)
	for _, want := range []string{"Shipped", "09:12", "The build went out.", "Reviewed", "Two approvals."} {
		if !tt.HasText(want) {
			t.Errorf("no %q among %v", want, tt.Texts())
		}
	}
}

func TestScrollBarRenders(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		ui.Row(fc.Context).Height(200).Gap(8).Padding(8).Children(func() {
			ScrollBar(fc, ScrollBarProps{Vertical: true, Fraction: 0.5, Visible: 0.25})
			ScrollIndicator(fc, ScrollBarProps{Fraction: 0.2, Visible: 0.5})
		})
	}, 240, 240)
	if got := tt.Image(); got == nil {
		t.Fatal("no frame")
	}
}

func TestTourStepsAndFinish(t *testing.T) {
	s := TourState{Open: true}
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		first := Button(fc, "Open settings")
		second := Button(fc, "Save")
		Tour(fc, &s, []TourStep{
			{Target: first, Title: "Step one", Body: "Turn it on."},
			{Target: second, Title: "Step two", Body: "Then save."},
		})
	}, 640, 420)
	if !tt.HasText("Step one") || !tt.HasText("Turn it on.") {
		t.Fatalf("tour did not open, texts %v", tt.Texts())
	}
	if err := tt.Click("Next"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if s.Index != 1 {
		t.Fatalf("index %d after next, want 1", s.Index)
	}
	if !tt.HasText("Step two") || !tt.HasText("Previous") {
		t.Fatalf("second step not shown, texts %v", tt.Texts())
	}
	if err := tt.Click("Done"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if s.Open {
		t.Fatal("Done left the tour open")
	}
	if tt.HasText("Step two") {
		t.Fatalf("callout stayed after Done, texts %v", tt.Texts())
	}
}
