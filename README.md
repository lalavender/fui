# Fluent UI for MyGo

The [PySide6-FluentUI-QML](https://github.com/zhuzichu520/PySide6-FluentUI-QML)
component set as a Go package for
[MyGo](https://github.com/egoist/mygo)'s native UI toolkit. Every component
is drawn by MyGo on the GPU, with no webview, no JavaScript and no
dependencies beyond MyGo itself.

All 95 public types the reference `FluentUI` module registers have a Go
counterpart. [docs/REFERENCE.md](docs/REFERENCE.md) is the mapping table
and [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) the layering.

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
func (a *App) view(c *ui.Context) {
	fc := fui.New(c, fui.Light())
	fui.Title1(fc, "Settings")
	fui.Field(fc, "Name", func() ui.Element {
		return fui.Input(fc, &a.name, fui.InputProps{Placeholder: "Ada Lovelace"})
	}, fui.FieldProps{Required: true, Hint: "As it appears on your ID."})
	if fui.Button(fc, "Save", fui.ButtonProps{Appearance: fui.AppearancePrimary}).Clicked() {
		a.save()
	}
}
```

A whole app shell, with the Fluent window, app bar, navigation view and
pages, is one call more:

```go
fui.NewWindow(fui.WindowProps{
	Title: "Fluent window", Width: 1040, Height: 720, AutoCenter: true,
}, func(c *fui.Context) {
	fui.NavigationView(c, &nav, fui.NavigationViewProps{
		Title: "Fluent",
		Content: func(*fui.Context) {
			fui.Title2(c, "Overview")
			fui.Body1(c, "A page inside the navigation view.")
		},
	})
})
```

`go run ./examples/window` shows that shell running. `fui.Auto(c)` follows
the desktop's light or dark appearance.

## Theme

`fui.Light()` and `fui.Dark()` return the Fluent themes. A `Theme` holds
the semantic tokens every component reads: colors (`NeutralForeground1..4`,
`NeutralBackground1..6`, strokes, brand, status, overlays), radii, the
type ramp, and the toolkit theme set on the context.

## Components

146 exported builders. The reference's names drop the `Flu` prefix:
`FluNavigationView` is `NavigationView`, `FluInfoBar` is `InfoBar`. Where
the library already had a name, the reference name is a documented alias:
`TextBox` for `Input`, `ComboBox` for `Combobox`, `SpinBox` for
`SpinButton`, `MultilineTextBox` for `Textarea`.

| Family | Components |
| --- | --- |
| Actions | Button, FilledButton, TextButton, IconButton, ImageButton, CompoundButton, ToggleButton, LoadingButton, ProgressButton, DropDownButton, MenuButton, SplitButton |
| Input | Input, TextBox, Textarea, MultilineTextBox, PasswordBox, AutoSuggestBox, SearchBox, Field, ShortcutPicker, CopyableText |
| Choice | Checkbox, RadioButton, RadioButtons, RadioGroup, Switch, ToggleSwitch, Slider, RangeSlider, SpinBox, RatingControl, CalendarPicker |
| Selection | Select, ComboBox, Dropdown, Combobox, Tag, TagGroup, TagPicker, DatePicker, TimePicker, ColorPicker, SwatchColorPicker |
| Navigation | Tabs, Pivot, TabView, BreadcrumbBar, Link, Accordion, Toolbar, CommandBar, Nav, NavigationView |
| Menus | Menu, MenuBar, MenuSeparator, ItemDelegate, ContextMenu, MenuButton, SplitButton |
| Overlays | Dialog, ContentDialog, Drawer, Popover, Popup, Tooltip, Sheet, TeachingBubble, Coachmark, Toast, InfoBar, InfoBarStack |
| Display | Avatar, PresenceBadge, Persona, Facepile, Badge, CounterBadge, Card, Image, Icon, Frame, GroupBox, Expander, Acrylic, Shadow, Clip, FocusRectangle |
| Data | Table, TableView, List, GroupedList, Tree, TreeView, Skeleton, Shimmer, Pagination, Chart |
| Feedback | MessageBar, InfoBar, InfoBarStack, ProgressBar, ProgressRing, Spinner, Loader, RemoteLoader, StatusLayout |
| Layout | SplitLayout, StaggeredLayout, Carousel, FlipView, Timeline, Tour, ScrollBar, ScrollIndicator |
| Shell | Window, AppBar, NavigationView, Page, ContentPage, ScrollablePage, Router, WindowDialog, WindowResultLauncher |
| Utilities | EventBus, Event, Launcher, Hotkey, QRCode, Watermark, Captcha |

The full signatures are in [docs/COVERAGE.md](docs/COVERAGE.md), the
reference mapping in [docs/REFERENCE.md](docs/REFERENCE.md), and the gap to
Microsoft's own Fluent UI catalogs in
[docs/OFFICIAL-GAPS.md](docs/OFFICIAL-GAPS.md).

![Media page](docs/screenshots/light-media.png)

## Gallery

The gallery shows every family with its states, in both themes:

    go run ./examples/gallery

It is also the integration test. `go test ./examples/gallery` renders all
17 pages into frames and fails on a component that panics or draws
nothing.

![Shell page, dark theme](docs/screenshots/dark-shell.png)

## Tests

    go test ./...

156 tests run through `ui.NewTester`, which clicks, types and presses
keys in a window that never opens, then asserts what the user sees. The
acceptance table is checked by `TestReferencePortIsComplete`: no type of
the reference module is left planned, every implemented row names a
registered Go symbol, and [docs/REFERENCE.md](docs/REFERENCE.md) can be
regenerated with `go run ./cmd/reference-doc`.

## Fidelity and limits

Honest notes on what differs from the reference project:

- **Icons.** The reference draws about 1,000 glyphs from the
  FluentSystemIcons font. This port ships about 85 SVG icons, the set the
  components use. An app adds its own with `ui.ParseSVG` and `fui.Icon`.
- **Acrylic.** MyGo cannot sample the desktop behind an in-window panel,
  so `Acrylic` tints the Fluent acrylic color over the content. The
  window-level material is `mygo.Vibrancy`.
- **RangeSlider** draws with the toolkit's own slider, whose knobs are
  platform capsules. The filled track is brand colored, the knobs are
  not Fluent.
- **Chart** supports line, bar and pie with Fluent styling, not the full
  Chart.js option surface the reference passes through.
- **QRCode** encodes byte mode, error correction M, versions 1 to 10, at
  most 213 bytes.
- **WindowResultLauncher** uses the native file and folder pickers from
  `mygo.Dialog`, which are modal to the app window.
- **WindowDialog** and **`Window`** create real `mygo` windows, including
  a modal child dialog. They are exercised by `examples/window`, not by
  unit tests, which avoid opening windows.
- **NavigationView** scrolls its content, not a very long pane, and
  compact mode keeps expander children inline rather than in a flyout.
- **Text inputs** bring the toolkit's own text menu, so `TextBoxMenu` is
  documented as equivalent rather than a second component.
- **Pivot** exposes `Pivot` for a header plus content and `PivotItems`
  for the list form, since Go has no overloading.
- **Tour** dims the window but does not cut a hole around the target.
- `ColorPicker` with `Hue` reuses the toolkit's saturation, brightness,
  hue and hex picker, so it offers those controls rather than a
  hand-drawn copy of the reference's picker.

![Layout page](docs/screenshots/light-layout.png)

## Layout

| File | Contents |
| --- | --- |
| `theme.go`, `context.go` | Fluent tokens, light and dark palettes, `Context` |
| `text.go`, `icons.go` | The type ramp and the icon set |
| `button.go`, `input.go`, `fields_extra.go` | Buttons, fields, text field extras |
| `choice.go`, `selection.go`, `pickers.go`, `aliases.go` | Choice, list boxes, pickers, reference aliases |
| `surfaces.go`, `layout_extra.go`, `visual_extra.go` | Surfaces, layout, paging, tabs |
| `navigation.go`, `menu_extra.go`, `overlay.go`, `dialog_extra.go`, `popup.go` | Navigation, menus, dialogs, overlays |
| `display.go`, `model.go`, `tableview.go`, `treeview.go` | People, data models and views |
| `chart.go`, `qrcode.go`, `watermark.go`, `captcha.go` | Drawing and codes |
| `feedback.go`, `info_extra.go`, `toast.go` | Bars, progress, toasts |
| `window.go`, `appbar.go`, `navigationview.go`, `page.go`, `router.go` | The window shell |
| `eventbus.go` (in `model.go`), `platform_extra.go` | Events, launchers, hotkeys |
| `examples/gallery`, `examples/window` | The demos and their tests |
| `docs/` | Architecture, patterns, coverage, reference |
