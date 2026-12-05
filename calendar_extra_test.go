package fui

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestCalendarPickerPicksDay(t *testing.T) {
	date := time.Date(2026, time.January, 2, 0, 0, 0, 0, time.Local)
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		ui.Column(fc.Context).Padding(20).Children(func() {
			CalendarPicker(fc, &date)
		})
	}, 400, 480)
	if !tt.HasText("Jan 2, 2026") {
		t.Fatalf("the field shows %v", tt.Texts())
	}
	if err := tt.Click("Jan 2, 2026"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(10 * time.Millisecond)
	if _, ok := tt.Find("15"); !ok {
		t.Fatalf("the calendar did not open, texts %v", tt.Texts())
	}
	if err := tt.Click("15"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(10 * time.Millisecond)
	if got := date.Format("2006-01-02"); got != "2026-01-15" {
		t.Fatalf("date is %s, texts %v", got, tt.Texts())
	}
	if !tt.HasText("Jan 15, 2026") {
		t.Fatalf("the field does not show the day chosen, texts %v", tt.Texts())
	}
	if _, ok := tt.Find("16"); ok {
		t.Fatal("the calendar stayed open after a day was chosen")
	}
}

func TestCalendarPickerKeepsDaysInRange(t *testing.T) {
	date := time.Date(2026, time.January, 2, 0, 0, 0, 0, time.Local)
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		ui.Column(fc.Context).Padding(20).Children(func() {
			CalendarPicker(fc, &date, CalendarPickerProps{
				From: time.Date(2026, time.January, 1, 0, 0, 0, 0, time.Local),
				To:   time.Date(2026, time.January, 10, 0, 0, 0, 0, time.Local),
			})
		})
	}, 400, 480)
	if err := tt.Click("Jan 2, 2026"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(10 * time.Millisecond)
	if err := tt.Click("15"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(10 * time.Millisecond)
	if got := date.Format("2006-01-02"); got != "2026-01-02" {
		t.Fatalf("date is %s after a day past To, want 2026-01-02", got)
	}
	if _, ok := tt.Find("15"); !ok {
		t.Fatal("the calendar closed on a day out of range")
	}
	if err := tt.Click("5"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(10 * time.Millisecond)
	if got := date.Format("2006-01-02"); got != "2026-01-05" {
		t.Fatalf("date is %s after a day in range, want 2026-01-05", got)
	}
	if _, ok := tt.Find("16"); ok {
		t.Fatal("the calendar stayed open after a day in range was chosen")
	}
}

func TestCalendarPickerCloses(t *testing.T) {
	date := time.Time{}
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		ui.Column(fc.Context).Padding(20).Children(func() {
			CalendarPicker(fc, &date)
		})
	}, 400, 480)
	if !tt.HasText("Pick a date") {
		t.Fatalf("the empty field shows %v", tt.Texts())
	}
	if err := tt.Click("Pick a date"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(10 * time.Millisecond)
	if _, ok := tt.Find("15"); !ok {
		t.Fatalf("the calendar did not open, texts %v", tt.Texts())
	}
	tt.Key(0, ui.KeyEscape)
	tt.Advance(10 * time.Millisecond)
	if _, ok := tt.Find("15"); ok {
		t.Fatal("the calendar stayed open after Escape")
	}
	if err := tt.Click("Pick a date"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(10 * time.Millisecond)
	if _, ok := tt.Find("15"); !ok {
		t.Fatalf("the calendar did not open again, texts %v", tt.Texts())
	}
	// A press outside the panel, below the calendar.
	tt.ClickAt(10, 460)
	tt.Advance(10 * time.Millisecond)
	if _, ok := tt.Find("15"); ok {
		t.Fatal("the calendar stayed open after an outside press")
	}
}
