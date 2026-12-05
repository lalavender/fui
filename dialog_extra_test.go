package fui

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestContentDialogButtonsRunAndClose(t *testing.T) {
	tests := []struct {
		name   string
		button string
	}{
		{"neutral", "Later"},
		{"negative", "Cancel"},
		{"positive", "Delete"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			open := true
			runs := 0
			props := ContentDialogProps{
				Title:        "Confirm delete",
				Message:      "The note moves to the trash.",
				NeutralText:  "Later",
				NegativeText: "Cancel",
				PositiveText: "Delete",
				OnNeutral:    func() { runs++ },
				OnNegative:   func() { runs++ },
				OnPositive:   func() { runs++ },
			}
			tt := ui.NewTester(func(c *ui.Context) {
				fc := New(c, Light())
				ContentDialog(fc, &open, props)
			}, 640, 420)
			if !tt.HasText("Confirm delete") {
				t.Fatalf("dialog title missing, texts %v", tt.Texts())
			}
			if err := tt.Click(tc.button); err != nil {
				t.Fatal(err)
			}
			tt.Advance(10 * time.Millisecond)
			if open {
				t.Fatalf("%s left the dialog open, texts %v", tc.button, tt.Texts())
			}
			if runs != 1 {
				t.Fatalf("%s ran %d callbacks, want 1", tc.button, runs)
			}
		})
	}
}

func TestContentDialogHidesEmptyButtons(t *testing.T) {
	open := true
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		ContentDialog(fc, &open, ContentDialogProps{
			Title:        "Saved",
			Message:      "The note is up to date.",
			PositiveText: "OK",
		})
	}, 480, 320)
	if tt.HasText("Cancel") || tt.HasText("Later") {
		t.Fatalf("empty labels still show buttons, texts %v", tt.Texts())
	}
	if !tt.HasText("OK") {
		t.Fatalf("the positive button is missing, texts %v", tt.Texts())
	}
}

func TestWindowResultLauncherRendersNothingWhileClosed(t *testing.T) {
	open := false
	called := false
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		WindowResultLauncher(fc, &open, FileOpen, func(FileResult) {
			called = true
		}, FileResultLauncherProps{Title: "Open a note", DefaultPath: "/tmp"})
	}, 320, 200)
	if len(tt.Texts()) != 0 {
		t.Fatalf("a closed launcher shows %v", tt.Texts())
	}
	if called {
		t.Fatal("a closed launcher called onResult")
	}
	if open {
		t.Fatal("a closed launcher opened the picker")
	}
}
