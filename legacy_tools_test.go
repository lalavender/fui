package fui

import (
	"strconv"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// legacyDirectory is the directory the people picker tests search.
func legacyDirectory() []Person {
	return []Person{
		{Name: "Ada Lovelace", Email: "ada@example.com"},
		{Name: "Grace Hopper", Email: "grace@example.com"},
		{Name: "Alan Turing", Email: "alan@example.com"},
	}
}

func TestPeoplePickerAddsDedupesAndRemoves(t *testing.T) {
	var selected []Person
	dir := legacyDirectory()
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		ui.Column(fc.Context).Padding(20).Children(func() {
			PeoplePicker(fc, &selected, dir, PeoplePickerProps{
				Placeholder: "Add people",
				Label:       "Attendees",
			})
		})
	}, 480, 360)
	tt.Frame()
	tt.ClickAt(80, 36)
	tt.Type("GRA")
	tt.Advance(10 * time.Millisecond)
	if !tt.HasText("Grace Hopper") {
		t.Fatalf("no match for GRA, texts %v", tt.Texts())
	}
	tt.Key(0, ui.KeyEnter)
	tt.Advance(10 * time.Millisecond)
	if len(selected) != 1 || selected[0].Name != "Grace Hopper" {
		t.Fatalf("selected is %v after Enter, texts %v", selected, tt.Texts())
	}

	// Typing a person already selected adds nothing.
	tt.Type("grace")
	tt.Advance(10 * time.Millisecond)
	tt.Key(0, ui.KeyEnter)
	tt.Advance(10 * time.Millisecond)
	if len(selected) != 1 {
		t.Fatalf("selected is %v after typing the same person again", selected)
	}
	for range 5 {
		tt.Key(0, ui.KeyBackspace)
	}
	tt.Advance(10 * time.Millisecond)

	// A click on a suggestion adds that person.
	tt.Type("ada")
	tt.Advance(10 * time.Millisecond)
	if err := tt.Click("Ada Lovelace"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(10 * time.Millisecond)
	if len(selected) != 2 || selected[1].Name != "Ada Lovelace" {
		t.Fatalf("selected is %v after the click, texts %v", selected, tt.Texts())
	}

	// Backspace in the empty input removes the last person.
	tt.ClickAt(430, 36)
	tt.Key(0, ui.KeyBackspace)
	tt.Advance(10 * time.Millisecond)
	if len(selected) != 1 || selected[0].Name != "Grace Hopper" {
		t.Fatalf("selected is %v after Backspace, texts %v", selected, tt.Texts())
	}

	// A chip's dismiss button removes its person.
	if err := tt.Click("Dismiss Grace Hopper"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(10 * time.Millisecond)
	if len(selected) != 0 {
		t.Fatalf("selected is %v after the dismiss, texts %v", selected, tt.Texts())
	}
}

func TestKeytipsShowAndHide(t *testing.T) {
	active := true
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		save := Button(fc, "Save", ButtonProps{Appearance: AppearancePrimary})
		Keytips(fc, &active, []Keytip{{Key: "S", Target: save, Label: "Save"}})
	}, 320, 200)
	tt.Frame()
	if _, ok := tt.Find("S"); !ok {
		t.Fatalf("the keytip does not show, texts %v", tt.Texts())
	}
	tt.Key(0, ui.KeyEscape)
	tt.Advance(10 * time.Millisecond)
	if active {
		t.Fatal("Escape did not deactivate the keytips")
	}
	if _, ok := tt.Find("S"); ok {
		t.Fatalf("the keytip still shows, texts %v", tt.Texts())
	}
}

func TestMarqueeSelectionDrags(t *testing.T) {
	st := MarqueeState{}
	items := make([]func(), 4)
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		for i := range items {
			i := i
			items[i] = func() { Body1(fc, "Cell "+strconv.Itoa(i)) }
		}
		MarqueeSelection(fc, &st, items, MarqueeSelectionProps{
			CellWidth:  120,
			CellHeight: 40,
			Label:      "Cells",
		})
	}, 400, 200)
	tt.Frame()

	// A press that does not move selects the cell it is in.
	tt.Press(10, 10)
	tt.Release(10, 10)
	tt.Frame()
	if len(st.Selected) != 1 || !st.Selected[0] {
		t.Fatalf("a click selected %v", st.Selected)
	}

	// A drag across the first two cells selects both of them.
	tt.Press(10, 10)
	tt.Move(240, 30)
	tt.Release(240, 30)
	tt.Frame()
	if len(st.Selected) != 2 || !st.Selected[0] || !st.Selected[1] {
		t.Fatalf("the drag selected %v", st.Selected)
	}
}

