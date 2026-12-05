package fui

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestAvatarInitials(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		Avatar(fc, "ada lovelace")
		Avatar(fc, "Cher")
	}, 240, 80)
	for _, want := range []string{"AL", "C"} {
		if !tt.HasText(want) {
			t.Errorf("no %q among %v", want, tt.Texts())
		}
	}
}

func TestTableRowClick(t *testing.T) {
	selected := -1
	cols := []TableColumn{{Header: "Name"}, {Header: "Role", Width: 120}}
	rows := [][]string{{"Ada", "Engineer"}, {"Grace", "Admiral"}}
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		Table(fc, cols, rows, TableProps{Selected: &selected, Label: "People"})
	}, 420, 320)
	if err := tt.Click("Grace"); err != nil {
		t.Fatal(err)
	}
	if selected != 1 {
		t.Fatalf("row %d chosen, want 1", selected)
	}
	if table, ok := tt.AccessByRole(ui.RoleTable, "People"); !ok || table.Name != "People" {
		t.Errorf("no table named People: %+v, found %v", table, ok)
	}
	if head, ok := tt.AccessByRole(ui.RoleColumnHeader, "Name"); !ok {
		t.Errorf("no column header: %+v, found %v", head, ok)
	}
}

func TestListRowClick(t *testing.T) {
	selected := -1
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		List(fc, []string{"Alpha", "Beta"}, ListProps{Selected: &selected, Label: "Letters"})
	}, 320, 200)
	if err := tt.Click("Beta"); err != nil {
		t.Fatal(err)
	}
	if selected != 1 {
		t.Fatalf("row %d chosen, want 1", selected)
	}
}

func TestGroupedListRowClick(t *testing.T) {
	selected := -1
	groups := []ListGroup{
		{Header: "A", Items: []string{"One", "Two"}},
		{Header: "B", Items: []string{"Three"}},
	}
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		GroupedList(fc, groups, ListProps{Selected: &selected, Label: "Groups"})
	}, 320, 300)
	if err := tt.Click("Three"); err != nil {
		t.Fatal(err)
	}
	if selected != 2 {
		t.Fatalf("item %d chosen, want 2", selected)
	}
	if err := tt.Click("One"); err != nil {
		t.Fatal(err)
	}
	if selected != 0 {
		t.Fatalf("item %d chosen, want 0", selected)
	}
}

func TestTreeExpands(t *testing.T) {
	selected := ""
	nodes := []TreeNode{
		{Label: "Docs", Children: []TreeNode{{Label: "Guide"}, {Label: "API"}}},
		{Label: "README"},
	}
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		Tree(fc, nodes, TreeProps{Selected: &selected, Label: "Files"})
	}, 320, 300)
	if tt.HasText("Guide") {
		t.Fatal("a closed item shows its children")
	}
	if err := tt.Click("Expand Docs"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("Guide") {
		t.Fatalf("the item did not open, texts %v", tt.Texts())
	}
	if err := tt.Click("Guide"); err != nil {
		t.Fatal(err)
	}
	if selected != "Guide" {
		t.Fatalf("chose %q, want Guide", selected)
	}
}

func TestCounterBadgeHidesZero(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		ui.Row(fc.Context).Gap(8).Children(func() {
			CounterBadge(fc, 0)
			CounterBadge(fc, 3)
		})
	}, 200, 80)
	if tt.HasText("0") {
		t.Errorf("zero shows, texts %v", tt.Texts())
	}
	if !tt.HasText("3") {
		t.Errorf("three does not show, texts %v", tt.Texts())
	}
}

func TestCardSelected(t *testing.T) {
	clicks := 0
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		ui.Column(fc.Context).Gap(8).Children(func() {
			if Card(fc, func() { Text(fc, "Basic plan") }, CardProps{Interactive: true}).Clicked() {
				clicks++
			}
			Card(fc, func() { Text(fc, "Pro plan") }, CardProps{Interactive: true, Selected: true})
		})
	}, 320, 240)
	if err := tt.Click("Basic plan"); err != nil {
		t.Fatal(err)
	}
	if clicks != 1 {
		t.Fatalf("clicked %d times, want 1", clicks)
	}
	chosen, ok := tt.AccessByRole(ui.RoleButton, "Pro plan")
	if !ok {
		t.Fatalf("no card named Pro plan among %v", tt.Texts())
	}
	if !chosen.Selected && !chosen.Checked {
		t.Errorf("the chosen card does not tell assistive technology: %+v", chosen)
	}
	plain, ok := tt.AccessByRole(ui.RoleButton, "Basic plan")
	if !ok {
		t.Fatal("no card named Basic plan")
	}
	if plain.Selected || plain.Checked {
		t.Errorf("an unchosen card reports chosen: %+v", plain)
	}
	if !plain.Focusable {
		t.Error("an interactive card does not take the focus")
	}
}

func TestPresenceBadgeIsNamed(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		PresenceBadge(fc, PresenceAway)
	}, 80, 80)
	if a, ok := tt.Access("Away"); !ok || a.Bounds.W == 0 {
		t.Fatalf("presence badge is not named Away: %+v", a)
	}
}
