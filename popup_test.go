package fui

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestPopupOpensAndClosesWithEscape(t *testing.T) {
	open := false
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		anchor := Button(fc, "Details")
		if anchor.Clicked() {
			open = !open
		}
		Popup(fc, &open, anchor, func() {
			Text(fc, "Popup body")
		}, PopupProps{Width: 240})
	}, 480, 320)
	if err := tt.Click("Details"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(10 * time.Millisecond)
	if !open || !tt.HasText("Popup body") {
		t.Fatalf("popup did not open, open %v, texts %v", open, tt.Texts())
	}
	tt.Key(0, ui.KeyEscape)
	tt.Advance(10 * time.Millisecond)
	if open {
		t.Fatalf("Escape left the popup open, texts %v", tt.Texts())
	}
}

func TestModalPopupBackdropCloses(t *testing.T) {
	open := true
	chosen := false
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		anchor := Button(fc, "Details")
		Popup(fc, &open, anchor, func() {
			Text(fc, "Popup body")
			Button(fc, "Choose", ButtonProps{OnClick: func() { chosen = true }})
		}, PopupProps{Modal: true})
	}, 480, 320)
	if !tt.HasText("Popup body") {
		t.Fatalf("popup did not show, texts %v", tt.Texts())
	}
	if err := tt.Click("Choose"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(10 * time.Millisecond)
	if !chosen || !open {
		t.Fatalf("the backdrop took a press meant for the panel, chosen %v, open %v", chosen, open)
	}
	tt.ClickAt(460, 300)
	tt.Advance(10 * time.Millisecond)
	if open {
		t.Fatalf("a press on the backdrop left the popup open, texts %v", tt.Texts())
	}
}
