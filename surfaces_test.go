package fui

import (
	"errors"
	"image/color"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestExpanderToggles(t *testing.T) {
	open := false
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		Expander(fc, "Details", &open, func() {
			Text(fc, "Expanded body")
		}, ExpanderProps{Hint: "More settings"})
	}, 400, 240)
	if tt.HasText("Expanded body") {
		t.Fatalf("a closed expander shows its body, texts %v", tt.Texts())
	}
	if err := tt.Click("Details"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(250 * time.Millisecond)
	if !open || !tt.HasText("Expanded body") {
		t.Fatalf("the header did not open it, open %v, texts %v", open, tt.Texts())
	}
	if err := tt.Click("Details"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(250 * time.Millisecond)
	if open || tt.HasText("Expanded body") {
		t.Fatalf("the header did not close it, open %v, texts %v", open, tt.Texts())
	}
}

func TestLoaderCoversWhileLoading(t *testing.T) {
	loading := true
	clicks := 0
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		Loader(fc, loading, func() {
			Button(fc, "Behind", ButtonProps{OnClick: func() { clicks++ }})
		}, LoaderProps{Text: "Loading files…"})
	}, 320, 160)
	if !tt.HasText("Loading files…") {
		t.Fatalf("no caption while loading, texts %v", tt.Texts())
	}
	behind, ok := tt.Find("Behind")
	if !ok {
		t.Fatalf("no covered button, texts %v", tt.Texts())
	}
	// ClickAt, since the veil is the input target over the button.
	tt.ClickAt(behind.X+behind.W/2, behind.Y+behind.H/2)
	tt.Advance(10 * time.Millisecond)
	if clicks != 0 {
		t.Fatalf("a click went through the veil %d times", clicks)
	}
	loading = false
	tt.Frame()
	if tt.HasText("Loading files…") {
		t.Fatalf("the veil stayed after loading, texts %v", tt.Texts())
	}
	if err := tt.Click("Behind"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(10 * time.Millisecond)
	if clicks != 1 {
		t.Fatalf("the covered button took %d clicks after loading", clicks)
	}
}

func TestRemoteLoaderLoadsAndRetries(t *testing.T) {
	fail := true
	s := &RemoteLoaderState{}
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		RemoteLoader(fc, s, func() (ui.Element, error) {
			if fail {
				return ui.Element{}, errors.New("the network is down")
			}
			return Body1(fc, "Remote content"), nil
		})
	}, 400, 200)
	if s.Status != RemoteError || !tt.HasText("the network is down") {
		t.Fatalf("a failed load: status %v, texts %v", s.Status, tt.Texts())
	}
	fail = false
	if err := tt.Click("Retry"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(10 * time.Millisecond)
	if s.Status != RemoteReady || s.Err != nil {
		t.Fatalf("Retry left the state %v, err %v", s.Status, s.Err)
	}
	if !tt.HasText("Remote content") {
		t.Fatalf("the loaded content did not show, texts %v", tt.Texts())
	}
	tt.Frame()
	if s.Status != RemoteReady {
		t.Fatalf("a later frame left Ready for %v", s.Status)
	}
}

func TestSheetClosesOnEscape(t *testing.T) {
	open := true
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		Sheet(fc, &open, "Filters", func() {
			Text(fc, "Sheet body")
		})
	}, 640, 480)
	if !tt.HasText("Sheet body") {
		t.Fatalf("the sheet body is missing, texts %v", tt.Texts())
	}
	tt.Key(0, ui.KeyEscape)
	tt.Advance(10 * time.Millisecond)
	if open {
		t.Fatalf("Escape left the sheet open, texts %v", tt.Texts())
	}
}

