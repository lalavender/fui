package fui

import (
	"fmt"
	"strings"
)

// ReferenceStatus is how a type in the component table maps onto this
// library.
type ReferenceStatus int

const (
	// ReferencePlanned is mapped to a Go symbol that does not exist yet.
	ReferencePlanned ReferenceStatus = iota
	// ReferenceImplemented has a Go constructor or type of its own.
	ReferenceImplemented
	// ReferenceEquivalent is provided by the toolkit itself.
	ReferenceEquivalent
	// ReferenceInternal is a building block; its note names the Go
	// primitive that replaced it.
	ReferenceInternal
)

// ReferenceComponent maps one type name from docs/reference-types.txt to
// the Go symbol that implements it.
type ReferenceComponent struct {
	Reference string
	Go        string
	Status    ReferenceStatus
	Note      string
}

// ReferenceComponents is the component table. Every type in
// docs/reference-types.txt must appear here, and every row marked
// implemented must name a symbol in the component registry.
var ReferenceComponents = []ReferenceComponent{
	{"FluAcrylic", "Acrylic", ReferenceImplemented, ""},
	{"FluAppBar", "AppBar", ReferenceImplemented, ""},
	{"FluAutoSuggestBox", "AutoSuggestBox", ReferenceImplemented, ""},
	{"FluBadge", "Badge", ReferenceImplemented, ""},
	{"FluBreadcrumbBar", "BreadcrumbBar", ReferenceImplemented, ""},
	{"FluButton", "Button", ReferenceImplemented, ""},
	{"FluCalendarPicker", "CalendarPicker", ReferenceImplemented, ""},
	{"FluCarousel", "Carousel", ReferenceImplemented, ""},
	{"FluChart", "Chart", ReferenceImplemented, ""},
	{"FluCheckBox", "Checkbox", ReferenceImplemented, ""},
	{"FluClip", "Clip", ReferenceImplemented, ""},
	{"FluColorPicker", "ColorPicker", ReferenceImplemented, ""},
	{"FluComboBox", "ComboBox", ReferenceImplemented, "alias of Combobox"},
	{"FluContentDialog", "ContentDialog", ReferenceImplemented, ""},
	{"FluContentPage", "ContentPage", ReferenceImplemented, ""},
	{"FluControl", "Control", ReferenceImplemented, "focusable surface base"},
	{"FluControlBackground", "ControlBackground", ReferenceImplemented, ""},
	{"FluCopyableText", "CopyableText", ReferenceImplemented, ""},
	{"FluDatePicker", "DatePicker", ReferenceImplemented, ""},
	{"FluDivider", "Divider", ReferenceImplemented, ""},
	{"FluDropDownButton", "DropDownButton", ReferenceImplemented, ""},
	{"FluEvent", "Event", ReferenceImplemented, ""},
	{"FluEventBus", "EventBus", ReferenceImplemented, ""},
	{"FluExpander", "Expander", ReferenceImplemented, ""},
	{"FluFilledButton", "FilledButton", ReferenceImplemented, ""},
	{"FluFlipView", "FlipView", ReferenceImplemented, ""},
	{"FluFocusRectangle", "FocusRectangle", ReferenceImplemented, "styled focus ring"},
	{"FluFrame", "Frame", ReferenceImplemented, ""},
	{"FluGroupBox", "GroupBox", ReferenceImplemented, ""},
	{"FluIcon", "Icon", ReferenceImplemented, ""},
	{"FluIconButton", "IconButton", ReferenceImplemented, ""},
	{"FluImage", "Image", ReferenceImplemented, ""},
	{"FluImageButton", "ImageButton", ReferenceImplemented, ""},
	{"FluInfoBar", "InfoBar", ReferenceImplemented, "stacked, with InfoBarStack"},
	{"FluItemDelegate", "ItemDelegate", ReferenceImplemented, ""},
	{"FluLauncher", "Launcher", ReferenceImplemented, ""},
	{"FluLoader", "Loader", ReferenceImplemented, ""},
	{"FluLoadingButton", "LoadingButton", ReferenceImplemented, ""},
	{"FluMenu", "Menu", ReferenceImplemented, ""},
	{"FluMenuBar", "MenuBar", ReferenceImplemented, ""},
	{"FluMenuBarItem", "MenuBarItem", ReferenceImplemented, ""},
	{"FluMenuItem", "MenuItem", ReferenceImplemented, "data type, drawn by Menu and MenuBar"},
	{"FluMenuSeparator", "MenuSeparator", ReferenceImplemented, ""},
	{"FluMultilineTextBox", "MultilineTextBox", ReferenceImplemented, "alias of Textarea"},
	{"FluNavigationView", "NavigationView", ReferenceImplemented, ""},
	{"FluObject", "PaneNode", ReferenceInternal, "the sealed nav node interface"},
	{"FluPage", "Page", ReferenceImplemented, ""},
	{"FluPagination", "Pagination", ReferenceImplemented, ""},
	{"FluPaneItem", "PaneItem", ReferenceImplemented, ""},
	{"FluPaneItemEmpty", "PaneItemEmpty", ReferenceImplemented, ""},
	{"FluPaneItemExpander", "PaneItemExpander", ReferenceImplemented, ""},
	{"FluPaneItemHeader", "PaneItemHeader", ReferenceImplemented, ""},
	{"FluPaneItemSeparator", "PaneItemSeparator", ReferenceImplemented, ""},
	{"FluPasswordBox", "PasswordBox", ReferenceImplemented, ""},
	{"FluPivot", "Pivot", ReferenceImplemented, ""},
	{"FluPivotItem", "PivotItem", ReferenceImplemented, ""},
	{"FluPopup", "Popup", ReferenceImplemented, ""},
	{"FluProgressBar", "ProgressBar", ReferenceImplemented, ""},
	{"FluProgressButton", "ProgressButton", ReferenceImplemented, ""},
	{"FluProgressRing", "ProgressRing", ReferenceImplemented, ""},
	{"FluQRCode", "QRCode", ReferenceImplemented, ""},
	{"FluRadioButton", "RadioButton", ReferenceImplemented, ""},
	{"FluRadioButtons", "RadioButtons", ReferenceImplemented, "generic alias of RadioGroup"},
	{"FluRangeSlider", "RangeSlider", ReferenceImplemented, ""},
	{"FluRatingControl", "RatingControl", ReferenceImplemented, "alias of Rating"},
	{"FluRemoteLoader", "RemoteLoader", ReferenceImplemented, ""},
	{"FluRouter", "Router", ReferenceImplemented, ""},
	{"FluScrollBar", "ScrollBar", ReferenceImplemented, ""},
	{"FluScrollIndicator", "ScrollIndicator", ReferenceImplemented, ""},
	{"FluScrollablePage", "ScrollablePage", ReferenceImplemented, ""},
	{"FluShadow", "Shadow", ReferenceImplemented, ""},
	{"FluSheet", "Sheet", ReferenceImplemented, ""},
	{"FluShortcutPicker", "ShortcutPicker", ReferenceImplemented, ""},
	{"FluSlider", "Slider", ReferenceImplemented, ""},
	{"FluSpinBox", "SpinBox", ReferenceImplemented, "alias of SpinButton"},
	{"FluSplitLayout", "SplitLayout", ReferenceImplemented, ""},
	{"FluStaggeredLayout", "StaggeredLayout", ReferenceImplemented, ""},
	{"FluStatusLayout", "StatusLayout", ReferenceImplemented, ""},
	{"FluTabView", "TabView", ReferenceImplemented, ""},
	{"FluTableView", "TableView", ReferenceImplemented, "model-backed, over Table"},
	{"FluText", "Text", ReferenceImplemented, ""},
	{"FluTextBox", "TextBox", ReferenceImplemented, "alias of Input"},
	{"FluTextBoxBackground", "TextBoxBackground", ReferenceImplemented, ""},
	{"FluTextBoxMenu", "ui.TextInputBase", ReferenceEquivalent, "the toolkit's text input draws the cut, copy and paste menu"},
	{"FluTextButton", "TextButton", ReferenceImplemented, ""},
	{"FluTimePicker", "TimePicker", ReferenceImplemented, ""},
	{"FluTimeline", "Timeline", ReferenceImplemented, ""},
	{"FluToggleButton", "ToggleButton", ReferenceImplemented, ""},
	{"FluToggleSwitch", "ToggleSwitch", ReferenceImplemented, "alias of Switch"},
	{"FluTooltip", "Tooltip", ReferenceImplemented, ""},
	{"FluTour", "Tour", ReferenceImplemented, ""},
	{"FluTreeView", "TreeView", ReferenceImplemented, "model-backed, over Tree"},
	{"FluWindow", "Window", ReferenceImplemented, ""},
	{"FluWindowDialog", "WindowDialog", ReferenceImplemented, ""},
	{"FluWindowResultLauncher", "WindowResultLauncher", ReferenceImplemented, ""},
}

// ComponentTable renders the component table as Markdown, which is what
// docs/REFERENCE.md holds.
func ComponentTable() string {
	status := map[ReferenceStatus]string{
		ReferencePlanned:     "planned",
		ReferenceImplemented: "implemented",
		ReferenceEquivalent:  "equivalent",
		ReferenceInternal:    "internal",
	}
	var b strings.Builder
	b.WriteString("# Component inventory\n\n")
	b.WriteString("The component types this library covers, each with the Go symbol or\n")
	b.WriteString("toolkit facility that provides it, and the status of that mapping.\n")
	b.WriteString("Generated by `go run ./cmd/reference-doc`.\n\n")
	b.WriteString("| Type | Go | Status | Note |\n")
	b.WriteString("| --- | --- | --- | --- |\n")
	for _, row := range ReferenceComponents {
		fmt.Fprintf(&b, "| %s | `%s` | %s | %s |\n", row.Reference, row.Go, status[row.Status], row.Note)
	}
	return b.String()
}
