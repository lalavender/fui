package fui

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestSelectChoosesOption(t *testing.T) {
	sel := ""
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		ui.Column(fc.Context).Padding(20).Gap(8).Children(func() {
			Select(fc, &sel, []string{"Free", "Pro", "Team"}, SelectProps{Placeholder: "Pick a plan"})
		})
	}, 320, 240)
	if err := tt.Click("Pick a plan"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(10 * time.Millisecond)
	if err := tt.Click("Pro"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(10 * time.Millisecond)
	if sel != "Pro" {
		t.Fatalf("select is %q, texts %v", sel, tt.Texts())
	}
	if !tt.HasText("Pro") {
		t.Fatalf("the trigger does not show the choice, texts %v", tt.Texts())
	}
}

func TestDropdownShowsSecondary(t *testing.T) {
	sel := ""
	options := []SelectOption{
		{Value: "pro", Label: "Pro", Secondary: "Everything in Free"},
		{Value: "team", Label: "Team"},
	}
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		ui.Column(fc.Context).Padding(20).Children(func() {
			Dropdown(fc, &sel, options, SelectProps{Placeholder: "Plan"})
		})
	}, 360, 260)
	if err := tt.Click("Plan"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(10 * time.Millisecond)
	if !tt.HasText("Everything in Free") {
		t.Fatalf("the secondary does not show, texts %v", tt.Texts())
	}
	if err := tt.Click("Team"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(10 * time.Millisecond)
	if sel != "team" {
		t.Fatalf("dropdown is %q, texts %v", sel, tt.Texts())
	}
}

func TestComboboxChoosesTypedOption(t *testing.T) {
	value := ""
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		ui.Column(fc.Context).Padding(20).Children(func() {
			Combobox(fc, &value, []string{"Arial", "Calibri", "Inter"}, ComboboxProps{Placeholder: "Font"})
		})
	}, 320, 260)
	tt.ClickAt(100, 36)
	tt.Type("Int")
	tt.Advance(10 * time.Millisecond)
	if !tt.HasText("Inter") {
		t.Fatalf("the popup does not list the match, texts %v", tt.Texts())
	}
	tt.Key(0, ui.KeyEnter)
	tt.Advance(10 * time.Millisecond)
	if value != "Inter" {
		t.Fatalf("combobox is %q, texts %v", value, tt.Texts())
	}
	field, ok := tt.AccessByRole(ui.RoleComboBox, "")
	if !ok || field.Value != "Inter" {
		t.Fatalf("the field shows %+v, found %v", field, ok)
	}
}

func TestSearchBoxClearsOnEscape(t *testing.T) {
	query := ""
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		ui.Column(fc.Context).Padding(20).Children(func() {
			SearchBox(fc, &query, SearchBoxProps{Placeholder: "Search"})
		})
	}, 320, 160)
	tt.ClickAt(100, 36)
	tt.Type("denim")
	if query != "denim" {
		t.Fatalf("search box is %q", query)
	}
	tt.Key(0, ui.KeyEscape)
	tt.Advance(10 * time.Millisecond)
	if query != "" {
		t.Fatalf("escape left %q", query)
	}
	tt.Type("denim")
	tt.Advance(10 * time.Millisecond)
	if err := tt.Click("Clear"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(10 * time.Millisecond)
	if query != "" {
		t.Fatalf("the clear button left %q", query)
	}
}

func TestTagGroupShowsTags(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		ui.Column(fc.Context).Padding(20).Children(func() {
			TagGroup(fc, []string{"alpha", "beta"}, TagGroupProps{Label: "Labels"})
		})
	}, 240, 120)
	if !tt.HasText("alpha") || !tt.HasText("beta") {
		t.Fatalf("tags missing, texts %v", tt.Texts())
	}
	if group, ok := tt.AccessByRole(ui.RoleGroup, "Labels"); !ok {
		t.Fatalf("the group is not named: %+v, found %v", group, ok)
	}
}
