package fui

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestTextButtonClicks(t *testing.T) {
	clicks := 0
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		ui.Column(fc.Context).Padding(20).Children(func() {
			if TextButton(fc, "Learn more").Clicked() {
				clicks++
			}
		})
	}, 240, 120)
	if err := tt.Click("Learn more"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(10 * time.Millisecond)
	if clicks != 1 {
		t.Fatalf("the text button reported %d clicks, texts %v", clicks, tt.Texts())
	}
	if a, ok := tt.AccessByRole(ui.RoleButton, "Learn more"); !ok || a.Disabled {
		t.Fatalf("the button reads %+v, found %v", a, ok)
	}
}

func TestLoadingButtonClicksOnlyWhenIdle(t *testing.T) {
	clicks := 0
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		ui.Row(fc.Context).Padding(20).Gap(8).Children(func() {
			if LoadingButton(fc, "Save").Clicked() {
				clicks++
			}
			if LoadingButton(fc, "Saving", LoadingButtonProps{Loading: true}).Clicked() {
				clicks++
			}
		})
	}, 360, 140)
	if a, ok := tt.AccessByRole(ui.RoleButton, "Saving"); !ok || a.Name != "Saving" {
		t.Fatalf("the loading button reads %+v, found %v", a, ok)
	}
	if err := tt.Click("Save"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(10 * time.Millisecond)
	if clicks != 1 {
		t.Fatalf("the idle button reported %d clicks", clicks)
	}
	// The loading button is disabled, so the press reaches nothing.
	_ = tt.Click("Saving")
	tt.Advance(10 * time.Millisecond)
	if clicks != 1 {
		t.Fatalf("the loading button reported a click: %d in all, texts %v", clicks, tt.Texts())
	}
}

func TestProgressButtonRenders(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		ui.Row(fc.Context).Padding(20).Children(func() {
			ProgressButton(fc, "Uploading", ProgressButtonProps{Progress: 0.5})
		})
	}, 320, 100)
	if !tt.HasText("Uploading") {
		t.Fatalf("the label is not there, texts %v", tt.Texts())
	}
	img := tt.Image()
	if img == nil {
		t.Fatal("no frame")
	}
	r, ok := tt.Find("Uploading")
	if !ok {
		t.Fatalf("no label box, texts %v", tt.Texts())
	}
	y := int(r.Y + r.H/2)
	left := img.RGBAAt(int(r.X)+8, y)
	if left.B < 140 || left.R > 90 {
		t.Fatalf("the left of the face is %v, want the brand fill", left)
	}
	right := img.RGBAAt(int(r.X+r.W)-8, y)
	if right.R < 230 || right.G < 230 || right.B < 230 {
		t.Fatalf("the right of the face is %v, want the unfilled face", right)
	}
}

func TestCopyableTextCopies(t *testing.T) {
	const text = "npm install fui"
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		ui.Column(fc.Context).Padding(20).Children(func() {
			CopyableText(fc, text)
		})
	}, 320, 120)
	if !tt.HasText(text) {
		t.Fatalf("the text is not there, texts %v", tt.Texts())
	}
	if err := tt.Click("Copy"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(10 * time.Millisecond)
	if got := tt.Clipboard(); got != text {
		t.Fatalf("the clipboard holds %q, want %q", got, text)
	}
	if !tt.HasText("Copied") {
		t.Fatalf("the button does not say it copied, texts %v", tt.Texts())
	}
	tt.Advance(2 * copyHint)
	if tt.HasText("Copied") {
		t.Fatalf("the caption stayed, texts %v", tt.Texts())
	}
}

