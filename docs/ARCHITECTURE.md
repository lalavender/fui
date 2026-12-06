# Architecture

The library is one Go package, `fui`, that brings the Fluent 2 component
set to MyGo's native `ui` toolkit. One import gives an app the whole
Fluent surface.

## Layers

Files are grouped in layers. An arrow means the layer on the right may
use the one on the left, never the other way around.

```
tokens          theme.go, context.go
primitives      text.go, icons.go, surfaces.go
controls        button.go, input.go, choice.go, selection.go, pickers.go,
                fields_extra.go, menu_extra.go, navigation.go, overlay.go,
                dialog_extra.go, popup.go, toast.go, display.go, feedback.go,
                info_extra.go, layout_extra.go, visual_extra.go,
                calendar_extra.go, aliases.go
data            model.go, tableview.go, treeview.go, chart.go, qrcode.go
shell           window.go, appbar.go, navigationview.go, page.go, router.go,
                shell_model.go
app helpers     platform_extra.go, watermark.go, captcha.go
bookkeeping     registry.go, reference.go, official.go
examples        examples/gallery
```

Rules:

- Tokens and primitives know nothing about controls. A control may use
  primitives and other controls.
- `shell` composes controls and data. It never reaches into unexported
  control helpers; if it needs one, that helper moves down a layer.
- App helpers are leaves. Nothing in the library imports them.
- Bookkeeping files are data: name tables and the registry, no drawing.
- The gallery imports everything. It is the only place allowed to.

The layer check is a review rule, not a build rule. Go closes import
cycles at the package level, and there is one package, so the layering is
kept by keeping files single-purpose and by the review checklist in
[docs/PATTERNS.md](PATTERNS.md).

## Why one package

Two shapes were considered.

| Shape | Pros | Cons |
| --- | --- | --- |
| One package | `Theme` and `Context` shared everywhere; shell and controls compose without cycles; one import for users | Large package, layering by convention |
| `fui` + `fui/shell` + `fui/data` | Compiler-enforced boundaries | `Theme` must move to a base package, which breaks every existing signature; users need three imports; cross-layer helpers create cycles |

The deciding constraint is `Theme`. It is the value every builder reads.
Splitting it would be a breaking rename with no user-visible payoff. One
package, documented layers.

## Public shape

- Every builder is `func Name(c *Context, ...) ui.Element`.
- Variants are props structs passed as one optional variadic argument.
  The zero value is a complete control.
- Editable state is a pointer the caller owns: `*bool`, `*string`,
  `*int`, `*float64`, `*time.Time`, `*[]string`, `*TableModel`.
- One-shot actions are reported through `Clicked()` or an `OnX` callback
  in props. Nothing hides an event in a package global.
- Names are Fluent vocabulary. Where a control is known by two names, the
  second is a thin alias with a doc comment: `TextBox` for `Input`,
  `ComboBox` for `Combobox`, `SpinBox` for `SpinButton`.

## Data shapes

These are the structures the stateful components share.

### Navigation

`NavigationView` takes a tree of pane nodes.

```go
type PaneNode interface{ paneNode() }

type PaneItem struct {          // a leaf that chooses a page
	Key, Title, URL string
	Icon            *ui.SVG
	Badge           int
	Disabled        bool
}
type PaneItemExpander struct {  // a group of nodes
	Key, Title string
	Icon       *ui.SVG
	Expanded   *bool
	Children   []PaneNode
}
type PaneItemHeader struct{ Key, Title string }
type PaneItemSeparator struct{ Space float32 }
type PaneItemEmpty struct{}
```

The pane's state is the nodes plus `*selectedKey`, `*expanded` flags, and
the display mode. The URL is the route the app's router shows. A sidebar
is a tree, so the model is one.

### Tables and trees

```go
type TableColumn struct{ Header string; Width float32 }
type TableModel struct {
	Columns []TableColumn
	Rows    [][]string
	// Cell renders a cell itself, for a cell that is not plain text.
	Cell    func(row, col int) ui.Element
}
type TreeModel struct{ Roots []*TreeModelNode }
type TreeModelNode struct {
	Label string
	Icon  *ui.SVG
	Open  bool
	Children []*TreeModelNode
}
```

