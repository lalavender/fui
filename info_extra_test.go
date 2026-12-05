package fui

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestInfoBarShowsAndDismisses(t *testing.T) {
	dismissed := false
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		if dismissed {
			Text(fc, "Dismissed")
			return
		}
		InfoBar(fc, MessageError, "Deploy failed", InfoBarProps{
			Body:        "Check the build log.",
			Dismissible: true,
			OnDismiss:   func() { dismissed = true },
			Actions:     func() { Body1Strong(fc, "Retry") },
		})
	}, 480, 160)
	if !tt.HasText("Deploy failed") || !tt.HasText("Check the build log.") {
		t.Fatalf("the bar is missing its title or body, texts %v", tt.Texts())
	}
	if !tt.HasText("Retry") {
		t.Fatalf("the bar is missing its actions, texts %v", tt.Texts())
	}
	if err := tt.Click("Dismiss"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(10 * time.Millisecond)
	if !dismissed || tt.HasText("Deploy failed") || !tt.HasText("Dismissed") {
		t.Fatalf("the bar did not dismiss, dismissed %v, texts %v", dismissed, tt.Texts())
	}
}

func TestInfoBarStackTrimsAndDismisses(t *testing.T) {
	s := &InfoBarStackState{}
	s.ShowInfo("Synced", "")
	s.ShowSuccess("Saved", "The note is safe.")
	s.ShowWarning("Low disk", "Free some space.")
	s.ShowError("Upload failed", "Check the connection.")

	if len(s.Items) != 3 {
		t.Fatalf("the stack holds %d bars, want 3", len(s.Items))
	}
	if s.Items[0].Title != "Saved" || s.Items[2].Title != "Upload failed" {
		t.Fatalf("the stack trimmed to %v, want the three newest", s.Items)
	}
	if s.Items[2].Level != MessageError {
		t.Fatalf("the newest bar is level %v, want error", s.Items[2].Level)
	}

	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		Text(fc, "Page")
		InfoBarStack(fc, s)
	}, 640, 400)
	if !tt.HasText("Upload failed") || !tt.HasText("Saved") {
		t.Fatalf("the stack is missing a bar, texts %v", tt.Texts())
	}
	if tt.HasText("Synced") {
		t.Fatalf("the stack shows the oldest bar past three, texts %v", tt.Texts())
	}
	newest, ok := tt.Find("Upload failed")
	if !ok {
		t.Fatalf("no newest bar, texts %v", tt.Texts())
	}
	older, ok := tt.Find("Low disk")
	if !ok {
		t.Fatalf("no older bar, texts %v", tt.Texts())
	}
	if newest.Y >= older.Y {
		t.Errorf("the newest bar is at %v, not above %v", newest.Y, older.Y)
	}

	if err := tt.Click("Dismiss"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(10 * time.Millisecond)
	if len(s.Items) != 2 || tt.HasText("Upload failed") {
		t.Fatalf("dismissing left %d bars, texts %v", len(s.Items), tt.Texts())
	}

	s.Clear()
	tt.Frame()
	tt.Advance(10 * time.Millisecond)
	if len(s.Items) != 0 || tt.HasText("Saved") || tt.HasText("Low disk") {
		t.Fatalf("Clear left bars, texts %v", tt.Texts())
	}
}

func TestProgressRingValue(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		ui.Column(fc.Context).Padding(20).Gap(12).Children(func() {
			ProgressRing(fc, 0.4, ProgressRingProps{Size: 48}).Label("Loading profile")
			ProgressRing(fc, 0, ProgressRingProps{Indeterminate: true}).Label("Connecting")
		})
	}, 320, 180)
	ring, ok := tt.AccessByRole(ui.RoleProgress, "Loading profile")
	if !ok {
		t.Fatalf("no progress ring named Loading profile, texts %v", tt.Texts())
	}
	if ring.Min != 0 || ring.Max != 1 || ring.Now != 0.4 {
		t.Errorf("ring reads %v of %v to %v, want 0.4 of 0 to 1", ring.Now, ring.Min, ring.Max)
	}
	busy, ok := tt.AccessByRole(ui.RoleProgress, "Connecting")
	if !ok {
		t.Fatalf("no indeterminate ring named Connecting, texts %v", tt.Texts())
	}
	if busy.Max != 1 || busy.Now >= busy.Min {
		t.Errorf("the ring of unknown length reads %v of %v to %v, want below %v", busy.Now, busy.Min, busy.Max, busy.Min)
	}
}

func TestEventBusDeliversAndUnregisters(t *testing.T) {
	bus := NewEventBus()
	defer bus.Close()

	var got []string
	off := bus.Register("saved", func(e Event) {
		got = append(got, e.Payload.(string))
	})
	opened := 0
	bus.Register("opened", func(Event) { opened++ })

	bus.Post(Event{Name: "saved", Payload: "one"})
	bus.Post(Event{Name: "closed", Payload: "ignored"})
	if len(got) != 1 || got[0] != "one" {
		t.Fatalf("the handler got %v, want [one]", got)
	}
	if opened != 0 {
		t.Fatalf("the other event reached a handler %d times", opened)
	}

	off()
	off()
	bus.Post(Event{Name: "saved", Payload: "two"})
	if len(got) != 1 {
		t.Fatalf("unregistering still delivered, handler got %v", got)
	}

	bus.Close()
	offAfter := bus.Register("saved", func(Event) { t.Error("a closed bus delivered") })
	offAfter()
	bus.Post(Event{Name: "saved", Payload: "three"})
	if len(got) != 1 {
		t.Fatalf("the closed bus delivered, handler got %v", got)
	}
}
