package fui

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestPageHeadings(t *testing.T) {
	clicks := 0
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		Page(fc, func() {
			Text(fc, "The body of the page.")
		}, PageProps{
			Title:    "Settings",
			Subtitle: "Appearance and privacy",
			Actions: func() {
				if Button(fc, "Save").Clicked() {
					clicks++
				}
			},
		})
	}, 720, 360)
	for _, want := range []string{"Settings", "Appearance and privacy", "The body of the page.", "Save"} {
		if !tt.HasText(want) {
			t.Fatalf("page shows no %q, texts %v", want, tt.Texts())
		}
	}
	if err := tt.Click("Save"); err != nil {
		t.Fatal(err)
	}
	if clicks != 1 {
		t.Fatalf("page action ran %d times", clicks)
	}
}

func TestContentPageHeadings(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		ContentPage(fc, func() {
			Text(fc, "Scrolled content.")
		}, PageProps{Title: "Notes", Subtitle: "Everything you wrote"})
	}, 640, 360)
	for _, want := range []string{"Notes", "Everything you wrote", "Scrolled content."} {
		if !tt.HasText(want) {
			t.Fatalf("content page shows no %q, texts %v", want, tt.Texts())
		}
	}
}

func TestScrollablePageHeadings(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		ui.Row(c).Fill().Children(func() {
			ui.Column(fc.Context).Width(200).Children(func() {
				Text(fc, "Sidebar")
			})
			ScrollablePage(fc, func() {
				Text(fc, "Files")
			}, PageProps{Title: "Documents"})
		})
	}, 720, 360)
	for _, want := range []string{"Sidebar", "Documents", "Files"} {
		if !tt.HasText(want) {
			t.Fatalf("scrollable page shows no %q, texts %v", want, tt.Texts())
		}
	}
}