A table view owns selection, filtering and sort state. Sorting writes the
model in place through `TableModel.SortBy`, so two views that share one
model sort it together; give each its own model when they must differ.

### Charts

```go
type ChartKind int // ChartLine, ChartBar, ChartPie
type ChartSeries struct{ Name string; Values []float64 }
type ChartData struct{ Labels []string; Series []ChartSeries }
```

Drawing happens in one `Draw` callback per chart, on `ui.Painter`, so a
chart is one element and animates by rebuilding the data.

## Window and shell

The Fluent window is frameless, with its own app bar, navigation view,
info bar stack and loading state. MyGo gives the pieces:
`mygo.WindowOptions{Frameless: true, TitleBarStyle: ...}`, a view that
draws the bar, `c.TitleBar()` for the room system buttons take, and
`DragWindow` for dragging.

`fui.NewWindow` wraps those options, creates the window, and mounts a
`WindowShell` view:

```
Window
├── AppBar          title, icon, theme toggle, min/max/close, drag
├── NavigationView  PaneNode tree, selection, compact mode
│   └── content     the page for the chosen URL (router or builder)
├── InfoBarStack    transient bars, bottom right of the content
└── Loader          covers the content while loading
```

On macOS the bar leaves room for the system traffic lights through
`c.TitleBar()`, and its own minimize, maximize and close buttons are
hidden. On other platforms it draws them. This is the one place the
library branches on the platform, and it branches on what
`c.TitleBar()` reports rather than on `runtime.GOOS` where it can.

`WindowDialog` opens a child window with the same look. `Router` wraps
`ui.Router` with route and window registration.

## Icons

MyGo draws SVG, so the library keeps an SVG registry in `icons.go`. A
glyph font would add a text-shaping path and a license file for about
1,000 glyphs, of which the components use a few dozen. Icons are named
after the Fluent icon they depict (`Add`, `Settings`, `ChevronDown`).
`Icon(c, svg)` draws one. An app with its own set parses it with
`ui.ParseSVG` and uses it like any other `*ui.SVG`. This ships about 60
icons, not 1,000; the components only use the set.

## Component table

`docs/reference-types.txt` lists the 95 type names the component table
covers. `reference.go` maps each one to the Go symbol that implements it,
or to the toolkit facility that provides it, with a status:

- `implemented`, the Go symbol exists and draws.
- `equivalent`, the toolkit itself provides it, and the note names what.
- `internal`, the type is a building block; the note names the Go
  primitive that replaced it.

`docs/REFERENCE.md` is the inventory an app reads: every component the
registry holds, with the note its table row carries.
`go run ./cmd/reference-doc` writes it, and `TestComponentTableMatchesDoc`
fails when the file and the registry disagree.

`TestReferenceTableCoversEveryType` reads both files and fails when a
listed type is missing from the table, when a mapped Go symbol is not in
the component registry, or when a row lacks a note for a non-implemented
status. That test is the acceptance predicate for the whole surface.

## Verification

Each wave of work lands as its own commits and keeps the tree green:

1. `go build ./...`, `go vet ./...`, `gofmt -l .`.
2. `go test ./...`, behavior tests through `ui.NewTester`.
3. The gallery page for the family renders in a tester frame.
4. The component table row flips to `implemented` only when its symbol
   is registered and its rendering test exists or the gallery page
   exercises it.

The gallery gets one page per component family, so a reviewer can compare
the pages side by side.

## Open decisions

- **A full color picker.** `ColorPicker` is a swatch grid.
  `ColorPickerProps.Hue` adds a hue, saturation, value and opacity picker
  through the toolkit's own picker, kept as one component rather than
  two.
- **Chart.** Line, bar and pie with Fluent styling; the full Chart.js
  option surface is not exposed.
- **WindowResultLauncher.** Maps to `mygo.Dialog` file and folder
  pickers, which are native and modal to the app window. Its result is a
  callback in Go.
