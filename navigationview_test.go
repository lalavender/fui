package fui

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestNavigationViewSelects(t *testing.T) {
	expanded := false
	state := &NavigationState{Items: []PaneNode{
		PaneItemHeader{Title: "Work"},
		PaneItem{Key: "home", Title: "Home", URL: "/home", Icon: Home, Badge: 3},
		PaneItemExpander{Key: "files", Title: "Files", Icon: Folder,
			Expanded: &expanded,
			Children: []PaneNode{PaneItem{Key: "docs", Title: "Docs", URL: "/docs", Icon: Document}},
		},
		PaneItemSeparator{},
		PaneItemEmpty{},
		PaneItem{Key: "trash", Title: "Trash", Icon: Delete, Disabled: true},
	}}
	var gotKey, gotURL string
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		NavigationView(fc, state, NavigationViewProps{
			Title: "MyGo",
			Footer: []PaneNode{
				PaneItem{Key: "settings", Title: "Settings", Icon: Settings},
			},
			OnSelect: func(key, url string) { gotKey, gotURL = key, url },
			Content:  func(c *Context) { Text(c, "Home page") },
		})
	}, 800, 480)
	for _, want := range []string{"Home", "Files", "Trash", "Settings", "Home page"} {
		if !tt.HasText(want) {
			t.Fatalf("pane shows no %q, texts %v", want, tt.Texts())
		}
	}
	if tt.HasText("Docs") {
		t.Fatalf("a closed expander shows its children, texts %v", tt.Texts())
	}
	if err := tt.Click("Home"); err != nil {
		t.Fatal(err)
	}
	if state.Current != "home" || gotKey != "home" || gotURL != "/home" {
		t.Fatalf("chose %q (%q, %q)", state.Current, gotKey, gotURL)
	}
	if err := tt.Click("Files"); err != nil {
		t.Fatal(err)
	}
	if !expanded {
		t.Fatal("the expander did not open")
	}
	tt.Frame()
	if !tt.HasText("Docs") {
		t.Fatalf("the open expander shows no children, texts %v", tt.Texts())
	}
	home, _ := tt.Find("Home")
	docs, _ := tt.Find("Docs")
	if docs.X <= home.X {
		t.Fatalf("child at %v is not indented past its parent at %v", docs.X, home.X)
	}
	if err := tt.Click("Docs"); err != nil {
		t.Fatal(err)
	}
	if state.Current != "docs" || gotURL != "/docs" {
		t.Fatalf("chose %q (%q, %q)", state.Current, gotKey, gotURL)
	}
	if err := tt.Click("Settings"); err != nil {
		t.Fatal(err)
	}
	if state.Current != "settings" {
		t.Fatalf("footer row chose %q", state.Current)
	}
}

func TestNavigationViewExpanderWithoutAFlag(t *testing.T) {
	state := &NavigationState{
		Items: []PaneNode{
			PaneItemExpander{Key: "files", Title: "Files", Icon: Folder,
				Children: []PaneNode{PaneItem{Key: "docs", Title: "Docs"}},
			},
		},
		Footer: []PaneNode{PaneItem{Key: "about", Title: "About"}},
	}
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		NavigationView(fc, state)
	}, 480, 320)
	if err := tt.Click("Files"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText("Docs") {
		t.Fatalf("the expander kept its children closed, texts %v", tt.Texts())
	}
	if err := tt.Click("Files"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if tt.HasText("Docs") {
		t.Fatalf("the expander did not close, texts %v", tt.Texts())
	}
	if err := tt.Click("About"); err != nil {
		t.Fatal(err)
	}
	if state.Current != "about" {
		t.Fatalf("the state's footer chose %q", state.Current)
	}
}

func TestNavigationViewCompact(t *testing.T) {
	state := &NavigationState{Items: []PaneNode{
		PaneItem{Key: "home", Title: "Home", Icon: Home},
	}}
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		NavigationView(fc, state, NavigationViewProps{
			Title:   "MyGo",
			Content: func(c *Context) { Text(c, "Home page") },
		})
	}, 800, 480)
	wide, ok := tt.Find("Home page")
	if !ok || wide.X < navigationPaneWidth {
		t.Fatalf("content at %v does not sit beside the pane", wide.X)
	}
	if err := tt.Click("Toggle navigation"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !state.Compact {
		t.Fatal("the header button did not fold the pane")
	}
	narrow, ok := tt.Find("Home page")
	if !ok || narrow.X >= wide.X {
		t.Fatalf("content at %v did not move in from %v", narrow.X, wide.X)
	}
	if err := tt.Click("Home"); err != nil {
		t.Fatal(err)
	}
	if state.Current != "home" {
		t.Fatalf("compact row chose %q", state.Current)
	}
}
