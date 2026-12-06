package main

import (
	"testing"
	"time"

	"fui"

	"github.com/egoist/mygo/ui"
)

// inputPageIDs are the WinUI 3 Gallery pages this file demonstrates: the
// Basic input, Text and Date & time groups.
var inputPageIDs = []string{
	"button", "checkbox", "colorpicker", "combobox", "dropdownbutton",
	"hyperlinkbutton", "radiobutton", "ratingcontrol", "repeatbutton", "slider",
	"splitbutton", "togglebutton", "togglesplitbutton", "toggleswitch",
	"autosuggestbox", "numberbox", "passwordbox", "richeditbox", "richtextblock",
	"textblock", "textbox",
	"calendardatepicker", "calendarview", "datepicker", "timepicker",
}

// inputStatus is the status each of those pages claims in the port.
var inputStatus = map[string]Status{
	"button":             Supported,
	"checkbox":           Supported,
	"colorpicker":        Supported,
	"combobox":           Supported,
	"dropdownbutton":     Supported,
	"hyperlinkbutton":    Equivalent,
	"radiobutton":        Supported,
	"ratingcontrol":      Supported,
	"repeatbutton":       Supported,
	"slider":             Supported,
	"splitbutton":        Supported,
	"togglebutton":       Supported,
	"togglesplitbutton":  Supported,
	"toggleswitch":       Supported,
	"autosuggestbox":     Supported,
	"numberbox":          Equivalent,
	"passwordbox":        Supported,
	"richeditbox":        Equivalent,
	"richtextblock":      Equivalent,
	"textblock":          Supported,
	"textbox":            Supported,
	"calendardatepicker": Equivalent,
	"calendarview":       Equivalent,
	"datepicker":         Supported,
	"timepicker":         Supported,
}

// TestInputDemosRegistered checks each page of this file is registered once
// with the status it claims, that a Supported page builds something, and
// that every mapping explains itself while a page with no counterpart
// builds nothing.
func TestInputDemosRegistered(t *testing.T) {
	if len(inputStatus) != len(inputPageIDs) {
		t.Fatalf("%d pages listed but %d statuses given", len(inputPageIDs), len(inputStatus))
	}
	for _, id := range inputPageIDs {
		d, ok := demos[id]
		if !ok {
			t.Fatalf("%s is not registered", id)
		}
		if want := inputStatus[id]; d.Status != want {
			t.Errorf("%s is %s, want %s", id, d.Status, want)
		}
		switch d.Status {
		case Supported:
			if d.Build == nil {
				t.Errorf("%s is Supported but has no Build", id)
			}
		case Equivalent:
			if d.Note == "" {
				t.Errorf("%s is Equivalent but its Note does not name the mapping", id)
			}
		default:
			if d.Build != nil {
				t.Errorf("%s is %s but has a Build", id, d.Status)
			}
		}
	}
	for _, id := range []string{"richeditbox", "richtextblock"} {
		if demos[id].Build != nil {
			t.Errorf("%s maps to the unwrapped richtext package but builds a control", id)
		}
	}
}

// inputDemoView renders one page's demo alone, as the page card does.
func inputDemoView(id string) func(*ui.Context) {
	return func(uc *ui.Context) {
		d := demoFor(id)
		if d.Build == nil {
			return
		}
		d.Build(fui.Auto(uc), &App{})
	}
}

// TestInputPagesRender draws every page of this file through the app and
// checks its name is on the frame.
func TestInputPagesRender(t *testing.T) {
	a := &App{}
	for _, id := range inputPageIDs {
		p, ok := pageByID[id]
		if !ok {
			t.Fatalf("%s is not a catalog page", id)
		}
		a.page = id
		tt := ui.NewTester(testView(a), 1240, 840)
		if !tt.HasText(p.Name) {
			t.Fatalf("%s (%s) did not render its name", p.Name, id)
		}
		if tt.Image() == nil {
			t.Fatalf("%s drew no frame", id)
		}
	}
}

// TestInputCheckboxToggles clicks the demo check box and reads its state
// back from the accessibility tree.
func TestInputCheckboxToggles(t *testing.T) {
	tt := ui.NewTester(inputDemoView("checkbox"), 700, 400)
	if info, ok := tt.Access("Sync across devices"); !ok || !info.Checked {
		t.Fatalf("check box is not checked at first: %+v, found %v", info, ok)
	}
	if err := tt.Click("Sync across devices"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(10 * time.Millisecond)
	if info, ok := tt.Access("Sync across devices"); !ok || info.Checked {
		t.Fatalf("check box stayed checked: %+v, found %v", info, ok)
	}
}

// TestInputToggleSwitchFlips clicks the demo switch and reads its state.
func TestInputToggleSwitchFlips(t *testing.T) {
	tt := ui.NewTester(inputDemoView("toggleswitch"), 700, 400)
	if info, ok := tt.Access("Wi-Fi"); !ok || !info.Checked {
		t.Fatalf("switch is not on at first: %+v, found %v", info, ok)
	}
	if err := tt.Click("Wi-Fi"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(10 * time.Millisecond)
	if info, ok := tt.Access("Wi-Fi"); !ok || info.Checked {
		t.Fatalf("switch stayed on: %+v, found %v", info, ok)
	}
}

// TestInputToggleButtonPresses clicks the demo toggle button and reads it
// back as pressed or not.
func TestInputToggleButtonPresses(t *testing.T) {
	tt := ui.NewTester(inputDemoView("togglebutton"), 700, 400)
	if info, ok := tt.Access("Italic"); !ok || info.Checked {
		t.Fatalf("toggle button is pressed at first: %+v, found %v", info, ok)
	}
	if err := tt.Click("Italic"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(10 * time.Millisecond)
	if info, ok := tt.Access("Italic"); !ok || !info.Checked {
		t.Fatalf("toggle button stayed unpressed: %+v, found %v", info, ok)
	}
}

// TestInputRepeatButtonRepeats clicks the demo repeat button and checks its
// count went up.
func TestInputRepeatButtonRepeats(t *testing.T) {
	tt := ui.NewTester(inputDemoView("repeatbutton"), 700, 300)
	if !tt.HasText("Repeat count: 0") {
		t.Fatalf("the repeat count is not shown, texts %v", tt.Texts())
	}
	if err := tt.Click("Repeat"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(10 * time.Millisecond)
	if !tt.HasText("Repeat count: 1") {
		t.Fatalf("the button did not report one click, texts %v", tt.Texts())
	}
}
