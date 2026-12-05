package fui

import "testing"

func TestTableModelRows(t *testing.T) {
	m := &TableModel{Columns: []TableColumn{{Header: "Name"}, {Header: "Role"}}}
	m.AppendRow([]string{"Ada", "Engineer"})
	m.InsertRow(0, []string{"Grace", "Admiral"})
	m.InsertRow(99, []string{"Linus", "Maintainer"})
	if m.RowCount() != 3 {
		t.Fatalf("the model holds %d rows, want 3", m.RowCount())
	}
	if got := m.Value(0, 0); got != "Grace" {
		t.Errorf("row 0 is %q, want Grace", got)
	}
	if got := m.Value(2, 0); got != "Linus" {
		t.Errorf("row 2 is %q, want Linus", got)
	}
	if got := m.Value(9, 0); got != "" {
		t.Errorf("a row outside the model reads %q, want empty", got)
	}

	m.SetValue(1, 1, "Compiler")
	if got := m.Value(1, 1); got != "Compiler" {
		t.Errorf("the cell is %q, want Compiler", got)
	}
	m.SetValue(1, 2, "Engines")
	if got := m.Value(1, 2); got != "Engines" {
		t.Errorf("a grown row reads %q, want Engines", got)
	}
	m.SetValue(9, 0, "nobody")
	m.SetValue(0, -1, "nowhere")

	m.RemoveRow(0)
	m.RemoveRow(9)
	if m.RowCount() != 2 || m.Value(0, 0) != "Ada" {
		t.Fatalf("removing left %v, want Ada first", m.Rows)
	}
}

func TestTableModelSortStable(t *testing.T) {
	m := &TableModel{Rows: [][]string{
		{"b", "1"},
		{"a", "2"},
		{"a", "3"},
		{"c", "4"},
	}}
	m.SortBy(0, true)
	want := []string{"2", "3", "1", "4"}
	for i, w := range want {
		if got := m.Value(i, 1); got != w {
			t.Fatalf("ascending sort gives %v, want %v in the second column", m.Rows, want)
		}
	}
	m.SortBy(0, false)
	want = []string{"4", "1", "2", "3"}
	for i, w := range want {
		if got := m.Value(i, 1); got != w {
			t.Fatalf("descending sort gives %v, want %v in the second column", m.Rows, want)
		}
	}
}

func TestTableModelFilter(t *testing.T) {
	m := &TableModel{
		Columns: []TableColumn{{Header: "Name"}, {Header: "Team"}},
		Rows: [][]string{
			{"Ada", "Compiler"},
			{"Grace", "Navy"},
			{"Alan", "Math"},
		},
	}
	f := m.Filter("NAVY")
	if f.RowCount() != 1 || f.Value(0, 0) != "Grace" {
		t.Fatalf("the filter kept %v, want Grace only", f.Rows)
	}
	if len(f.Columns) != 2 || f.Columns[1].Header != "Team" {
		t.Fatalf("the filter kept columns %v", f.Columns)
	}
	f.SetValue(0, 0, "Hopper")
	if got := m.Value(1, 0); got != "Grace" {
		t.Errorf("editing the filter changed the model to %q", got)
	}
	if got := m.Filter("  ").RowCount(); got != 3 {
		t.Errorf("an empty filter kept %d rows, want 3", got)
	}
	if got := m.Filter("zzz").RowCount(); got != 0 {
		t.Errorf("a missing query kept %d rows, want 0", got)
	}
}

func TestTreeModelCounts(t *testing.T) {
	tree := &TreeModel{Roots: []*TreeModelNode{
		{Label: "src", Children: []*TreeModelNode{
			{Label: "main.go"},
			{Label: "ui", Children: []*TreeModelNode{{Label: "theme.go"}}},
		}},
		{Label: "README"},
	}}
	if got := tree.Count(); got != 5 {
		t.Fatalf("the tree counts %d nodes, want 5", got)
	}
	if got := tree.Visible(); got != 2 {
		t.Fatalf("a closed tree shows %d nodes, want its 2 roots", got)
	}
	tree.Roots[0].Open = true
	if got := tree.Visible(); got != 4 {
		t.Fatalf("opening src shows %d nodes, want 4", got)
	}
	tree.Roots[0].Children[1].Open = true
	if got := tree.Visible(); got != 5 {
		t.Fatalf("opening ui shows %d nodes, want 5", got)
	}

	ExpandAll(tree)
	if tree.Visible() != tree.Count() {
		t.Fatalf("ExpandAll shows %d of %d nodes", tree.Visible(), tree.Count())
	}
	CollapseAll(tree)
	if got := tree.Visible(); got != 2 {
		t.Fatalf("CollapseAll shows %d nodes, want the 2 roots", got)
	}
}
