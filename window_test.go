package fui

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestWindowView(t *testing.T) {
	w := &Window{
		props: WindowProps{Title: "Fluent", ShowStayOnTop: true},
		build: func(c *Context) { Text(c, "Content") },
	}
	tt := ui.NewTester(func(c *ui.Context) { w.view(c) }, 640, 320)
	if !tt.HasText("Fluent") || !tt.HasText("Content") {
		t.Fatalf("shell shows %v", tt.Texts())
	}
	if _, ok := tt.Find("Close"); !ok {
		t.Fatalf("shell has no close button, texts %v", tt.Texts())
	}
	if err := tt.Click("Dark mode"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !w.dark || w.theme == nil || !w.theme.Dark {
		t.Fatalf("dark toggle left dark=%v theme=%v", w.dark, w.theme)
	}
	if !tt.HasText("Light mode") {
		t.Fatalf("bar does not offer the way back to light, texts %v", tt.Texts())
	}
	w.SetTitle("Renamed")
	tt.Frame()
	if !tt.HasText("Renamed") {
		t.Fatalf("bar shows no new title, texts %v", tt.Texts())
	}
	w.InfoBar().ShowInfo("Saved", "The file is on disk.")
	tt.Frame()
	if !tt.HasText("Saved") {
		t.Fatalf("window shows no info bar, texts %v", tt.Texts())
	}
}

func TestWindowViewOnAZeroWindow(t *testing.T) {
	var w Window
	tt := ui.NewTester(func(c *ui.Context) { w.view(c) }, 400, 200)
	for _, name := range []string{"Close", "Minimize", "Maximize", "Dark mode"} {
		if _, ok := tt.Find(name); !ok {
			t.Fatalf("a zero window draws no %q, texts %v", name, tt.Texts())
		}
	}
}

func TestWindowMethodsOnAZeroHandle(t *testing.T) {
	w := &Window{}
	w.Show()
	w.Close()
	w.Minimize()
	w.Maximize()
	w.ToggleMaximize()
	w.SetStayOnTop(true)
	w.SetTitle("Nothing")
	w.SetDark(true)
	if w.Window() != nil {
		t.Fatal("a zero window has a mygo window")
	}
	if w.InfoBar() == nil {
		t.Fatal("a zero window has no info bar stack")
	}
	var nilWindow *Window
	nilWindow.Show()
	nilWindow.Close()
	nilWindow.SetTitle("Nothing")
	nilWindow.SetDark(true)
	if nilWindow.Window() != nil || nilWindow.InfoBar() != nil {
		t.Fatal("a nil window answered with state")
	}
}

func TestWindowDialogView(t *testing.T) {
	d := &WindowDialog{win: &Window{
		props: WindowProps{Title: "Rename", HideMinimize: true, HideMaximize: true},
		build: func(c *Context) { Text(c, "New name") },
	}}
	tt := ui.NewTester(func(c *ui.Context) { d.view(c) }, 400, 240)
	if !tt.HasText("Rename") || !tt.HasText("New name") {
		t.Fatalf("dialog shows %v", tt.Texts())
	}
	if _, ok := tt.Find("Close"); !ok {
		t.Fatalf("dialog has no close button, texts %v", tt.Texts())
	}
	if _, ok := tt.Find("Minimize"); ok {
		t.Fatal("dialog draws a minimize button")
	}
	d.Show()
	d.Close()
	if d.Window() != nil {
		t.Fatal("a dialog of a zero window has a mygo window")
	}
}
