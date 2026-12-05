package fui

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestToastStackDismissRemovesOne(t *testing.T) {
	toasts := []ToastProps{
		{Title: "Saved", Body: "Your note is saved."},
		{Title: "Synced", Body: "All changes are on the server."},
	}
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		ToastStack(fc, &toasts)
	}, 640, 400)
	if !tt.HasText("Saved") || !tt.HasText("Synced") {
		t.Fatalf("toasts did not show, texts %v", tt.Texts())
	}
	if err := tt.Click("Dismiss"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(10 * time.Millisecond)
	if len(toasts) != 1 {
		t.Fatalf("slice holds %d toasts, want 1", len(toasts))
	}
}

func TestToastRunsOnDismiss(t *testing.T) {
	dismissed := 0
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		Toast(fc, ToastProps{
			Title:     "Upload failed",
			Body:      "report.pdf",
			Level:     MessageError,
			OnDismiss: func() { dismissed++ },
		})
	}, 480, 240)
	if err := tt.Click("Dismiss"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(10 * time.Millisecond)
	if dismissed != 1 {
		t.Fatalf("OnDismiss ran %d times", dismissed)
	}
}
