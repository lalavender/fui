package fui

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestRouterNavigateAndBack(t *testing.T) {
	r := NewRouter(
		Route{Path: "/", View: func(c *Context) { Text(c, "Home") }},
		Route{Path: "/notes", View: func(c *Context) { Text(c, "Notes") }},
	)
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		r.View(fc)
	}, 480, 240)
	if !tt.HasText("Home") {
		t.Fatalf("router shows no first page, texts %v", tt.Texts())
	}
	if got := r.Current(); got != "/" {
		t.Fatalf("current page %q", got)
	}
	r.Navigate("/notes")
	tt.Frame()
	tt.Advance(300 * time.Millisecond)
	if got := r.Current(); got != "/notes" {
		t.Fatalf("current page %q", got)
	}
	if !tt.HasText("Notes") || tt.HasText("Home") {
		t.Fatalf("after navigating the router shows %v", tt.Texts())
	}
	r.Back()
	tt.Frame()
	tt.Advance(300 * time.Millisecond)
	if got := r.Current(); got != "/" {
		t.Fatalf("current page %q", got)
	}
	if !tt.HasText("Home") || tt.HasText("Notes") {
		t.Fatalf("after going back the router shows %v", tt.Texts())
	}
	r.Navigate("/missing")
	tt.Frame()
	tt.Advance(300 * time.Millisecond)
	if !tt.HasText("Not found") {
		t.Fatalf("a missing page shows %v", tt.Texts())
	}
}
