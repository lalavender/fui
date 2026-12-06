package fui

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestActivityItemShowsTitleAndTime(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		ui.Column(fc.Context).Padding(20).Children(func() {
			ActivityItem(fc, "Ada parked build 412", "2 minutes ago", ActivityItemProps{
				PersonaName: "Ada Lovelace",
				Body:        "The nightly build is green again.",
			})
		})
	}, 480, 140)
	if !tt.HasText("Ada parked build 412") || !tt.HasText("2 minutes ago") {
		t.Fatalf("the row misses its title or its time, texts %v", tt.Texts())
	}
	if !tt.HasText("The nightly build is green again.") || !tt.HasText("AL") {
		t.Fatalf("the row misses its body or the persona, texts %v", tt.Texts())
	}
}

func TestAnnouncedOncePerChange(t *testing.T) {
	text := "Saved"
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		Announced(fc, text)
	}, 240, 80)
	if got := tt.Announcements(); len(got) != 1 || got[0] != "Saved" {
		t.Fatalf("announced %q on the first text, want Saved once", got)
	}
	tt.Frame()
	if got := tt.Announcements(); len(got) != 0 {
		t.Fatalf("announced %q though the text did not change", got)
	}
	text = "All changes saved"
	tt.Frame()
	if got := tt.Announcements(); len(got) != 1 || got[0] != "All changes saved" {
		t.Fatalf("announced %q on the new text, want All changes saved once", got)
	}
}

func TestAutofillSuggestsAndCommits(t *testing.T) {
	value, committed := "", ""
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		ui.Column(fc.Context).Padding(20).Children(func() {
			Autofill(fc, &value, []string{"Ada Lovelace", "Alan Turing"}, AutoSuggestBoxProps{
				Placeholder: "Assignee",
				OnCommit:    func(v string) { committed = v },
			})
		})
	}, 320, 300)
	tt.ClickAt(120, 36)
	tt.Advance(10 * time.Millisecond)
	if !tt.HasText("Alan Turing") {
		t.Fatalf("the popup does not list the suggestions, texts %v", tt.Texts())
	}
	tt.Type("ada")
	tt.Advance(10 * time.Millisecond)
	if !tt.HasText("Ada Lovelace") || tt.HasText("Alan Turing") {
		t.Fatalf("the popup does not filter the suggestions, texts %v", tt.Texts())
	}
	tt.Key(0, ui.KeyEnter)
	tt.Advance(10 * time.Millisecond)
	if value != "Ada Lovelace" || committed != "Ada Lovelace" {
		t.Fatalf("the field holds %q and committed %q, texts %v", value, committed, tt.Texts())
	}
}

func TestButtonGridRunsCell(t *testing.T) {
	chosen := ""
	items := []ButtonGridItem{
		{Label: "Save", Icon: Checkmark, OnClick: func() { chosen = "Save" }},
		{Label: "Undo", Icon: ChevronLeft, OnClick: func() { chosen = "Undo" }},
		{Label: "Share", Icon: Mail, OnClick: func() { chosen = "Share" }},
		{Label: "Print", Icon: More, OnClick: func() { chosen = "Print" }},
	}
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		ui.Column(fc.Context).Padding(20).Children(func() {
			ButtonGrid(fc, items)
		})
	}, 480, 260)
	for _, label := range []string{"Save", "Undo", "Share", "Print"} {
		if !tt.HasText(label) {
			t.Fatalf("the grid misses %q, texts %v", label, tt.Texts())
		}
	}
	if err := tt.Click("Undo"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(10 * time.Millisecond)
	if chosen != "Undo" {
		t.Fatalf("the cell ran %q, want Undo", chosen)
	}
}

