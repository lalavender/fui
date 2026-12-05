package fui

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestLauncherOpensURL(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		Launcher(fc, "https://example.com/docs", LauncherProps{Label: "Docs"})
	}, 320, 80)
	if err := tt.Click("Docs"); err != nil {
		t.Fatal(err)
	}
	urls := tt.OpenedURLs()
	if len(urls) != 1 || urls[0] != "https://example.com/docs" {
		t.Fatalf("opened %v", urls)
	}
}

func TestHotkeyRejectsInvalidAccelerator(t *testing.T) {
	h, err := NewHotkey("Ctrl+Shift+NotAKey", func() {})
	if err == nil {
		t.Fatal("an invalid accelerator was accepted")
	}
	if h != nil {
		t.Fatalf("an invalid accelerator returned %v", h)
	}
}
