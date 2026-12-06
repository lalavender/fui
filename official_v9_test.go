package fui

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestAlertShowsLevelTitleAndDismisses(t *testing.T) {
	dismissed := 0
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		ui.Column(fc.Context).Padding(20).Width(420).Gap(8).Children(func() {
			Alert(fc, MessageWarning, "Storage almost full", AlertProps{
				Body:        "Delete a few files to free space.",
				Dismissible: true,
				OnDismiss:   func() { dismissed++ },
			})
			Text(fc, "Elsewhere")
		})
	}, 480, 240)

	if !tt.HasText("Storage almost full") || !tt.HasText("Delete a few files to free space.") {
		t.Fatalf("alert is missing its title or body, texts %v", tt.Texts())
	}
	if _, ok := tt.AccessByRole(ui.RoleAlert, ""); !ok {
		t.Fatalf("alert is not read as an alert, texts %v", tt.Texts())
	}
	if err := tt.Click("Dismiss"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(10 * time.Millisecond)
	if dismissed != 1 {
		t.Fatalf("dismiss ran %d times, want once", dismissed)
	}
}

func TestInfoButtonOpensTipAndEscapeCloses(t *testing.T) {
	const tip = "Sync keeps your notes in step across devices."
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		ui.Row(fc.Context).Padding(20).Gap(8).AlignItems(ui.Center).Children(func() {
			Text(fc, "Sync")
			InfoButton(fc, "About sync", tip)
		})
	}, 480, 320)

	if tt.HasText(tip) {
		t.Fatalf("tip shows before the button is pressed, texts %v", tt.Texts())
	}
	if err := tt.Click("About sync"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(10 * time.Millisecond)
	if !tt.HasText(tip) {
		t.Fatalf("press did not open the tip, texts %v", tt.Texts())
	}
	tt.Key(0, ui.KeyEscape)
	tt.Advance(10 * time.Millisecond)
	if tt.HasText(tip) {
		t.Fatalf("Escape left the tip open, texts %v", tt.Texts())
	}
}

func TestOverflowHidesItemsPastMaxAndOpensMenu(t *testing.T) {
	chosen := ""
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		Overflow(fc, 2, []func(){
			func() { Button(fc, "Bold", ButtonProps{Appearance: AppearanceSubtle}) },
			func() { Button(fc, "Italic", ButtonProps{Appearance: AppearanceSubtle}) },
			func() { Button(fc, "Underline", ButtonProps{Appearance: AppearanceSubtle}) },
		}, []MenuItem{
			{Label: "Underline", OnSelect: func() { chosen = "underline" }},
		}, OverflowProps{Label: "Formatting"})
	}, 480, 240)

	if !tt.HasText("Bold") || !tt.HasText("Italic") {
		t.Fatalf("the items within max are missing, texts %v", tt.Texts())
	}
	if tt.HasText("Underline") {
		t.Fatalf("an item past max is still shown, texts %v", tt.Texts())
	}
	if err := tt.Click("More"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(10 * time.Millisecond)
	if !tt.HasText("Underline") {
		t.Fatalf("the More menu did not open, texts %v", tt.Texts())
	}
	if err := tt.Click("Underline"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(10 * time.Millisecond)
	if chosen != "underline" {
		t.Fatalf("the menu item did not run, chosen %q", chosen)
	}
}

func TestAvatarGroupShowsCountAndListsHiddenName(t *testing.T) {
	names := []string{"Ava Chen", "Ben Diaz", "Kim Lee"}
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		ui.Column(fc.Context).Padding(20).Gap(8).Children(func() {
			AvatarGroup(fc, names, AvatarGroupProps{Max: 2})
		})
	}, 480, 320)

	if !tt.HasText("+1") {
		t.Fatalf("the group does not count the avatar left out, texts %v", tt.Texts())
	}
	if tt.HasText("Kim Lee") {
		t.Fatalf("the avatar past Max is shown before the popover opens, texts %v", tt.Texts())
	}
	if a, ok := tt.AccessByRole(ui.RoleGroup, "3 people"); !ok {
		t.Errorf("the group is not named with its count, access %+v", a)
	}
	if err := tt.Click("+1"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(10 * time.Millisecond)
	if !tt.HasText("Kim Lee") {
		t.Fatalf("the popover does not list the hidden name, texts %v", tt.Texts())
	}
}

func TestRatingDisplayShowsValueAndCount(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		ui.Row(fc.Context).Padding(20).Gap(8).AlignItems(ui.Center).Children(func() {
			RatingDisplay(fc, 4.5, 5, RatingDisplayProps{Count: 128})
		})
	}, 480, 160)

	if !tt.HasText("4.5") {
		t.Fatalf("the rating value is missing, texts %v", tt.Texts())
	}
	if !tt.HasText("(128)") {
		t.Fatalf("the rating count is missing, texts %v", tt.Texts())
	}
}

func TestInteractionTagRunsItsActions(t *testing.T) {
	clicks, secondary, dismissals := 0, 0, 0
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		ui.Row(fc.Context).Padding(20).Children(func() {
			InteractionTag(fc, "Design", InteractionTagProps{
				Icon:          PersonIcon,
				OnClick:       func() { clicks++ },
				SecondaryIcon: More,
				OnSecondary:   func() { secondary++ },
				Dismissible:   true,
				OnDismiss:     func() { dismissals++ },
			})
		})
	}, 480, 200)

	if !tt.HasText("Design") {
		t.Fatalf("the tag is missing its text, texts %v", tt.Texts())
	}
	if err := tt.Click("Design"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(10 * time.Millisecond)
	if clicks != 1 {
		t.Fatalf("the tag ran OnClick %d times, want once", clicks)
	}
	if err := tt.Click("More options"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(10 * time.Millisecond)
	if secondary != 1 {
		t.Fatalf("the tag ran OnSecondary %d times, want once", secondary)
	}
	if err := tt.Click("Dismiss Design"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(10 * time.Millisecond)
	if dismissals != 1 {
		t.Fatalf("the tag ran OnDismiss %d times, want once", dismissals)
	}
}

func TestAnchorButtonOpensURL(t *testing.T) {
	const url = "https://example.com/docs"
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		ui.Row(fc.Context).Padding(20).Children(func() {
			AnchorButton(fc, "Open docs", url, LinkProps{External: true})
		})
	}, 480, 160)

	if a, ok := tt.AccessByRole(ui.RoleLink, "Open docs"); !ok {
		t.Fatalf("the anchor button is not a link for assistive technology, access %+v", a)
	}
	if err := tt.Click("Open docs"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(10 * time.Millisecond)
	opened := tt.OpenedURLs()
	if len(opened) != 1 || opened[0] != url {
		t.Fatalf("opened %v, want [%s]", opened, url)
	}
}
