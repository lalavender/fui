package fui

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestTabsChoose(t *testing.T) {
	for name, p := range map[string]TabsProps{
		"underline": {},
		"pills":     {Appearance: TabsPills},
	} {
		t.Run(name, func(t *testing.T) {
			selected := 0
			tt := ui.NewTester(func(c *ui.Context) {
				fc := New(c, Light())
				Tabs(fc, &selected, []string{"General", "Appearance"}, p)
			}, 320, 120)
			if err := tt.Click("Appearance"); err != nil {
				t.Fatal(err)
			}
			if selected != 1 {
				t.Fatalf("tab chosen %d, texts %v", selected, tt.Texts())
			}
		})
	}
}

func TestBreadcrumbChoose(t *testing.T) {
	chosen := -1
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		Breadcrumb(fc, []string{"Home", "Docs", "Guide"}, &chosen, BreadcrumbProps{Label: "Path"})
	}, 400, 80)
	if err := tt.Click("Home"); err != nil {
		t.Fatal(err)
	}
	if chosen != 0 {
		t.Fatalf("crumb chosen %d, texts %v", chosen, tt.Texts())
	}
	if err := tt.Click("Docs"); err != nil {
		t.Fatal(err)
	}
	if chosen != 1 {
		t.Fatalf("crumb chosen %d, texts %v", chosen, tt.Texts())
	}
}

func TestAccordionOpens(t *testing.T) {
	for name, multiple := range map[string]bool{"one": false, "multiple": true} {
		t.Run(name, func(t *testing.T) {
			tt := ui.NewTester(func(c *ui.Context) {
				fc := New(c, Light())
				Accordion(fc, []AccordionItem{
					{Title: "General", Body: func() { Text(fc, "Start at login") }},
					{Title: "Privacy", Body: func() { Text(fc, "Send usage data") }},
				}, AccordionProps{Multiple: multiple})
			}, 400, 240)
			if tt.HasText("Start at login") {
				t.Fatal("closed section shows its body")
			}
			if err := tt.Click("General"); err != nil {
				t.Fatal(err)
			}
			tt.Advance(250 * time.Millisecond)
			if !tt.HasText("Start at login") {
				t.Fatalf("opened section shows no body, texts %v", tt.Texts())
			}
			if err := tt.Click("Privacy"); err != nil {
				t.Fatal(err)
			}
			tt.Advance(250 * time.Millisecond)
			if !tt.HasText("Send usage data") {
				t.Fatalf("second section shows no body, texts %v", tt.Texts())
			}
			if closed := !tt.HasText("Start at login"); closed == multiple {
				t.Fatalf("multiple %v left the first section showing: %v", multiple, tt.Texts())
			}
		})
	}
}

func TestNavChoose(t *testing.T) {
	selected := 0
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		Nav(fc, []NavItem{{Label: "Home", Icon: Home}, {Label: "Files", Icon: Folder}}, &selected,
			NavProps{Label: "Sidebar"})
	}, 320, 240)
	if err := tt.Click("Files"); err != nil {
		t.Fatal(err)
	}
	if selected != 1 {
		t.Fatalf("nav item chosen %d, texts %v", selected, tt.Texts())
	}
}

func TestHyperlinkOpens(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		Hyperlink(fc, "Privacy policy", "https://example.com/privacy", LinkProps{External: true})
	}, 320, 60)
	if err := tt.Click("Privacy policy"); err != nil {
		t.Fatal(err)
	}
	if urls := tt.OpenedURLs(); len(urls) != 1 || urls[0] != "https://example.com/privacy" {
		t.Fatalf("opened %v", urls)
	}
}

func TestToolbarClicks(t *testing.T) {
	clicks := 0
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		CommandBar(fc, func() {
			if Button(fc, "Save").Clicked() {
				clicks++
			}
		}, ToolbarProps{Label: "Format"})
	}, 320, 80)
	if err := tt.Click("Save"); err != nil {
		t.Fatal(err)
	}
	if clicks != 1 {
		t.Fatalf("toolbar button clicked %d times, texts %v", clicks, tt.Texts())
	}
}