func TestPasswordBoxTogglesReveal(t *testing.T) {
	value := "hunter2"
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		ui.Column(fc.Context).Padding(20).Children(func() {
			PasswordBox(fc, &value, PasswordBoxProps{Label: "Password"})
		})
	}, 360, 140)
	field, ok := tt.AccessByRole(ui.RoleTextField, "Password")
	if !ok || !field.Password || field.Value != "" {
		t.Fatalf("the hidden field reads %+v, found %v", field, ok)
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "Show password"); !ok {
		t.Fatalf("no reveal button, texts %v", tt.Texts())
	}
	if err := tt.Click("Show password"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(10 * time.Millisecond)
	if value != "hunter2" {
		t.Fatalf("revealing changed the value to %q", value)
	}
	field, ok = tt.AccessByRole(ui.RoleTextField, "Password")
	if !ok || field.Password || field.Value != value {
		t.Fatalf("the revealed field reads %+v, found %v", field, ok)
	}
	hide, ok := tt.AccessByRole(ui.RoleButton, "Hide password")
	if !ok || !hide.Checked {
		t.Fatalf("the toggle reads %+v, found %v", hide, ok)
	}
	if err := tt.Click("Hide password"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(10 * time.Millisecond)
	if _, ok := tt.AccessByRole(ui.RoleButton, "Show password"); !ok {
		t.Fatalf("the toggle did not go back, texts %v", tt.Texts())
	}
	if value != "hunter2" {
		t.Fatalf("hiding changed the value to %q", value)
	}
}

func TestAutoSuggestBoxFiltersAndCommits(t *testing.T) {
	value, committed := "", ""
	items := []string{"React", "Vue", "Angular"}
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		ui.Column(fc.Context).Padding(20).Children(func() {
			AutoSuggestBox(fc, &value, AutoSuggestBoxProps{
				Placeholder: "Framework",
				Items:       items,
				OnCommit:    func(v string) { committed = v },
			})
		})
	}, 320, 300)
	tt.ClickAt(120, 36)
	tt.Advance(10 * time.Millisecond)
	if !tt.HasText("Vue") {
		t.Fatalf("the popup does not list the items, texts %v", tt.Texts())
	}
	tt.Type("re")
	tt.Advance(10 * time.Millisecond)
	if !tt.HasText("React") || tt.HasText("Vue") {
		t.Fatalf("the popup does not filter, texts %v", tt.Texts())
	}
	tt.Key(0, ui.KeyEnter)
	tt.Advance(10 * time.Millisecond)
	if committed != "React" || value != "React" {
		t.Fatalf("commit is %q and value %q, texts %v", committed, value, tt.Texts())
	}
}

func TestShortcutPickerRecordsChord(t *testing.T) {
	value := ""
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		ui.Column(fc.Context).Padding(20).Children(func() {
			ShortcutPicker(fc, ShortcutPickerProps{Value: &value})
		})
	}, 480, 360)
	if !tt.HasText("Record shortcut") {
		t.Fatalf("the field shows %v", tt.Texts())
	}
	if err := tt.Click("Record shortcut"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(20 * time.Millisecond)
	tt.Key(ui.Ctrl|ui.Shift, ui.KeyP)
	tt.Advance(20 * time.Millisecond)
	if !tt.HasText("Ctrl+Shift+P") {
		t.Fatalf("the dialog does not show the chord, texts %v", tt.Texts())
	}
	tt.Key(0, ui.KeyEnter)
	tt.Advance(20 * time.Millisecond)
	if value != "Ctrl+Shift+P" {
		t.Fatalf("the picker holds %q, texts %v", value, tt.Texts())
	}
	if !tt.HasText("Ctrl+Shift+P") {
		t.Fatalf("the field does not show the shortcut, texts %v", tt.Texts())
	}
}

func TestShortcutPickerCancels(t *testing.T) {
	value := ""
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		ui.Column(fc.Context).Padding(20).Children(func() {
			ShortcutPicker(fc, ShortcutPickerProps{Value: &value})
		})
	}, 480, 360)
	if err := tt.Click("Record shortcut"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(20 * time.Millisecond)
	tt.Key(0, ui.KeyEscape)
	tt.Advance(20 * time.Millisecond)
	if value != "" {
		t.Fatalf("escape recorded %q", value)
	}
}
