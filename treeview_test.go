package fui

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func treeViewModel() *TreeModel {
	return &TreeModel{Roots: []*TreeModelNode{
		{Label: "Documents", Icon: Folder, Children: []*TreeModelNode{
			{Label: "Resume", Icon: Document},
			{Label: "Notes"},
		}},
		{Label: "Pictures", Icon: Grid, Children: []*TreeModelNode{
			{Label: "Holiday"},
		}},
	}}
}

func TestTreeViewExpandsWithChevron(t *testing.T) {
	m := treeViewModel()
	s := TreeViewState{}
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		TreeView(fc, m, &s, TreeViewProps{Label: "Files", ShowLines: true})
	}, 360, 280)
	tt.Frame()
	if tt.HasText("Resume") {
		t.Fatalf("a closed node shows its children, texts %v", tt.Texts())
	}
	if err := tt.Click("Expand Documents"); err != nil {
		t.Fatal(err)
	}
	if !m.Roots[0].Open {
		t.Fatal("the chevron did not open the node")
	}
	tt.Frame()
	if !tt.HasText("Resume") || !tt.HasText("Notes") {
		t.Fatalf("expanding did not show the children, texts %v", tt.Texts())
	}
	if err := tt.Click("Collapse Documents"); err != nil {
		t.Fatal(err)
	}
	if m.Roots[0].Open {
		t.Fatal("the chevron did not close the node")
	}
	tt.Frame()
	if tt.HasText("Resume") {
		t.Fatalf("collapsing kept the children shown, texts %v", tt.Texts())
	}
}

func TestTreeViewSelectsByClick(t *testing.T) {
	m := treeViewModel()
	s := TreeViewState{}
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		TreeView(fc, m, &s, TreeViewProps{Label: "Files"})
	}, 360, 280)
	if err := tt.Click("Pictures"); err != nil {
		t.Fatal(err)
	}
	if s.Selected != "Pictures" {
		t.Fatalf("selected %q, want Pictures", s.Selected)
	}
	if tree, ok := tt.AccessByRole(ui.RoleTree, "Files"); !ok || tree.Name != "Files" {
		t.Errorf("no tree named Files: %+v, found %v", tree, ok)
	}
	if item, ok := tt.AccessByRole(ui.RoleTreeItem, "Documents"); !ok {
		t.Errorf("no tree item named Documents: %+v, found %v", item, ok)
	}
}

func TestTreeViewKeyboardOpensNodes(t *testing.T) {
	m := treeViewModel()
	s := TreeViewState{}
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		TreeView(fc, m, &s, TreeViewProps{Label: "Files"})
	}, 360, 280)
	if err := tt.Click("Documents"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	if !m.Roots[0].Open {
		t.Fatalf("Right did not open the node, texts %v", tt.Texts())
	}
	if !tt.HasText("Resume") {
		t.Fatalf("the opened node shows no children, texts %v", tt.Texts())
	}
	tt.Key(0, ui.KeyLeft)
	tt.Frame()
	if m.Roots[0].Open {
		t.Fatal("Left did not close the node")
	}
}

func TestTreeViewCheckBoxTogglesState(t *testing.T) {
	m := treeViewModel()
	s := TreeViewState{}
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		TreeView(fc, m, &s, TreeViewProps{Label: "Files", Checkable: true})
	}, 360, 280)
	if err := tt.Click("Check Documents"); err != nil {
		t.Fatal(err)
	}
	if !s.Checked["Documents"] {
		t.Fatalf("checked %v, want Documents", s.Checked)
	}
	if err := tt.Click("Check Documents"); err != nil {
		t.Fatal(err)
	}
	if s.Checked["Documents"] {
		t.Fatalf("checked %v, want Documents unchecked", s.Checked)
	}
}

func TestTreeViewFollowsModelOpen(t *testing.T) {
	m := treeViewModel()
	s := TreeViewState{}
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		TreeView(fc, m, &s, TreeViewProps{Label: "Files"})
	}, 360, 280)
	tt.Frame()
	ExpandAll(m)
	tt.Frame()
	if !tt.HasText("Holiday") {
		t.Fatalf("ExpandAll did not show the tree, texts %v", tt.Texts())
	}
	CollapseAll(m)
	tt.Frame()
	if tt.HasText("Holiday") || tt.HasText("Resume") {
		t.Fatalf("CollapseAll kept the tree open, texts %v", tt.Texts())
	}
}
