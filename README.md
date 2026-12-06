# Fluent UI for MyGo

A Fluent 2 design system for
[MyGo](https://github.com/egoist/mygo)'s native UI toolkit. It covers the
PySide6-FluentUI-QML set, Microsoft's Fluent UI React v9 catalog, the v8
components that have no v9 counterpart, Fluent UI Web Components and the
WinUI controls named in [docs/OFFICIAL-GAPS.md](docs/OFFICIAL-GAPS.md).
Every component is drawn by MyGo on the GPU, with no webview, no
JavaScript and no dependencies beyond MyGo itself. A port of the WinUI 3
Gallery in `examples/winui-gallery` puts the whole set beside Microsoft's
own catalog for comparison.

181 exported builders, 229 behavior tests. The registered component set is
in [docs/REFERENCE.md](docs/REFERENCE.md), the layering in
[docs/ARCHITECTURE.md](docs/ARCHITECTURE.md).

![The gallery, light theme](docs/screenshots/light-overview.png)

## Setup

    go get github.com/egoist/mygo@v0.11.1

The toolkit is a normal module dependency, so `go build` and `go test`
work in a fresh clone with no checkout beside it. Go 1.27.3 or newer.

Working on MyGo and Fluent UI together? Add a `go.work` beside the two
checkouts (`go work use . ../mygo`) and the local source wins; `go.work`
is git-ignored here.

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

The exported builders, grouped by family below. A few types carry a
second name as a thin alias with a doc comment: `TextBox` for `Input`,
`ComboBox` for `Combobox`, `SpinBox` for `SpinButton`,
`MultilineTextBox` for `Textarea`.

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
| Official v9 | Alert, InfoButton, Overflow, AvatarGroup, RatingDisplay, InteractionTag, DataGrid, ColorArea, ColorSlider, AlphaSlider, NavDrawer, ListItem |
| Legacy v8 | ActivityItem, Announced, Autofill, ButtonGrid, DocumentCard, PeoplePicker, HoverCard, Keytips, MarqueeSelection, OverflowSet, ResizeGroup, ResponsiveMode, Sticky, ThemeGenerator, WeeklyDayPicker, ShimmeredDetailsList |
| Windows & web | AnchorButton, PipsPager, AnimatedIcon, SelectorBar, RepeatButton, ToggleSplitButton, GridView, SwipeControl, AnimatedVisualPlayer |

The full signatures are in [docs/COVERAGE.md](docs/COVERAGE.md), the type
inventory in [docs/REFERENCE.md](docs/REFERENCE.md), and the coverage of
Microsoft's own Fluent UI catalogs in
[docs/OFFICIAL-GAPS.md](docs/OFFICIAL-GAPS.md).

Components of the official catalogs live on their category pages, as the
rest do. There is no page per source framework.

![Buttons, including the official additions](docs/screenshots/light-buttons.png)

![Data components](docs/screenshots/light-data.png)

![Feedback components](docs/screenshots/light-feedback.png)

![Media page](docs/screenshots/light-media.png)

## Gallery

The gallery shows every family with its states, in both themes:

    go run ./examples/gallery

It is also the integration test. `go test ./examples/gallery` renders all
17 pages into frames and fails on a component that panics or draws
nothing. `TestOfficialCatalogIsVisible` checks every component of the
official catalogs shows its name on its category page, through
`officialByPage`.

![Shell page, dark theme](docs/screenshots/dark-shell.png)

## WinUI 3 Gallery in Go

`examples/winui-gallery` mirrors Microsoft's WinUI 3 Gallery: the same 127
pages in 19 groups, a status for each, and a working demo where the port
has the control. It is the side by side comparison for coverage, look and
performance.

    go run ./examples/winui-gallery

| Status | Pages |
| --- | --- |
| Supported | 44 |
| Equivalent | 51 |
| Guidance | 22 |
| Not available | 10 |

Measured on this machine at 1240 by 840, with the full navigation rebuilt
every frame: mean page render 3.0 ms, all 127 pages in 382 ms, binary 17 MB,
resident memory 116 MB. The WinUI figures are not claimed, because WinUI 3
Gallery runs only on Windows. The harness is reproducible with
`FUI_PERF=1 go test ./examples/winui-gallery -run TestRenderTimings -v`.

![WinUI 3 Gallery overview](docs/screenshots/winui-overview.png)

![The Button page](docs/screenshots/winui-button.png)

The page table, mapping notes, performance method and the ten pages with
no counterpart are in [docs/WINUI-GALLERY.md](docs/WINUI-GALLERY.md).

## Tests

    go test ./...

The suite runs through `ui.NewTester`, which clicks, types and presses
keys in a window that never opens, then asserts what the user sees. The
reference table and the official catalog table are checked against the
code as well: a type that is unmapped, a mapped symbol that is not
registered, or an official component still unbuilt fails the suite.
[docs/REFERENCE.md](docs/REFERENCE.md) is regenerated with
`go run ./cmd/reference-doc`.

## Limits and choices

Notes on the limits and the deliberate choices behind them:

- **Icons.** About 60 SVG icons, the set the components use, drawn by the
  library rather than a 1,000-glyph icon font. An app adds its own with
  `ui.ParseSVG` and `fui.Icon`.
- **Official catalog parts.** The official port keeps a few smaller
  contracts. `AnimatedVisualPlayer` plays supplied frames and does not
  parse Lottie, `PeoplePicker` searches the slice it is given, `Keytips`
  anchors badges rather than routing keys globally, and `DataGrid` is the
  table view under the v9 name. The full list is in
  [docs/OFFICIAL-GAPS.md](docs/OFFICIAL-GAPS.md#reduced-implementations).
- **Acrylic.** MyGo cannot sample the desktop behind an in-window panel,
  so `Acrylic` tints the Fluent acrylic color over the content. The
  window-level material is `mygo.Vibrancy`.
- **RangeSlider** draws with the toolkit's own slider, whose knobs are
  platform capsules. The filled track is brand colored, the knobs are
  not Fluent.
- **Chart** supports line, bar and pie with Fluent styling, not a full
  Chart.js-style option surface.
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
  documented as an equivalent name rather than a second component.
- **Pivot** exposes `Pivot` for a header plus content and `PivotItems`
  for the list form, since Go has no overloading.
- **Tour** dims the window but does not cut a hole around the target.
- **ColorPicker** with `Hue` reuses the toolkit's saturation, brightness,
  hue and hex picker rather than a hand-drawn one.

![Layout page](docs/screenshots/light-layout.png)

## Layout

| File | Contents |
| --- | --- |
| `theme.go`, `context.go` | Fluent tokens, light and dark palettes, `Context` |
| `text.go`, `icons.go` | The type ramp and the icon set |
| `button.go`, `input.go`, `fields_extra.go` | Buttons, fields, text field extras |
| `choice.go`, `selection.go`, `pickers.go`, `aliases.go` | Choice, list boxes, pickers, alternate names |
| `surfaces.go`, `layout_extra.go`, `visual_extra.go` | Surfaces, layout, paging, tabs |
| `navigation.go`, `menu_extra.go`, `overlay.go`, `dialog_extra.go`, `popup.go` | Navigation, menus, dialogs, overlays |
| `display.go`, `model.go`, `tableview.go`, `treeview.go` | People, data models and views |
| `chart.go`, `qrcode.go`, `watermark.go`, `captcha.go` | Drawing and codes |
| `feedback.go`, `info_extra.go`, `toast.go` | Bars, progress, events, toasts |
| `window.go`, `appbar.go`, `navigationview.go`, `page.go`, `calendar_extra.go`, `router.go`, `shell_model.go` | The window shell and its pages |
| `platform_extra.go`, `registry.go`, `reference.go`, `official.go` | Launchers, hotkeys, and the type tables |
| `examples/gallery`, `examples/window` | The demos and their tests |
| `examples/winui-gallery`, `cmd/winui-catalog` | The WinUI 3 Gallery port and its page generator |
| `docs/` | Architecture, patterns, coverage, inventory, gaps |
