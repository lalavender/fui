# Fluent UI for MyGo

The Fluent 2 design system as a Go package for [MyGo](https://github.com/egoist/mygo)'s
native UI toolkit. Every component is drawn by MyGo on the GPU, with no
webview, no JavaScript and no dependencies beyond MyGo itself.

![The gallery, light theme](docs/screenshots/light-overview.png)

## Setup

Fluent UI builds on the MyGo checkout beside it, through the `replace`
line in `go.mod`:

```
require github.com/egoist/mygo v0.0.0

replace github.com/egoist/mygo => ../mygo
```

Put a MyGo checkout at `../mygo`, or point the replace at yours. Go
1.27.3 or newer.

## Use it

Wrap the window's context in an `fui.Context`, which carries the theme,
and build the view from components. Each returns a `ui.Element`, so the
whole toolkit stays available for layout and style.

```go
package main

import (
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"fui"
)

type app struct {
	name string
	dark bool
	plan int
}

func (a *app) view(c *ui.Context) {
	theme := fui.Light()
	if a.dark {
		theme = fui.Dark()
	}
	fc := fui.New(c, theme)
	ui.Column(fc.Context).FillWidth().Padding(24).Gap(16).Children(func() {
		fui.Title1(fc, "Settings")
		fui.Field(fc, "Name", func() ui.Element {
			return fui.Input(fc, &a.name, fui.InputProps{Placeholder: "Ada Lovelace"})
		}, fui.FieldProps{Required: true, Hint: "As it appears on your ID."})
		fui.RadioGroup(fc, &a.plan, []fui.RadioOption[int]{
			{Value: 0, Label: "Free"},
			{Value: 1, Label: "Pro", Hint: "For small teams"},
		}, fui.RadioGroupProps{})
		ui.Row(fc.Context).Gap(8).Children(func() {
			fui.Button(fc, "Save", fui.ButtonProps{Appearance: fui.AppearancePrimary})
			fui.Button(fc, "Cancel")
		})
	})
}

func main() {
	a := &app{name: "Ada Lovelace"}
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:   "Settings",
			Width:   560,
			Height:  480,
			Content: ui.View(a.view),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```

`fui.Auto(c)` follows the desktop's light or dark appearance instead.

## Theme

`fui.Light()` and `fui.Dark()` return the Fluent 2 web themes. A `Theme`
holds the semantic tokens every component reads:

- `C`, colors: `NeutralForeground1..4`, `NeutralBackground1..6`,
  `NeutralStroke1..3`, the brand ramp, status colors, overlays.
- `R`, radii: `Small` 2, `Medium` 4, `Large` 6, `XLarge` 8, `Circular`.
- `T`, the type ramp: `Caption2`, `Caption1`, `Body1`, `Body1Strong`,
  `Body2`, `Subtitle1`, `Subtitle2`, `Title1..3`, `LargeTitle`, `Display`.
- `UI`, the toolkit theme set on the context, so a `ui.Button` mixed into
  a Fluent view matches.

Change a copy to retheme the library, or build a `Theme` of your own with
the same fields.

## Components

78 exported builders: the Fluent 2 component set and the type styles. The whole list
with signatures lives in [docs/COVERAGE.md](docs/COVERAGE.md).

| Group | Components |
| --- | --- |
| Actions | Button, IconButton, CompoundButton, ToggleButton, MenuButton, SplitButton |
| Input | Input, Textarea, Field, SearchBox, Combobox, TagPicker |
| Choice | Checkbox, RadioGroup, Switch, Slider, RangeSlider, SpinButton, Rating |
| Selection | Select, Dropdown, Tag, TagGroup |
| Pickers | DatePicker, TimePicker, ColorPicker, SwatchColorPicker |
| Navigation | Tabs, Breadcrumb, Link, Accordion, Toolbar, CommandBar, Nav |
| Overlays | Dialog, Drawer, Popover, Tooltip, Menu, ContextMenu, TeachingBubble, Coachmark, Toast, ToastStack |
| Display | Avatar, PresenceBadge, Persona, Facepile, Badge, CounterBadge, Card, Image |
| Data | Table, List, GroupedList, Tree, Skeleton, Shimmer |
| Feedback | MessageBar, ProgressBar, Spinner, InfoLabel, Fieldset, Divider |
| Type | Text, Display, Title1..3, Subtitle1..2, Body1..2, Caption1..2, Label |

![Choice controls](docs/screenshots/light-choice.png)

## Gallery

The gallery shows every component with its states, in both themes:

    go run ./examples/gallery

It is also the package's integration test. `go test ./examples/gallery`
renders every page into an in-memory frame and fails on a component that
panics or draws nothing.

![The display components, dark theme](docs/screenshots/dark-display.png)

## Tests

    go test ./...

Components are tested through `ui.NewTester`, which clicks, types and
presses keys in a window that never opens, then asserts the user-visible
result. There are behavior tests for each control, from a checkbox
toggling to a menu choice, a calendar day pick and a drawer opening and
closing on Escape.

## Fidelity and limits

Honest notes on what differs from Fluent 2 on the web:

- **RangeSlider** draws with the toolkit's own slider, whose knobs are
  platform capsules. The filled track uses the brand color, but the knobs
  are not Fluent. A Fluent one needs toolkit support for drawing both
  knobs, which `SliderBase` has and `RangeSlider` does not.
- **Drawer** snaps open; it has no slide animation yet.
- **CommandBar** does not overflow into a menu when it runs out of width.
- **Dialogs** always close on a backdrop press, as `ui.DialogBase` does;
  there is no "stay open with unsaved changes" option.
- **Combobox** commits a value when one is chosen; typed text that matches
  nothing reverts, as the toolkit's own combobox does.
- **Table** draws its rows eagerly. Use `List` for thousands of rows: it
  builds only the rows in view.
- **DatePicker** seeded with a date opens on that month; choosing the very
  day it opened on reports no change, since `ui.Calendar` only reports a
  different day.
- The parsers and menus follow the toolkit's accessibility, focus and
  keyboard behavior, which is not Fluent's JavaScript focus trap in every
  corner.

Legacy Fluent v8 components that have no Fluent 2 counterpart here are
mapped where they exist under another name, and listed in
[COVERAGE.md](docs/COVERAGE.md) where they are not built.

## Layout

| File | Contents |
| --- | --- |
| `theme.go` | Fluent 2 tokens, light and dark palettes |
| `context.go` | `Context`, `New`, `Auto`, `View` |
| `text.go` | The type ramp builders |
| `icons.go` | The icon set, as SVG |
| `button.go`, `input.go` | Buttons, fields, text inputs, divider |
| `choice.go`, `selection.go`, `pickers.go` | Choice controls, list boxes, pickers |
| `navigation.go`, `overlay.go`, `toast.go` | Tabs, navigation, overlays and menus |
| `display.go`, `feedback.go` | People, data and feedback |
| `examples/gallery` | The demo app and its integration tests |
| `docs/PATTERNS.md` | The conventions a new component follows |
