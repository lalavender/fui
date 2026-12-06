package fui

import (
	"math"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestDataGridSelectsAndSorts(t *testing.T) {
	m := tableViewModel()
	s := newTableViewState()
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		DataGrid(fc, m, &s, TableViewProps{Height: 240, Label: "People"})
	}, 480, 280)
	tt.Frame()
	if err := tt.Click("Ada"); err != nil {
		t.Fatal(err)
	}
	if s.Selected != 1 {
		t.Fatalf("row %d chosen, want 1", s.Selected)
	}
	if err := tt.Click("Person"); err != nil {
		t.Fatal(err)
	}
	if !s.Ascending || m.Rows[0][0] != "Ada" {
		t.Fatalf("after sorting ascending=%v rows=%v", s.Ascending, m.Rows)
	}
	if err := tt.Click("Person"); err != nil {
		t.Fatal(err)
	}
	if s.Ascending || m.Rows[0][0] != "Carol" {
		t.Fatalf("after flipping ascending=%v rows=%v", s.Ascending, m.Rows)
	}
}

func TestColorAreaDragsSaturationAndValue(t *testing.T) {
	color := ui.Hex("#0f6cbd")
	before := color
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		ui.Column(fc.Context).Padding(20).Children(func() {
			ColorArea(fc, &color)
		})
	}, 240, 240)
	tt.Frame()
	area, ok := tt.AccessByRole(ui.RoleSlider, "Saturation and brightness")
	if !ok {
		t.Fatalf("no saturation square, texts %v", tt.Texts())
	}
	x, y := area.Bounds.X+area.Bounds.W*0.25, area.Bounds.Y+area.Bounds.H*0.75
	tt.Press(x, y)
	tt.Move(area.Bounds.X+area.Bounds.W*0.75, area.Bounds.Y+area.Bounds.H*0.25)
	tt.Release(area.Bounds.X+area.Bounds.W*0.75, area.Bounds.Y+area.Bounds.H*0.25)
	tt.Frame()
	if color == before {
		t.Fatalf("the square left the color %s", colorName(color))
	}
	if _, s, v := colorHSV(color); math.Abs(s-0.75) > 0.02 || math.Abs(v-0.75) > 0.02 {
		t.Fatalf("the square wrote saturation %v and value %v, want 0.75 and 0.75", s, v)
	}
}

func TestColorSliderPressSetsHue(t *testing.T) {
	color := ui.Hex("#0f6cbd")
	before := color
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		ui.Column(fc.Context).Padding(20).Children(func() {
			ColorSlider(fc, &color)
		})
	}, 240, 120)
	tt.Frame()
	strip, ok := tt.AccessByRole(ui.RoleSlider, "Hue")
	if !ok {
		t.Fatalf("no hue strip, texts %v", tt.Texts())
	}
	x, y := strip.Bounds.X+strip.Bounds.W*0.75, strip.Bounds.Y+strip.Bounds.H/2
	tt.Press(x, y)
	tt.Move(strip.Bounds.X+strip.Bounds.W*0.25, y)
	tt.Release(strip.Bounds.X+strip.Bounds.W*0.25, y)
	tt.Frame()
	if color == before {
		t.Fatalf("the hue strip left the color %s", colorName(color))
	}
	if h, _, _ := colorHSV(color); math.Abs(h-90) > 2 {
		t.Fatalf("the strip wrote hue %v, want 90", h)
	}
}

func TestAlphaSliderPressSetsAlpha(t *testing.T) {
	color := ui.Hex("#0f6cbd")
	before := color
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		ui.Column(fc.Context).Padding(20).Children(func() {
			AlphaSlider(fc, &color)
		})
	}, 240, 120)
	tt.Frame()
	strip, ok := tt.AccessByRole(ui.RoleSlider, "Alpha")
	if !ok {
		t.Fatalf("no alpha strip, texts %v", tt.Texts())
	}
	x, y := strip.Bounds.X+strip.Bounds.W*0.9, strip.Bounds.Y+strip.Bounds.H/2
	tt.Press(x, y)
	tt.Move(strip.Bounds.X+strip.Bounds.W*0.25, y)
	tt.Release(strip.Bounds.X+strip.Bounds.W*0.25, y)
	tt.Frame()
	if color == before {
		t.Fatalf("the alpha strip left the color %s", colorName(color))
	}
	if math.Abs(float64(color.A)-64) > 1 {
		t.Fatalf("the strip wrote alpha %d, want 64", color.A)
	}
	if color.R != before.R || color.G != before.G || color.B != before.B {
		t.Fatalf("the strip changed the color to %s", colorName(color))
	}
}

func TestNavDrawerShowsThePaneAlone(t *testing.T) {
	state := &NavigationState{Items: []PaneNode{
		PaneItem{Key: "home", Title: "Home", URL: "/home"},
		PaneItem{Key: "mail", Title: "Mail", URL: "/mail"},
	}}
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		ui.Row(fc.Context).FillHeight().Children(func() {
			NavDrawer(fc, state)
			Text(fc, "Page")
		})
	}, 640, 320)
	tt.Frame()
	page, ok := tt.Find("Page")
	if !ok {
		t.Fatalf("the page beside the drawer is not shown, texts %v", tt.Texts())
	}
	if page.X < navigationPaneWidth {
		t.Fatalf("the page at %v sits under the drawer, not beside its %v",
			page.X, float32(navigationPaneWidth))
	}
	if err := tt.Click("Mail"); err != nil {
		t.Fatal(err)
	}
	if state.Current != "mail" {
		t.Fatalf("the drawer chose %q, want mail", state.Current)
	}
}

func TestListItemClicksAndReportsSelection(t *testing.T) {
	clicks := 0
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		ui.Column(fc.Context).Width(360).Padding(16).Children(func() {
			ListItem(fc, "Ada Lovelace", func() { clicks++ },
				ListItemProps{Secondary: "Engineer", Selected: true})
			ListItem(fc, "Alan Turing", func() { clicks++ }, ListItemProps{Disabled: true})
		})
	}, 420, 200)
	tt.Frame()
	if !tt.HasText("Engineer") {
		t.Fatalf("the row shows no secondary line, texts %v", tt.Texts())
	}
	if err := tt.Click("Ada Lovelace"); err != nil {
		t.Fatal(err)
	}
	if clicks != 1 {
		t.Fatalf("the row ran onClick %d times, want 1", clicks)
	}
	row, ok := tt.AccessByRole(ui.RoleListItem, "Ada Lovelace")
	if !ok {
		t.Fatalf("no list item, texts %v", tt.Texts())
	}
	if !row.Selected {
		t.Fatalf("the item does not tell assistive technology it is chosen: %+v", row)
	}
	if err := tt.Click("Alan Turing"); err != nil {
		t.Fatal(err)
	}
	if clicks != 1 {
		t.Fatalf("the disabled row ran onClick, %d clicks", clicks)
	}
	off, ok := tt.AccessByRole(ui.RoleListItem, "Alan Turing")
	if !ok || off.Selected || !off.Disabled {
		t.Fatalf("the disabled row reads %+v, want disabled and unchosen", off)
	}
}