func TestOverflowSetHidesExtras(t *testing.T) {
	chosen := ""
	labels := []string{"One", "Two", "Three", "Four", "Five"}
	items := make([]func(), len(labels))
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		for i := range items {
			i := i
			items[i] = func() { Body1(fc, labels[i]) }
		}
		OverflowSet(fc, 2, items, []MenuItem{
			{Label: "Three", OnSelect: func() { chosen = "Three" }},
			{Label: "Four", OnSelect: func() { chosen = "Four" }},
			{Label: "Five", OnSelect: func() { chosen = "Five" }},
		})
	}, 400, 200)
	tt.Frame()
	if !tt.HasText("One") || !tt.HasText("Two") {
		t.Fatalf("the items that fit do not show, texts %v", tt.Texts())
	}
	for _, label := range labels[2:] {
		if tt.HasText(label) {
			t.Fatalf("%q shows though it is an extra, texts %v", label, tt.Texts())
		}
	}
	if err := tt.Click("More options"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(10 * time.Millisecond)
	if !tt.HasText("Three") {
		t.Fatalf("the overflow menu does not show the extras, texts %v", tt.Texts())
	}
	if err := tt.Click("Three"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(10 * time.Millisecond)
	if chosen != "Three" {
		t.Fatalf("the overflow item chose %q", chosen)
	}
}

func TestResizeGroupSwitches(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		ResizeGroup(fc, 400,
			func() { Body1(fc, "Wide") },
			func() { Body1(fc, "Narrow") })
	}, 320, 120)
	tt.Frame()
	if !tt.HasText("Narrow") || tt.HasText("Wide") {
		t.Fatalf("the narrow group does not show, texts %v", tt.Texts())
	}
	tt.SetSize(500, 120)
	tt.Frame()
	if !tt.HasText("Wide") || tt.HasText("Narrow") {
		t.Fatalf("the wide group does not show, texts %v", tt.Texts())
	}
}

func TestResponsiveModeBreakpoints(t *testing.T) {
	var mode Breakpoint
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		mode = ResponsiveMode(fc)
		ui.Text(fc.Context, "x")
	}, 500, 80)
	cases := []struct {
		width int
		want  Breakpoint
	}{
		{500, BreakpointSmall},
		{640, BreakpointMedium},
		{1008, BreakpointLarge},
		{1366, BreakpointXLarge},
	}
	for _, tc := range cases {
		tt.SetSize(tc.width, 80)
		tt.Frame()
		if mode != tc.want {
			t.Fatalf("width %d gives breakpoint %d, want %d", tc.width, mode, tc.want)
		}
	}
}

func TestStickyKeepsHeaderVisible(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		Sticky(fc, func() {
			Body1Strong(fc, "Sticky header")
		}, func() {
			for i := range 30 {
				Body1(fc, "Row "+strconv.Itoa(i))
			}
		}, StickyProps{Height: 200})
	}, 320, 240)
	tt.Frame()
	top, ok := tt.Find("Sticky header")
	if !ok {
		t.Fatalf("the header does not show, texts %v", tt.Texts())
	}
	first, ok := tt.Find("Row 0")
	if !ok {
		t.Fatalf("the first row does not show, texts %v", tt.Texts())
	}
	tt.Move(160, 150)
	tt.Wheel(160, 150, 0, 300)
	tt.Advance(500 * time.Millisecond)
	tt.Frame()
	after, ok := tt.Find("Sticky header")
	if !ok {
		t.Fatalf("the header scrolled away, texts %v", tt.Texts())
	}
	if after.Y != top.Y {
		t.Fatalf("the header moved from %v to %v", top.Y, after.Y)
	}
	scrolled, ok := tt.Find("Row 0")
	if ok && scrolled.Y >= first.Y {
		t.Fatalf("the body did not scroll: the first row is at %v, was %v", scrolled.Y, first.Y)
	}
}

func TestGenerateThemeBrand(t *testing.T) {
	red := GenerateTheme(ui.Hex("#d13438"))
	blue := GenerateTheme(ui.Hex("#0f6cbd"))
	if red.C.BrandBackground != ui.Hex("#d13438") {
		t.Fatalf("the brand background is %v", red.C.BrandBackground)
	}
	if red.C.BrandBackgroundHover == red.C.BrandBackground ||
		red.C.BrandBackgroundPress == red.C.BrandBackground {
		t.Fatal("the brand states do not derive from the brand")
	}
	if red.C.BrandBackground2 == red.C.BrandBackground {
		t.Fatal("BrandBackground2 does not mix the brand with white")
	}
	if red.UI.Accent != red.C.BrandBackground || red.UI.Focus != red.C.BrandBackground {
		t.Fatal("the toolkit theme does not take the brand")
	}
	if red.UI.Accent == blue.UI.Accent {
		t.Fatal("a red brand and a blue one share an accent")
	}
	light := Light()
	if red.C.NeutralBackground1 != light.C.NeutralBackground1 ||
		red.C.DangerSolid != light.C.DangerSolid || red.T != light.T {
		t.Fatal("a token besides the brand changed")
	}
}
