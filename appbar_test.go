package fui

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestAppBarWindowButtons(t *testing.T) {
	w := &Window{}
	dark := 0
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		AppBar(fc, w, AppBarProps{
			Title:         "Fluent",
			Icon:          Settings,
			ShowDark:      true,
			ShowMinimize:  true,
			ShowMaximize:  true,
			ShowClose:     true,
			ShowStayOnTop: true,
			OnDark:        func() { dark++ },
		})
	}, 480, 64)
	if !tt.HasText("Fluent") {
		t.Fatalf("bar shows no title, texts %v", tt.Texts())
	}
	if err := tt.Click("Dark mode"); err != nil {
		t.Fatal(err)
	}
	if dark != 1 {
		t.Fatalf("dark toggle ran %d times", dark)
	}
	if err := tt.Click("Stay on top"); err != nil {
		t.Fatal(err)
	}
	if !w.stayTop {
		t.Fatal("stay on top did not turn on")
	}
	tt.Frame()
	if err := tt.Click("Stop staying on top"); err != nil {
		t.Fatal(err)
	}
	if w.stayTop {
		t.Fatal("stay on top did not turn off")
	}
	// The window of a zero handle does not exist, and these must not panic.
	for _, name := range []string{"Minimize", "Maximize", "Close"} {
		if err := tt.Click(name); err != nil {
			t.Fatal(err)
		}
	}
}

func TestAppBarWithoutAWindow(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		AppBar(fc, nil, AppBarProps{
			Title:        "Framed",
			ShowDark:     true,
			ShowMinimize: true,
			ShowMaximize: true,
			ShowClose:    true,
		})
	}, 480, 64)
	if !tt.HasText("Framed") {
		t.Fatalf("bar shows no title, texts %v", tt.Texts())
	}
	for _, name := range []string{"Close", "Minimize", "Maximize", "Dark mode"} {
		if _, ok := tt.Find(name); ok {
			t.Fatalf("bar with no window draws %q", name)
		}
	}
}

func TestAppBarKeepsClearOfSystemControls(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		AppBar(fc, &Window{}, AppBarProps{
			Title:        "Traffic",
			ShowMinimize: true,
			ShowMaximize: true,
			ShowClose:    true,
		})
	}, 480, 64)
	tt.SetTitleBar(ui.TitleBar{Height: 28, Left: 70, Bottom: 28})
	if _, ok := tt.Find("Minimize"); ok {
		t.Fatal("bar draws its own minimize button beside the system's")
	}
	if _, ok := tt.Find("Maximize"); ok {
		t.Fatal("bar draws its own maximize button beside the system's")
	}
	if _, ok := tt.Find("Close"); !ok {
		t.Fatalf("bar lost its close button, texts %v", tt.Texts())
	}
	title, ok := tt.Find("Traffic")
	if !ok {
		t.Fatalf("bar shows no title, texts %v", tt.Texts())
	}
	if title.X < 70+12 {
		t.Fatalf("title at %v does not keep clear of the traffic lights", title.X)
	}
}
