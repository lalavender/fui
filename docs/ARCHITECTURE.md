# Architecture

The library is one Go package, `fui`, that brings the
[PySide6-FluentUI-QML](https://github.com/zhuzichu520/PySide6-FluentUI-QML)
component set to MyGo's native `ui` toolkit. One import gives an app the
whole Fluent surface, as the QML module does.

## Layers

Files are grouped in layers. An arrow means the layer on the right may
use the one on the left, never the other way around.

```
tokens          theme.go, context.go
primitives      text.go, icons.go, surfaces.go, frame.go
controls        button.go, input.go, choice.go, selection.go, pickers.go,
                navigation.go, overlay.go, toast.go, menu.go, text_fields.go
data            model.go, tableview.go, treeview.go, chart.go, qrcode.go
shell           window.go, appbar.go, navigationview.go, page.go, router.go
app helpers     eventbus.go, hotkey.go, launcher.go, watermark.go, captcha.go
examples        examples/gallery
```

Rules:

- Tokens and primitives know nothing about controls. A control may use
  primitives and other controls.
- `shell` composes controls and data. It never reaches into unexported
  control helpers; if it needs one, that helper moves down a layer.
- App helpers are leaves. Nothing in the library imports them.
- The gallery imports everything. It is the only place allowed to.

The layer check is a review rule, not a build rule. Go closes import
cycles at the package level, and there is one package, so the layering is
kept by keeping files single-purpose and by the review checklist in
[docs/PATTERNS.md](PATTERNS.md).

## Why one package

Two shapes were considered.

| Shape | Pros | Cons |
| --- | --- | --- |
| One package | Matches the reference module namespace; `Theme` and `Context` shared everywhere; shell and controls compose without cycles; one import for users | Large package, layering by convention |
| `fui` + `fui/shell` + `fui/data` | Compiler-enforced boundaries | `Theme` must move to a base package, which breaks every existing signature; users need three imports; cross-layer helpers create cycles |

The deciding constraint is `Theme`. It is the value every builder reads,
and the reference ships one namespace. Splitting it would be a breaking
rename with no user-visible payoff. One package, documented layers.

## Public shape

- Every builder is `func Name(c *Context, ...) ui.Element`.
- Variants are props structs passed as one optional variadic argument.
  The zero value is a complete control.
- Editable state is a pointer the caller owns: `*bool`, `*string`,
  `*int`, `*float64`, `*time.Time`, `*[]string`, `*TableModel`.
- One-shot actions are reported through `Clicked()` or an `OnX` callback
  in props. Nothing hides an event in a package global.
- The reference name maps to a Go name with the `Flu` prefix dropped:
  `FluInfoBar` becomes `InfoBar`, `FluNavigationView` becomes
  `NavigationView`. Where the library already had a name for the same
  control (`FluTextBox` and `Input`), the reference name is a thin alias
  with a doc comment.

## Data shapes

These are the structures the stateful components share.

### Navigation

`NavigationView` takes a tree of pane nodes, the way the reference does.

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
the display mode. The URL is the route the app's router shows. This is a
tree, because a sidebar is one, and because the reference's model is one.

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

The reference's `FluWindow` is a frameless window with its own app bar,
navigation view, info bar stack and loading state. MyGo gives the pieces:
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
`ui.Router` with the reference's route and window registration.

## Icons

The reference draws icons from the FluentSystemIcons font by glyph name.
MyGo draws SVG, and embedding a glyph font would add a text-shaping path
and a license file for 1,000 glyphs the components use a few dozen of.

The library keeps an SVG registry in `icons.go`, named the way the
reference names its icons where the glyph exists (`Add`, `Settings`,
`ChevronDown`). `Icon(c, svg)` draws one. An app with its own set parses
it with `ui.ParseSVG` and uses it like any other `*ui.SVG`. This ships
about 80 icons, not 1,000. Components only use the set.

## Acceptance

`docs/reference-types.txt` is the 95 types the reference module registers
in its `qmldir`. `reference.go` maps each one to the Go symbol that
implements it, or to the toolkit facility that provides it, with a
status:

- `implemented`, the Go symbol exists and draws.
- `equivalent`, the toolkit itself provides it, and the note names what.
- `internal`, the reference type is a building block; the note names the
  Go primitive that replaced it.

`TestReferenceCoverage` reads both files and fails when a reference type
is missing from the table, when a mapped Go symbol is not in the
component registry, or when a row lacks a note for a non-implemented
status. That test is the acceptance predicate for the whole port.

## Verification

Each wave of work lands as its own commits and keeps the tree green:

1. `go build ./...`, `go vet ./...`, `gofmt -l .`.
2. `go test ./...`, behavior tests through `ui.NewTester`.
3. The gallery page for the family renders in a tester frame.
4. The acceptance table row flips to `implemented` only when its symbol
   is registered and its rendering test exists or the gallery page
   exercises it.

The gallery gets one page per reference family, mirroring
`doc/preview` in the reference repository, so a reviewer can compare the
two side by side.

## Open decisions

- Full-color `FluColorPicker` parity. The reference has a hue,
  saturation, value and opacity picker. The current `ColorPicker` is a
  swatch grid. The parity component is planned as `ColorPickerProps`
  growing a hue picker rather than a second component.
- `FluChart` parity. The reference supports line, bar and pie through
  Chart.js options. This port supports the same three kinds and Fluent
  styling, not the full Chart.js option surface.
- `FluWindowResultLauncher` maps to `mygo.Dialog` file and folder
  pickers, which are native and modal to the app window. Its promise-like
  result is a callback in Go.
