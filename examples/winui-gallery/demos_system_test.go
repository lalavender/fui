package main

import (
	"bytes"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// systemDemoPages is every page this file registers, with the status it
// claims. Keeping it here means a page that loses its demo fails a test
// rather than falling back to the "no demo registered" placeholder.
var systemDemoPages = []struct {
	id     string
	status Status
}{
	// Styles.
	{"acrylic", Equivalent},
	{"animatedicon", Supported},
	{"compactsizing", Guidance},
	{"iconelement", Supported},
	{"line", Equivalent},
	{"radialgradientbrush", Equivalent},
	{"shape", Equivalent},
	{"systembackdropelement", Guidance},
	{"systembackdrops", Equivalent},
	{"themeshadow", Equivalent},

	// Motion.
	{"composition", Guidance},
	{"connectedanimation", Equivalent},
	{"easingfunction", Equivalent},
	{"implicittransition", Equivalent},
	{"pagetransition", Equivalent},
	{"parallaxview", Guidance},
	{"themetransition", Equivalent},
	{"xamlcompinterop", Guidance},

	// Accessibility.
	{"accessibilitycolorcontrast", Guidance},
	{"accessibilitykeyboard", Guidance},
	{"accessibilityscreenreader", Guidance},

	// Design.
	{"color", Guidance},
	{"geometry", Guidance},
	{"iconography", Guidance},
	{"spacing", Guidance},
	{"typography", Guidance},

	// Fundamentals.
	{"binding", Guidance},
	{"customusercontrols", Guidance},
	{"customxamlconditionals", Guidance},
	{"scratchpad", Guidance},
	{"templates", Guidance},
	{"xamlresources", Guidance},
	{"xamlstyles", Guidance},

	// Shell.
	{"appnotification", Equivalent},
	{"badgenotificationmanager", Equivalent},
	{"jumplist", Equivalent},

	// System.
	{"clipboard", Equivalent},
	{"contentisland", Unavailable},
	{"storagepickers", Equivalent},

	// Windowing.
	{"appwindow", Equivalent},
	{"appwindowtitlebar", Equivalent},
	{"titlebar", Equivalent},
	{"windowing", Equivalent},
}

// TestSystemDemosRegistered checks every page has its demo, with the status
// it should have: a Supported page has a Build, and a Guidance or
// Unavailable page explains itself and draws nothing.
func TestSystemDemosRegistered(t *testing.T) {
	for _, p := range systemDemoPages {
		if _, ok := pageByID[p.id]; !ok {
			t.Fatalf("%s is registered but is not in the catalog", p.id)
		}
		d, ok := demos[p.id]
		if !ok {
			t.Fatalf("%s has no demo", p.id)
		}
		if d.Status != p.status {
			t.Fatalf("%s is %v, want %v", p.id, d.Status, p.status)
		}
		switch p.status {
		case Supported:
			if d.Build == nil {
				t.Fatalf("%s is supported but has no Build", p.id)
			}
		case Guidance, Unavailable:
			if d.Note == "" {
				t.Fatalf("%s is %v with no note", p.id, p.status)
			}
			if d.Build != nil {
				t.Fatalf("%s is %v but has a Build", p.id, p.status)
			}
		case Equivalent:
			if d.Note == "" {
				t.Fatalf("%s is equivalent but does not say to what", p.id)
			}
		}
	}
}

// TestSystemDemosRender draws every page of this file through the app, as
// a reader opens it.
func TestSystemDemosRender(t *testing.T) {
	for _, p := range systemDemoPages {
		a := &App{page: p.id}
		tt := ui.NewTester(testView(a), 1240, 840)
		if !tt.HasText(pageByID[p.id].Name) {
			t.Fatalf("%s did not render its name, texts %v", p.id, tt.Texts())
		}
		if tt.Image() == nil {
			t.Fatalf("%s drew no frame", p.id)
		}
	}
}

// TestAnimatedIconDemoRespondsToHover checks the AnimatedIcon demo is live:
// the pointer over the icon changes what the page paints.
func TestAnimatedIconDemoRespondsToHover(t *testing.T) {
	a := &App{page: "animatedicon"}
	tt := ui.NewTester(testView(a), 1240, 840)
	before := append([]byte(nil), tt.Image().Pix...)
	r, ok := tt.Find("Hover an icon")
	if !ok {
		t.Fatalf("the icon's caption is missing, texts %v", tt.Texts())
	}
	// The icon sits one gap and half an icon left of its caption.
	tt.Move(r.X-24, r.Y+r.H/2)
	tt.Advance(200 * time.Millisecond)
	if bytes.Equal(before, tt.Image().Pix) {
		t.Fatal("hovering the animated icon painted the same frame")
	}
}

// TestConnectedAnimationDemoOpensTheDetail checks the connected-animation
// demo builds the second view after the first, and that its text arrives.
func TestConnectedAnimationDemoOpensTheDetail(t *testing.T) {
	a := &App{page: "connectedanimation"}
	tt := ui.NewTester(testView(a), 1240, 840)
	if !tt.HasText("Thumbnail") {
		t.Fatalf("the thumbnail is missing, texts %v", tt.Texts())
	}
	if err := tt.Click("Open detail"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(400 * time.Millisecond)
	if !tt.HasText("Photo detail") {
		t.Fatalf("the detail view did not appear, texts %v", tt.Texts())
	}
}

// TestPageTransitionDemoNavigates checks the router of the page-transition
// demo moves to the detail page.
func TestPageTransitionDemoNavigates(t *testing.T) {
	a := &App{page: "pagetransition"}
	tt := ui.NewTester(testView(a), 1240, 840)
	if !tt.HasText("List page") {
		t.Fatalf("the router's first page is missing, texts %v", tt.Texts())
	}
	if err := tt.Click("Show details"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(400 * time.Millisecond)
	if !tt.HasText("The detail page") {
		t.Fatalf("the router did not show the detail page, texts %v", tt.Texts())
	}
}

// TestThemeTransitionDemoShowsRows checks the theme-transition demo adds
// its staggered rows when it is asked to.
func TestThemeTransitionDemoShowsRows(t *testing.T) {
	a := &App{page: "themetransition"}
	tt := ui.NewTester(testView(a), 1240, 840)
	if tt.HasText("Row 3") {
		t.Fatal("the extra rows show before they are asked for")
	}
	if err := tt.Click("Toggle the extra rows"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(500 * time.Millisecond)
	if !tt.HasText("Row 3") || !tt.HasText("Row 5") {
		t.Fatalf("the extra rows did not appear, texts %v", tt.Texts())
	}
}

// TestThemeShadowDemoDrawsDepths checks the shadow demo builds its three
// elevations and draws a frame.
func TestThemeShadowDemoDrawsDepths(t *testing.T) {
	a := &App{page: "themeshadow"}
	tt := ui.NewTester(testView(a), 1240, 840)
	for _, want := range []string{"Depth 2", "Depth 8", "Depth 16"} {
		if !tt.HasText(want) {
			t.Fatalf("%s is missing, texts %v", want, tt.Texts())
		}
	}
	if tt.Image() == nil {
		t.Fatal("the shadow demo drew no frame")
	}
}