func TestControlTakesFocus(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		Control(fc, func() {
			Body1(fc, "Open settings")
		}, ControlProps{Label: "Open settings"})
		Control(fc, func() {
			Body1(fc, "Delete account")
		}, ControlProps{Label: "Delete account", Disabled: true})
	}, 320, 160)
	if err := tt.Click("Open settings"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(10 * time.Millisecond)
	if !tt.Focused("Open settings") {
		t.Fatalf("a click did not focus the control, texts %v", tt.Texts())
	}
	if err := tt.Click("Delete account"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(10 * time.Millisecond)
	if tt.Focused("Delete account") {
		t.Fatal("a disabled control took the focus")
	}
}

func TestFocusRectangleShowsOnFocus(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		col := ui.Column(fc.Context).Padding(20)
		col.Background(fc.Theme.C.NeutralBackground1)
		col.Children(func() {
			FocusRectangle(fc, func() {
				ui.Box(fc.Context).Size(120, 40).Children(func() {
					Button(fc, "Inside")
				})
			}, FocusRectangleProps{Radius: 4})
		})
	}, 400, 200)
	if _, ok := tt.Find("Inside"); !ok {
		t.Fatalf("no Inside button, texts %v", tt.Texts())
	}
	// The rectangle is the 120x40 box the column pads in by 20, so the
	// ring, 2 to 4 DIPs outside it, covers x 16 to 18.
	x, y := 17, 40
	if px := tt.Image().RGBAAt(x, y); isRing(px) {
		t.Fatalf("the ring showed without the focus, pixel %v", px)
	}
	if err := tt.Click("Inside"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(10 * time.Millisecond)
	if !tt.Focused("Inside") {
		t.Fatalf("the button inside did not take the focus, texts %v", tt.Texts())
	}
	if px := tt.Image().RGBAAt(x, y); !isRing(px) {
		t.Fatalf("no focus rectangle at %d,%d, pixel %v", x, y, px)
	}
}

// isRing reports a pixel of the brand stroke of the light theme, #0f6cbd.
func isRing(c color.RGBA) bool {
	return c.B > 150 && int(c.B) > int(c.R)+80
}

func TestSurfacesRender(t *testing.T) {
	open := false
	loading := true
	sheetOpen := false
	remote := &RemoteLoaderState{}
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		col := ui.Column(fc.Context).Padding(20).Gap(12)
		col.Background(fc.Theme.C.NeutralBackground2)
		col.Children(func() {
			Acrylic(fc, func() { Text(fc, "Acrylic") },
				AcrylicProps{Tint: fc.Theme.C.BrandBackground2, Noise: true})
			Shadow(fc, 4, func() {
				Frame(fc, func() { Text(fc, "Shadow") })
			})
			Clip(fc, func() { Text(fc, "Clip") })
			FocusRectangle(fc, func() { Button(fc, "Focus interior") })
			Frame(fc, func() { Text(fc, "Frame") })
			ControlBackground(fc, func() {
				Text(fc, "Control background")
			}, ControlBackgroundProps{Shadow: true})
			TextBoxBackground(fc, func() {
				ui.TextInputBase(fc.Context, new(string)).Placeholder("Query")
			}, true, false, false)
			Control(fc, func() { Text(fc, "Control") }, ControlProps{Label: "Control"})
			GroupBox(fc, "Group", func() { Text(fc, "Group body") })
			Expander(fc, "Expander", &open, func() { Text(fc, "Expanded") },
				ExpanderProps{Hint: "A hint"})
			Loader(fc, loading, func() { Text(fc, "Covered") },
				LoaderProps{Text: "Loading…"})
			RemoteLoader(fc, remote, func() (ui.Element, error) {
				return Body1(fc, "Remote content"), nil
			})
			Sheet(fc, &sheetOpen, "Sheet", func() { Text(fc, "Sheet body") })
		})
	}, 640, 1200)
	if tt.Image() == nil {
		t.Fatal("no frame")
	}
	if !tt.HasText("Acrylic") || !tt.HasText("Remote content") {
		t.Fatalf("a surface is missing, texts %v", tt.Texts())
	}
}
