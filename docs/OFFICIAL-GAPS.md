# Official catalog coverage

The library now implements every component the official Fluent UI
catalogs list that was missing from the first port. `official.go` is the
acceptance table, `TestOfficialCatalogIsComplete` requires every row to be
done, `TestOfficialSymbolsExist` requires each Go symbol to be registered,
and `TestOfficialCatalogIsVisible` renders the three gallery pages and
checks every component shows its name.

Sources, read on 2026-12-06:

- Fluent UI React v9 component packages:
  [react-components package.json](https://github.com/microsoft/fluentui/blob/master/packages/react-components/react-components/package.json).
- Fluent UI React v9 documentation: <https://react.fluentui.dev/>.
- Fluent UI React v8 module exports:
  [packages/react/src/index.ts](https://github.com/microsoft/fluentui/blob/master/packages/react/src/index.ts).
- Fluent UI Web Components exports:
  [packages/web-components/src/index.ts](https://github.com/microsoft/fluentui/blob/master/packages/web-components/src/index.ts).
- Fluent 2 design system component gallery:
  <https://fluent2.microsoft.design/components/web/react>.
- WinUI and Windows control guidance:
  <https://learn.microsoft.com/en-us/windows/apps/develop/ui/controls/>.

## Fluent UI React v9

The 49 component packages have Go counterparts. These twelve were added
after the gap report, all with behavior tests and a gallery demo.

| Component | Go |
| --- | --- |
| Alert | `Alert` |
| InfoButton | `InfoButton` |
| Overflow | `Overflow` |
| AvatarGroup | `AvatarGroup` |
| RatingDisplay | `RatingDisplay` |
| InteractionTag | `InteractionTag` |
| DataGrid | `DataGrid`, a documented view over `TableView` |
| ColorArea | `ColorArea` |
| ColorSlider | `ColorSlider` |
| AlphaSlider | `AlphaSlider` |
| NavDrawer | `NavDrawer`, the pane without a content area |
| ListItem | `ListItem`, the composable row of a list |

The v9 compound components (Dialog, Menu, Toast, Table, Card, Teaching
Popover, Tag Picker) stay props and body functions in Go rather than
separate types, as the first port decided. Provider, Portal and
Virtualizer remain toolkit facilities, and `List` and `Nav` keep the
richer Go APIs noted in the port.

## Fluent UI React v8

These sixteen v8-only components were added.

| Component | Go |
| --- | --- |
| ActivityItem | `ActivityItem` |
| Announced | `Announced`, a live region that announces changed text |
| Autofill | `Autofill`, an alias of `AutoSuggestBox` |
| ButtonGrid | `ButtonGrid` |
| DocumentCard | `DocumentCard` |
| PeoplePicker | `PeoplePicker`, fed by a directory slice |
| HoverCard | `HoverCard` |
| Keytips | `Keytips` |
| MarqueeSelection | `MarqueeSelection` |
| OverflowSet | `OverflowSet`, over `Overflow` |
| ResizeGroup | `ResizeGroup` |
| ResponsiveMode | `ResponsiveMode` and `Breakpoint` |
| Sticky | `Sticky` |
| ThemeGenerator | `GenerateTheme` |
| WeeklyDayPicker | `WeeklyDayPicker` |
| ShimmeredDetailsList | `ShimmeredDetailsList` |

v8 components provided by the toolkit or the Fluent 2 surface stay as
they were: Callout and Popup through `Popover`, Modal through `Dialog`,
Panel through `Drawer`, Pivot through `Tabs`, ChoiceGroup through
`RadioGroup`, Layer through `ui.Overlay`, FocusZone through the toolkit
focus, Stack through `ui.Row` and `ui.Column`, ScrollablePane through
`ui.Scroll`.

## Fluent UI Web Components

The web components set was covered except two, both now present.

| Component | Go |
| --- | --- |
| AnchorButton | `AnchorButton`, a button-styled link |
| RatingDisplay | `RatingDisplay` |

## WinUI and the Windows controls

Eight controls were added for Windows-native parity.

| Control | Go |
| --- | --- |
| PipsPager | `PipsPager` |
| AnimatedIcon | `AnimatedIcon` |
| SelectorBar | `SelectorBar` |
| RepeatButton | `RepeatButton` |
| ToggleSplitButton | `ToggleSplitButton` |
| GridView | `GridView` |
| SwipeControl | `SwipeControl` |
| AnimatedVisualPlayer | `AnimatedVisualPlayer` with `PlayAnimatedVisual` |

AnimatedVisualPlayer plays supplied raster frames and does not parse
Lottie. The animation is the caller's frames, played at the configured
rate.

## Reduced implementations

Every component here is real and visible, but a few keep a smaller
contract than the framework they come from.

- `DataGrid` is `TableView` under the v9 name. Sorting, filtering,
  selection and cell editing are the table view's.
- `NavDrawer` draws the navigation pane alone. The page beside it is the
  caller's.
- `PeoplePicker` searches the `directory` slice it is given. There is no
  directory service.
- `Keytips` draws badges anchored to real elements while active. It is not
  a global keyboard router.
- `MarqueeSelection` selects on a drag rectangle inside its own host. It
  does not add Ctrl-toggle.
- `ResizeGroup` and `ResponsiveMode` read the window width, not their own
  measured width, which the toolkit does not report while building.
- `ThemeGenerator` is `GenerateTheme`, a function deriving a light theme
  from a brand color. It is not the v8 design tool with its own UI.
- `AnimatedIcon` swaps and turns icons on hover and press. It does not
  follow an animated glyph state machine.
- `AnimatedVisualPlayer` plays frames. It does not parse Lottie.
- `SwipeControl` settles at the halfway point of a drag. It has no throw
  projection.
- `RepeatButton` repeats on the clock the toolkit gives the view, not on a
  background timer.

## What is left

Nothing from the official gap list is missing. What remains outside the
library is the rest of the Fluent design service: a full icon font, the
Lottie runtime, and the v9 compound component APIs as separate types.
Those are deliberate scope decisions, documented in the sections above.
