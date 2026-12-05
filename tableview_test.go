package fui

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func tableViewModel() *TableModel {
	return &TableModel{
		Columns: []TableColumn{{Header: "Person"}, {Header: "Role", Width: 120}},
		Rows: [][]string{
			{"Carol", "Designer"},
			{"Ada", "Engineer"},
			{"Bob", "Admiral"},
		},
	}
}

func newTableViewState() TableViewState {
	return TableViewState{Selected: -1, EditingRow: -1, EditingCol: -1}
}

func TestTableViewSortToggles(t *testing.T) {
	m := tableViewModel()
	s := newTableViewState()
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		TableView(fc, m, &s, TableViewProps{Height: 240, Label: "People"})
	}, 480, 280)
	tt.Frame()
	if s.SortCol != 0 {
		t.Fatalf("sort column %d, want 0", s.SortCol)
	}
	if err := tt.Click("Person"); err != nil {
		t.Fatal(err)
	}
	if !s.Ascending || m.Rows[0][0] != "Ada" {
		t.Fatalf("after the first click ascending=%v rows=%v", s.Ascending, m.Rows)
	}
	if err := tt.Click("Person"); err != nil {
		t.Fatal(err)
	}
	if s.Ascending || m.Rows[0][0] != "Carol" {
		t.Fatalf("after the second click ascending=%v rows=%v", s.Ascending, m.Rows)
	}
	if err := tt.Click("Role"); err != nil {
		t.Fatal(err)
	}
	if s.SortCol != 1 || !s.Ascending || m.Rows[0][1] != "Admiral" {
		t.Fatalf("after the third click col=%d ascending=%v rows=%v", s.SortCol, s.Ascending, m.Rows)
	}
}

func TestTableViewFilterHidesRows(t *testing.T) {
	m := tableViewModel()
	s := newTableViewState()
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		TableView(fc, m, &s, TableViewProps{Height: 240})
	}, 480, 280)
	tt.Frame()
	s.Filter = "ENG"
	tt.Frame()
	if tt.HasText("Carol") || tt.HasText("Bob") {
		t.Fatalf("the filter kept rows, texts %v", tt.Texts())
	}
	if !tt.HasText("Ada") {
		t.Fatalf("the filter hid the matching row, texts %v", tt.Texts())
	}
	s.Filter = "  "
	tt.Frame()
	if !tt.HasText("Carol") || !tt.HasText("Bob") {
		t.Fatalf("clearing the filter kept rows hidden, texts %v", tt.Texts())
	}
}

func TestTableViewRowClickSelects(t *testing.T) {
	m := tableViewModel()
	s := newTableViewState()
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		TableView(fc, m, &s, TableViewProps{Height: 240, Label: "People"})
	}, 480, 280)
	if err := tt.Click("Ada"); err != nil {
		t.Fatal(err)
	}
	if s.Selected != 1 {
		t.Fatalf("row %d chosen, want 1", s.Selected)
	}
	if table, ok := tt.AccessByRole(ui.RoleTable, "People"); !ok || table.Name != "People" {
		t.Errorf("no table named People: %+v, found %v", table, ok)
	}
	if head, ok := tt.AccessByRole(ui.RoleColumnHeader, "Person"); !ok {
		t.Errorf("no column header: %+v, found %v", head, ok)
	}
	if cell, ok := tt.AccessByRole(ui.RoleCell, "Ada"); !ok {
		t.Errorf("no cell named Ada: %+v, found %v", cell, ok)
	}
	if err := tt.Click("Bob"); err != nil {
		t.Fatal(err)
	}
	if s.Selected != 2 {
		t.Fatalf("row %d chosen, want 2", s.Selected)
	}
}

func TestTableViewEditableCellCommits(t *testing.T) {
	m := tableViewModel()
	s := newTableViewState()
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		TableView(fc, m, &s, TableViewProps{Height: 240, Editable: true})
	}, 480, 280)
	// A double click: the first click chooses the row, the second opens
	// the field.
	if err := tt.Click("Ada"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Ada"); err != nil {
		t.Fatal(err)
	}
	if s.EditingRow != 1 || s.EditingCol != 0 {
		t.Fatalf("editing cell %d,%d, want 1,0", s.EditingRow, s.EditingCol)
	}
	tt.Type("Zoe")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if got := m.Value(1, 0); got != "AdaZoe" {
		t.Fatalf("cell is %q, want AdaZoe", got)
	}
	if s.EditingRow != -1 || s.EditingCol != -1 {
		t.Fatalf("editing cell %d,%d after Enter, want -1,-1", s.EditingRow, s.EditingCol)
	}
	tt.Frame()
	if !tt.HasText("AdaZoe") {
		t.Fatalf("the cell does not show the new value, texts %v", tt.Texts())
	}
}

func TestTableViewEditorCommitsOnBlur(t *testing.T) {
	m := tableViewModel()
	s := newTableViewState()
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		TableView(fc, m, &s, TableViewProps{Height: 240, Editable: true})
	}, 480, 280)
	if err := tt.Click("Bob"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Bob"); err != nil {
		t.Fatal(err)
	}
	if s.EditingRow != 2 {
		t.Fatalf("editing row %d, want 2", s.EditingRow)
	}
	tt.Type("X")
	if err := tt.Click("Carol"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if got := m.Value(2, 0); !strings.HasPrefix(got, "Bob") || !strings.HasSuffix(got, "X") {
		t.Fatalf("cell is %q after the focus left, want BobX", got)
	}
}

func TestTableViewScrollsWithAPinnedHeader(t *testing.T) {
	m := &TableModel{Columns: []TableColumn{{Header: "Person"}}}
	for i := range 40 {
		m.Rows = append(m.Rows, []string{"Person " + string(rune('A'+i%26)) + strings.Repeat("x", i%3)})
	}
	s := newTableViewState()
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		TableView(fc, m, &s, TableViewProps{Height: 200, Label: "People"})
	}, 420, 240)
	tt.Frame()
	top, ok := tt.Find("Person")
	if !ok {
		t.Fatalf("the header is not shown")
	}
	tt.Wheel(top.X+top.W/2, top.Y+top.H, 0, 400)
	tt.Frame()
	after, ok := tt.Find("Person")
	if !ok {
		t.Fatalf("the header scrolled away, texts %v", tt.Texts())
	}
	if after.Y != top.Y {
		t.Fatalf("the header moved from %v to %v", top.Y, after.Y)
	}
}