func TestDocumentCardShowsTitleAndPreview(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		ui.Column(fc.Context).Padding(20).Children(func() {
			DocumentCard(fc, "Q3 report", DocumentCardProps{
				Subtitle: "PDF, 2 pages",
				Preview:  func() { Body2(fc, "Charts of the quarter") },
				Actions:  func() { Button(fc, "Open") },
			})
		})
	}, 320, 320)
	for _, want := range []string{"Q3 report", "PDF, 2 pages", "Charts of the quarter", "Open"} {
		if !tt.HasText(want) {
			t.Fatalf("the card misses %q, texts %v", want, tt.Texts())
		}
	}
}

func TestHoverCardShowsBody(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		ui.Column(fc.Context).Padding(20).Children(func() {
			HoverCard(fc, Button(fc, "Ada Lovelace"), func() {
				ui.Column(fc.Context).Gap(2).Children(func() {
					Body1Strong(fc, "Ada Lovelace")
					Caption1(fc, "Mathematician, 1815 to 1852")
				})
			})
		})
	}, 640, 300)
	r, ok := tt.Find("Ada Lovelace")
	if !ok {
		t.Fatalf("no anchor, texts %v", tt.Texts())
	}
	tt.Move(r.X+r.W/2, r.Y+r.H/2)
	tt.Advance(900 * time.Millisecond)
	if !tt.HasText("Mathematician, 1815 to 1852") {
		t.Fatalf("the hover card did not show, texts %v", tt.Texts())
	}
}

func TestWeeklyDayPickerWeeksAndPicks(t *testing.T) {
	date := time.Date(2026, time.December, 9, 9, 0, 0, 0, time.UTC)
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		ui.Column(fc.Context).Padding(20).Children(func() {
			WeeklyDayPicker(fc, &date)
		})
	}, 460, 140)
	if !tt.HasText("December 9, 2026") {
		t.Fatalf("the week of the date does not show, texts %v", tt.Texts())
	}
	if err := tt.Click("Next week"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(10 * time.Millisecond)
	if !tt.HasText("December 16, 2026") || tt.HasText("December 9, 2026") {
		t.Fatalf("the chevron did not page the week, texts %v", tt.Texts())
	}
	if err := tt.Click("Wednesday, December 16, 2026"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(10 * time.Millisecond)
	if !sameDate(date, time.Date(2026, time.December, 16, 12, 0, 0, 0, time.UTC)) {
		t.Fatalf("the day chosen is %v, want December 16 at noon", date)
	}
}

func TestShimmeredDetailsListLoads(t *testing.T) {
	m := &TableModel{
		Columns: []TableColumn{{Header: "Name", Width: 160}, {Header: "Owner"}},
		Rows:    [][]string{{"Alpha", "Ada"}, {"Beta", "Grace"}},
	}
	state := &TableViewState{Selected: -1, EditingRow: -1, EditingCol: -1}
	loading := true
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		ui.Column(fc.Context).Padding(20).Children(func() {
			ShimmeredDetailsList(fc, m, state, loading)
		})
	}, 480, 400)
	if !tt.HasText("Name") || !tt.HasText("Owner") {
		t.Fatalf("the header is not there while loading, texts %v", tt.Texts())
	}
	if tt.HasText("Alpha") || tt.HasText("Beta") {
		t.Fatalf("the real rows show while loading, texts %v", tt.Texts())
	}
	// The placeholder rows draw their bars in the recessed background.
	img := tt.Image()
	if img == nil {
		t.Fatal("no frame")
	}
	fill := Light().C.NeutralBackground3
	shimmered := false
	for y := 56; y < 296 && !shimmered; y++ {
		for x := 24; x < 456; x++ {
			if c := img.RGBAAt(x, y); c.R == fill.R && c.G == fill.G && c.B == fill.B {
				shimmered = true
				break
			}
		}
	}
	if !shimmered {
		t.Fatal("no shimmer bar under the header while loading")
	}
	loading = false
	tt.Frame()
	if !tt.HasText("Alpha") || !tt.HasText("Beta") {
		t.Fatalf("the rows do not show once loaded, texts %v", tt.Texts())
	}
}
