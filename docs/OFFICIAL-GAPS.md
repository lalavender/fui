# Missing from the official Fluent UI catalogs

The library was built to the PySide6-FluentUI-QML component set
([REFERENCE.md](REFERENCE.md)). This page compares it with Microsoft's own
Fluent UI catalogs, which are larger.

Sources, read on 2026-12-06:

- Fluent UI React v9 component packages:
  [react-components package.json](https://github.com/microsoft/fluentui/blob/master/packages/react-components/react-components/package.json).
  49 component packages, plus 11 infrastructure packages.
- Fluent UI React v9 documentation: <https://react.fluentui.dev/>.
- Fluent UI React v8 module exports:
  [packages/react/src/index.ts](https://github.com/microsoft/fluentui/blob/master/packages/react/src/index.ts).
- Fluent UI Web Components exports:
  [packages/web-components/src/index.ts](https://github.com/microsoft/fluentui/blob/master/packages/web-components/src/index.ts).
- Fluent 2 design system component gallery:
  <https://fluent2.microsoft.design/components/web/react>.
- WinUI and Windows control guidance:
  <https://learn.microsoft.com/en-us/windows/apps/develop/ui/controls/>.

"Missing" means no Go API at all. Where a component exists with a
different shape, the table says "partial" and names the Go component.
Subcomponents of a Fluent compound component (Dialog actions, Menu parts,
Toast parts) are deliberately props and body functions here, not separate
types, so they are not counted as missing.

## Fluent UI React v9

49 component packages. Three are missing outright and seven are partial.

| v9 component | State | Go today | Gap |
| --- | --- | --- | --- |
| Alert | missing | `InfoBar`, `MessageBar` | v9's inline alert with intent and actions; nearest bars are window-level and page-level |
| InfoButton | missing | `IconButton`, `InfoLabel`, `Tooltip` | a round info button opening its own popover |
| List, ListItem | partial | `List` | the Go List is a mailbox list; v9's is an accessible ordered list with virtualization |
| Nav, NavDrawer, NavItem, NavCategory | partial | `Nav`, `NavigationView` | v9's drawer, compact and category APIs are not exposed |
| AvatarGroup | partial | `Facepile` | overlapping avatars and a count, without the group popover |
| RatingDisplay | partial | `Rating` with `ReadOnly` | a display-only rating is a prop, not a component |
| InteractionTag | partial | `Tag` with `Dismissible` | no primary-action variant of a tag |
| DataGrid | partial | `Table`, `TableView` | table features without the v9 DataGrid composition |
| ColorPicker parts | partial | `ColorPicker` with `Hue` | one picker; v9's ColorArea, ColorSlider and AlphaSlider are not separate |
| Overflow | missing | none | the menu that collects what a toolbar cannot show |
| Provider, Portal, Virtualizer | equivalent | `Context`, `ui.Overlay`, `ui.List` | toolkit facilities, not Fluent components |

Everything else in the 49 has a Go counterpart: Accordion, Avatar, Badge,
Breadcrumb, Button and its variants, Card, Carousel, Checkbox, Combobox,
Dialog, Divider, Drawer, Field, Image, InfoLabel, Input, Label, Link,
Menu, MessageBar, Persona, Popover, ProgressBar, RadioGroup, Rating,
SearchBox, Select, Skeleton, Slider, SpinButton, Spinner, SwatchPicker,
Switch, Table, TabList, TagPicker, Tags, TeachingPopover, Text, Textarea,
Toast, Toolbar, Tooltip, Tree.

## Fluent 2 design catalog

The design system's component gallery at
<https://fluent2.microsoft.design/components/web/react> listed 37
components when fetched. Every one has a Go counterpart by name:
Accordion, Avatar, Badge, Breadcrumb, Button, Card, Carousel, Checkbox,
Combobox, Dialog, Divider, Drawer, Field, Image, Input, Label, Link,
List, Menu, Nav, Persona, Popover, Rating, Searchbox, Select, Skeleton,
Slider, Spinner, Switch, Tablist, Tag, Text, Textarea, Toast, Toolbar,
Tooltip, Tree. List and Nav carry the API differences noted in the v9
table; the rest are the same component with the same name.

## Fluent UI React v8

The v8 package exports 85 component modules. Most map to a Fluent 2
counterpart here. These v8-only components have no Go counterpart.

| v8 component | Gap |
| --- | --- |
| ActivityItem | a feed row with an actor, icon and timestamp |
| Announced | a live-region wrapper; `ui.Context.Announce` does the work without a component |
| Autofill | the text-field autofill popup; `AutoSuggestBox` covers the user-facing case |
| ButtonGrid | a grid of equal cells for command palettes |
| DocumentCard | a document tile with preview, actions and metadata |
| ExtendedPeoplePicker, BaseExtendedPicker, PeoplePicker, FloatingPeoplePicker | people pickers with directory results and selection chips |
| HoverCard | a rich hover callout over a card |
| Keytips | keyboard-hint overlays for commands |
| MarqueeSelection | drag-selection across a list or table |
| OverflowSet | a set of items that collapses extras into a menu |
| ResizeGroup, ResponsiveMode | measured, responsive re-layout |
| Sticky | sticky header and footer regions in a scroll container |
| ThemeGenerator | a tool that derives a theme from a brand color |
| WeeklyDayPicker | week-level date picking |
| ShimmeredDetailsList | a table with shimmer placeholder rows |

Present elsewhere in v8 but provided by the toolkit or another Go
component: Callout and Popup (`Popover`), Modal and Dialog (`Dialog`),
Panel (`Drawer`), Pivot (`Tabs`, `Pivot`), ChoiceGroup (`RadioGroup`),
Toggle (`Switch`), Check (`Checkmark` icon), Layer (`ui.Overlay`),
FocusZone and FocusTrapZone (toolkit focus), Stack (`ui.Row`,
`ui.Column`), DragDrop (toolkit), Positioning (toolkit), ScrollablePane
(`ui.Scroll`), SelectedItemsList (`TagPicker`), Pickers (`TagPicker`,
`AutoSuggestBox`), Separator (`Divider`), ProgressIndicator
(`ProgressBar`), Shimmer (`Shimmer`), DetailsList (`Table`,
`TableView`), Theme (`Theme`), TextField (`Input`), Calendar
(`CalendarPicker`), DatePicker and TimePicker, ColorPicker,
SwatchColorPicker, CommandBar, ContextualMenu, Coachmark, TeachingBubble.

## Fluent UI Web Components

The `@fluentui/web-components` index exports about 30 components. All are
covered except two, and both are small.

| Web component | State | Go today |
| --- | --- | --- |
| AnchorButton | missing | `Link` opens a URL, but there is no button styled as an anchor |
| RatingDisplay | partial | `Rating` with `ReadOnly` |
| Listbox | equivalent | `List` and `Select` |
| TextInput, TextArea | alias | `TextBox`, `Textarea` |
| Accordion, Avatar, Badge, Button family, Checkbox, CounterBadge, Divider, Drawer, Dropdown, Field, MenuButton, MenuItem, MessageBar, ProgressBar, RadioGroup, Slider, Spinner, Switch, Tablist, Text, Tooltip | covered | the same names here |

## WinUI and the Windows controls

WinUI is a different framework, not the web Fluent UI library, so this is
an appendix for Windows-native parity, not part of the web gap list.
Covered by name here: NavigationView, TabView, TreeView, BreadcrumbBar,
Expander, InfoBar, ContentDialog, MenuFlyout, CommandBar, SplitButton,
DropDownButton, TitleBar, ProgressRing, NumberBox, ColorPicker and
ColorSpectrum (partial through `Hue`), CalendarView and DatePicker,
TimePicker, FlipView, ListView, RadioButtons, PersonPicture, TeachingTip,
InfoBadge. ItemsRepeater and ScrollViewer have toolkit counterparts in
`ui.GridView` and `ui.Scroll`.

WinUI controls with no Go counterpart:

| Control | Gap |
| --- | --- |
| PipsPager | page dots that scroll a pager |
| AnimatedIcon | icons whose animation follows an interaction state |
| SelectorBar | a bar of exclusive choices above content |
| RepeatButton | a button that repeats while pressed |
| ToggleSplitButton | a split button whose primary half toggles a state |
| GridView | a selection view over a grid of items; `StaggeredLayout` is a layout only |
| SwipeControl | swipe actions on a list row |
| AnimatedVisualPlayer | Lottie playback |

## What to add next

Ranked for a Fluent 2 web library first, legacy parity second.

1. `Alert` and `InfoButton`, the two missing v9 components. Both are small
   and reuse existing surfaces and popovers.
2. `RatingDisplay`, `AvatarGroup`, `InteractionTag`, `AnchorButton`, the
   short partials that make the official docs match one to one.
3. v9 `List` and `Nav` APIs, which are real components in the current
   official library, not renames.
4. `Overflow` for `Toolbar`, the one interaction the Fluent toolbar has
   that this port does not.
5. Legacy v8 extras only if apps still moving off v8 need them:
   HoverCard, DocumentCard, PeoplePicker, ActivityItem, OverflowSet,
   ResizeGroup, Keytips.
6. WinUI extras only for Windows-native parity: PipsPager, SelectorBar,
   AnimatedIcon, RepeatButton.

The 95-type reference port in [REFERENCE.md](REFERENCE.md) is complete.
The gap above is the distance to Microsoft's own catalogs, which cover
several frameworks over ten years.
