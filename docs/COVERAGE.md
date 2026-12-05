# Components

The Fluent 2 (v9) component set, as MyGo builders, plus the Fluent v8
components that have no v9 counterpart. The library now also ports the
full [PySide6-FluentUI-QML](https://github.com/zhuzichu520/PySide6-FluentUI-QML)
component set, whose 95 public types are mapped in
[REFERENCE.md](REFERENCE.md). Every builder takes `*fui.Context`
first and returns a `ui.Element`.

## Fluent 2

| Fluent 2 | Here | Notes |
| --- | --- | --- |
| Accordion | `Accordion`, `AccordionItem` | One open at a time, or `Multiple`. |
| Avatar | `Avatar` | Initials or an image, tinted by name. |
| AvatarGroup | `Facepile` | Overlapping avatars and a `+N` count. |
| Badge | `Badge` | `BadgeColor` and `BadgeAppearance`, filled, tint or outline. |
| Breadcrumb | `Breadcrumb` | A click sets the chosen index. |
| Button | `Button` | `AppearancePrimary`, `Secondary`, `Outline`, `Subtle`, `Transparent`, `Danger`. |
| Card | `Card` | `Interactive`, `Selected`, `NoShadow`. |
| Checkbox | `Checkbox` | A label toggles it. |
| Combobox | `Combobox` | Typing filters the popup; a choice sets the value. |
| CompoundButton | `CompoundButton` | A title over a description. |
| Dialog | `Dialog` | Escape and a backdrop press close it. |
| Divider | `Divider` | An optional caption. |
| Drawer | `Drawer` | `DrawerRight` or `DrawerLeft`. |
| Dropdown | `Dropdown` | Options with a second line; `Select` takes plain strings. |
| Field | `Field` | Label, hint, message; the label names the control. |
| Image | `Image` | Fluent radius, cover fit. |
| InfoLabel | `InfoLabel` | A label with a tip on hover and focus. |
| Input | `Input` | Text, icons before and after, invalid and read-only states. |
| InteractionTag | `Tag` | `Dismissible` with `OnDismiss`. |
| Label | `Label` | The semibold caption above a control. |
| Link | `Link` | Brand colors, `Subtle`, `External`. |
| Menu | `Menu` | Standalone, anchored popup of `MenuItem`s. |
| MenuButton | `MenuButton` | A button with a menu and a chevron. |
| MessageBar | `MessageBar` | `MessageInfo`, `Success`, `Warning`, `Error`; actions and dismiss. |
| Persona | `Persona` | Avatar, name, secondary line, presence dot. |
| Popover | `Popover` | Anchored panel, `Width` and `Padding`. |
| PresenceBadge | `PresenceBadge` | Available, away, busy, offline. |
| ProgressBar | `ProgressBar` | Determinate and indeterminate. |
| Radio | `RadioGroup` | Generic over the value type, hints and horizontal layout. |
| Rating | `Rating` | Stars, pointer and arrows, read-only. |
| SearchBox | `SearchBox` | Search icon, clear button, Escape clears. |
| Select | `Select` | A list box of strings. |
| Skeleton | `Skeleton` | A block, optionally pulsing. |
| Slider | `Slider` | Steps, value label, right-to-left. |
| Spinner | `Spinner` | A turning brand arc. |
| SpinButton | `SpinButton` | Typed or stepped number, suffix. |
| SplitButton | `SplitButton` | A primary action joined to a menu. |
| Switch | `Switch` | Track and thumb drawn in the theme. |
| TabList | `Tabs` | `TabsUnderline` or `TabsPills`. |
| Tag | `Tag`, `TagGroup` | Chips with dismiss, a wrapping group. |
| TagGroup | `TagGroup` | Named group of tags. |
| TeachingPopover | `TeachingBubble` | A callout with "Got it" and close. |
| Text | `Text`, `Display`, `Title1..3`, `Subtitle1..2`, `Body1..2`, `Caption1..2` | The Fluent type ramp. |
| Textarea | `Textarea` | Multi-line, same field states as `Input`. |
| Toast | `Toast`, `ToastStack` | A card, and a pinned stack of three. |
| Toolbar | `Toolbar` | A row of subtle controls. |
| ToggleButton | `ToggleButton` | Stays pressed. |
| Tooltip | `Tooltip` | On hover and keyboard focus. |
| Tree | `Tree` | `TreeNode`s, keyboard and open state from the toolkit. |

## Fluent v8 and extras

| Component | Here |
| --- | --- |
| Callout | `Popover` |
| ChoiceGroup | `RadioGroup` |
| Coachmark | `Coachmark` |
| ColorPicker | `ColorPicker` |
| CommandBar | `CommandBar` |
| ContextualMenu | `ContextMenu`, `MenuItem` |
| DatePicker | `DatePicker` |
| DetailsList | `Table` |
| Facepile | `Facepile` |
| GroupedList | `GroupedList` |
| List | `List` |
| Modal | `Dialog` |
| Nav | `Nav` |
| Panel | `Drawer` |
| Pivot | `Tabs` |
| Shimmer | `Shimmer` |
| SwatchColorPicker | `SwatchColorPicker` |
| TagPicker | `TagPicker` |
| TimePicker | `TimePicker` |
| Toggle | `Switch` |

## Not built

These Fluent v8 components have no implementation. Each is either
superseded by a toolkit facility or outside the scope of a Fluent 2
library:

| Component | Why not |
| --- | --- |
| Announced | `ui.Context.Announce` does this directly. |
| DocumentCard | A layout of `Card`s, not a control. |
| FocusZone | The toolkit's focus groups and roving focus do this. |
| HoverCard | `Popover` with a `Card` covers the use. |
| Keytips | No Fluent 2 counterpart; the toolkit's shortcuts handle keys. |
| MarqueeSelection | Needs toolkit-level drag selection. |
| OverflowSet | `Toolbar` clips; no overflow menu yet. |
| ResizeGroup | MyGo lays out with flexbox; no measuring loop needed. |
| Stack | `ui.Row`, `ui.Column`, `ui.Box` and the gap and padding methods. |

## Signatures

Actions.

```go
func Button(c *Context, label string, p ...ButtonProps) ui.Element
func IconButton(c *Context, s *ui.SVG, name string, p ...ButtonProps) ui.Element
func CompoundButton(c *Context, title, description string, p ...ButtonProps) ui.Element
func ToggleButton(c *Context, pressed *bool, label string, p ...ButtonProps) ui.Element

type ButtonProps struct {
	Appearance Appearance // AppearanceSecondary by default
	Danger, Disabled, Block bool
	Size       ControlSize // SizeMedium by default
	Icon, IconAfter *ui.SVG
	Tooltip, Label string
	OnClick    func()
}
```

Input.

```go
func Field(c *Context, label string, control func() ui.Element, p ...FieldProps) ui.Element
func Input(c *Context, value *string, p ...InputProps) ui.Element
func Textarea(c *Context, value *string, p ...InputProps) ui.Element
func Divider(c *Context, label ...string) ui.Element

type FieldProps struct{ Required bool; Hint, Message string; Level MessageLevel }
type InputProps struct {
	Placeholder string
	Before, After *ui.SVG
	Invalid, ReadOnly, Disabled bool
	Size ControlSize
	OnChanged func(string)
}
```

Choice.

```go
func Checkbox(c *Context, checked *bool, label string, p ...CheckboxProps) ui.Element
func RadioGroup[T comparable](c *Context, selected *T, options []RadioOption[T], p ...RadioGroupProps) ui.Element
func Switch(c *Context, on *bool, label string, p ...SwitchProps) ui.Element
func Slider(c *Context, value *float64, lo, hi float64, p ...SliderProps) ui.Element
func RangeSlider(c *Context, low, high *float64, lo, hi float64, p ...SliderProps) ui.Element
func SpinButton(c *Context, value *float64, lo, hi float64, p ...SpinButtonProps) ui.Element
func Rating(c *Context, value *int, max int, p ...RatingProps) ui.Element
```

Selection and pickers.

```go
func Select(c *Context, selected *string, options []string, p ...SelectProps) ui.Element
func Dropdown(c *Context, selected *string, options []SelectOption, p ...SelectProps) ui.Element
func Combobox(c *Context, value *string, options []string, p ...ComboboxProps) ui.Element
func SearchBox(c *Context, query *string, p ...SearchBoxProps) ui.Element
func Tag(c *Context, text string, p ...TagProps) ui.Element
func TagGroup(c *Context, tags []string, p ...TagGroupProps) ui.Element
func TagPicker(c *Context, tags *[]string, p ...TagPickerProps) ui.Element
func DatePicker(c *Context, date *time.Time, p ...DatePickerProps) ui.Element
func TimePicker(c *Context, tm *time.Time, p ...TimePickerProps) ui.Element
func ColorPicker(c *Context, color *ui.Color, p ...ColorPickerProps) ui.Element
func SwatchColorPicker(c *Context, color *ui.Color, colors []ui.Color, p ...SwatchColorPickerProps) ui.Element
```

Navigation.

```go
func Tabs(c *Context, selected *int, labels []string, p ...TabsProps) ui.Element
func Breadcrumb(c *Context, items []string, chosen *int, p ...BreadcrumbProps) ui.Element
func Link(c *Context, label, url string, p ...LinkProps) ui.Element
func Accordion(c *Context, items []AccordionItem, p ...AccordionProps) ui.Element
func Toolbar(c *Context, build func(), p ...ToolbarProps) ui.Element
func CommandBar(c *Context, build func(), p ...ToolbarProps) ui.Element
func Nav(c *Context, items []NavItem, selected *int, p ...NavProps) ui.Element
```

Overlays.

```go
func Dialog(c *Context, open *bool, title string, body func(), p ...DialogProps) ui.Element
func Drawer(c *Context, open *bool, title string, body func(), p ...DrawerProps) ui.Element
func Popover(c *Context, anchor ui.Element, open *bool, body func(), p ...PopoverProps) ui.Element
func Tooltip(c *Context, anchor ui.Element, text string) ui.Element
func MenuButton(c *Context, label string, items []MenuItem, p ...MenuButtonProps) ui.Element
func SplitButton(c *Context, label string, onPrimary func(), items []MenuItem, p ...MenuButtonProps) ui.Element
func ContextMenu(c *Context, target ui.Element, items []MenuItem) ui.Element
func Menu(c *Context, open *bool, anchor ui.Element, items []MenuItem) ui.Element
func TeachingBubble(c *Context, anchor ui.Element, open *bool, title, body string) ui.Element
func Coachmark(c *Context, anchor ui.Element, open *bool, title, body string) ui.Element
func Toast(c *Context, p ToastProps) ui.Element
func ToastStack(c *Context, toasts *[]ToastProps) ui.Element
```

Display, data and feedback.

```go
func Avatar(c *Context, name string, p ...AvatarProps) ui.Element
func PresenceBadge(c *Context, p Presence, props ...PresenceBadgeProps) ui.Element
func Persona(c *Context, name, secondary string, p ...PersonaProps) ui.Element
func Facepile(c *Context, names []string, p ...FacepileProps) ui.Element
func Badge(c *Context, text string, p ...BadgeProps) ui.Element
func CounterBadge(c *Context, n int, p ...CounterBadgeProps) ui.Element
func Card(c *Context, body func(), p ...CardProps) ui.Element
func Image(c *Context, src ui.ImageSource, p ...ImageProps) ui.Element

func Table(c *Context, columns []TableColumn, rows [][]string, p ...TableProps) ui.Element
func List(c *Context, items []string, p ...ListProps) ui.Element
func GroupedList(c *Context, groups []ListGroup, p ...ListProps) ui.Element
func Tree(c *Context, nodes []TreeNode, p ...TreeProps) ui.Element
func Skeleton(c *Context, p ...SkeletonProps) ui.Element
func Shimmer(c *Context, p ...ShimmerProps) ui.Element

func MessageBar(c *Context, level MessageLevel, text string, p ...MessageBarProps) ui.Element
func ProgressBar(c *Context, value float64, p ...ProgressBarProps) ui.Element
func Spinner(c *Context, p ...SpinnerProps) ui.Element
func InfoLabel(c *Context, text, tip string) ui.Element
func Fieldset(c *Context, legend string, body func(), p ...FieldsetProps) ui.Element
```

Type.

```go
func Text(c *Context, s string) ui.Element
func Display(c *Context, s string) ui.Element
func LargeTitle(c *Context, s string) ui.Element
func Title3(c *Context, s string) ui.Element
func Title2(c *Context, s string) ui.Element
func Title1(c *Context, s string) ui.Element
func Subtitle2(c *Context, s string) ui.Element
func Subtitle1(c *Context, s string) ui.Element
func Body2(c *Context, s string) ui.Element
func Body1(c *Context, s string) ui.Element
func Body1Strong(c *Context, s string) ui.Element
func Caption1(c *Context, s string) ui.Element
func Caption2(c *Context, s string) ui.Element
func Label(c *Context, s string) ui.Element
```
