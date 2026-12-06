# Building components

This package is the Fluent 2 design system for MyGo's native UI toolkit.
Every component is a function of a `*Context` and the state it edits, and
returns a `ui.Element` the caller can lay out and style further.

## Commands

    go build ./...
    go test .            # renders views in memory, no window

The package depends on the released MyGo toolkit (`go.mod`). To work on
both at once, add a `go.work` with `go work use . ../mygo`; it is
git-ignored. Commit released versions only: `TestGoModUsesReleasedModules`
fails on a filesystem `replace` or a pinned commit.

To ask whether a MyGo API is released, run
`go list -m -versions github.com/egoist/mygo`, or
`git ls-remote --tags origin` read with `--sort=v:refname`. Do not use
`git tag | tail`; tags sort lexically, so the tail is `v0.9.2` while
`v0.10.0` and `v0.11.1` sort above it and stay unseen.

## Theme

`Context` carries `Theme *Theme`, which every component reads. A theme has

- `C`, the semantic colors, as `Colors`. Use these only. Never a raw
  color, except transparent.
- `R`, the radii `Small` (2), `Medium` (4), `Large` (6), `XLarge` (8),
  `Circular`.
- `T`, the type ramp. Apply one step with `t.T.Body1.Apply(e)`.
- `UI`, the toolkit's own theme, already set on the context.

`t.Shadow(element, depth)` casts a Fluent elevation shadow, where depth is
`2`, `4`, `8`, `16`, `28` or `64`.

## Shapes and metrics

Fluent 2, medium size. Match these unless a component says otherwise.

| Part | Value |
| --- | --- |
| Control height | 32, small 24, large 40 |
| Control radius | `t.R.Medium` |
| Control padding | `0 12`, small `0 8` |
| Control text | `Body1` at 14, buttons `Body1Strong` |
| Gap inside a control | 6 |
| Field label to control | 4 |
| Gap between buttons | 8 |
| Section gap | 16 or 20, page padding 20 |
| Popover radius | `t.R.Large`, padding 4, shadow 16, `NeutralBackground1`, `NeutralStroke2` |
| Card radius | `t.R.XLarge`, padding 12 to 16, shadow 4 |
| Focus | The toolkit draws the focus ring. Do not add one |

State colors, from the theme:

- Rest: `NeutralBackground1` face, `NeutralStroke1` border,
  `NeutralForeground1` text.
- Hover: `NeutralBackground3` face, `NeutralStrokeAccessib` border.
- Pressed: `NeutralBackground5` face.
- Focus: `BrandStroke1` border, with a 2 DIP bottom border for inputs.
- Selected or checked: `CompoundBackground` with `BrandText`.
- Disabled: `NeutralBackground2` or `NeutralBackground3` face,
  `NeutralStrokeDisabled` border, `NeutralForegroundDisabled` text.
- Danger: `DangerForeground`, `DangerBorder`, `DangerBackground`.

Read `element.Hovered()` and `element.Pressed()` once, at build time,
then style. The toolkit rebuilds the view as the pointer moves.

## API shape

- Components take the `*Context` first, then state pointers, then visible
  text, then a variadic props struct.
- Props structs are optional. The zero value must be a sensible, complete
  control.
- State a component edits goes in a pointer the caller owns, as
  `*bool`, `*string`, `*float64`, `*[]string` or `*time.Time`.
- A component that reports a one-shot action does it through `Clicked()`
  on the returned element, as the toolkit's own widgets do.
- Doc comments on every exported identifier, one short sentence, saying
  what it is and what its zero value means.

```go
// CheckboxProps change how a check box looks. The zero value is enabled.
type CheckboxProps struct{ Disabled bool }

// Checkbox creates a check box toggling checked.
func Checkbox(c *Context, checked *bool, label string, p ...CheckboxProps) ui.Element
```

Use the toolkit's bases for behavior, and style them. Do not reimplement
focus, keyboard handling or accessibility. The bases are
`ui.ButtonBase`, `ui.CheckboxBase`, `ui.SwitchBase`, `ui.RadioBase`,
`ui.SliderBase`, `ui.TabsBase`, `ui.SelectBase`, `ui.ComboboxBase`,
`ui.CollapsibleBase`, `ui.AccordionBase`, `ui.TreeBase`, `ui.MenuBase`,
`ui.PopoverBase`, `ui.DialogBase`, `ui.TooltipBase`, `ui.TextInputBase`,
`ui.TextAreaBase`. Read the matching page under
`../mygo/docs/ui/` before using one. `../mygo/ui/api_gen.go` documents
every method of `ui.Element`.

Inside a parent build its children in `Children(func(){...})`. Elements
attach to the parent that is open when they are created.

## Accessibility

Every control keeps its accessible name and state, which the bases
provide. A control that draws its own box around a base must not hide
it, and a click target may not be the only way to reach it. Icon-only
controls take a name. Decorative icons are hidden by `ui.Icon` already.

## Tests

Each component gets a behavior test in its group's test file, through
`ui.NewTester`. Assert what the user sees, not internals.

```go
func TestSwitchToggles(t *testing.T) {
	on := false
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		Switch(fc, &on, "Wi-Fi")
	}, 320, 120)
	if err := tt.Click("Wi-Fi"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(10 * time.Millisecond)
	if !on || !tt.HasText("On") {
		t.Fatalf("switch stayed off, texts %v", tt.Texts())
	}
}
```

`harness_test.go` has `renderPNG(t, view, w, h, path)` for looking at a
frame, and tests run without a display.

## Icons

Use the set in `icons.go`. A wider set, drawn by the model in the
component's own design language, is bought with `strokeIcon`:

```go
var history = strokeIcon(`<path d="M3 10h3l2-4 4 8 2-4h3"/>`)
```

Keep an icon you add in your group's file, with a unique name.

## What not to change

Shared files belong to the library's foundation. Do not edit them:
`theme.go`, `context.go`, `text.go`, `button.go`, `input.go`, `icons.go`,
`go.mod`, `go.sum`, `harness_test.go`, `docs/`, `examples/`. Add your
group's components in your own file, and your tests in your own test
file.
