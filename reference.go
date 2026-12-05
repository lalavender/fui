package fui

// ReferenceStatus is how a component of the reference PySide6-FluentUI-QML
// project maps onto this library.
type ReferenceStatus int

const (
	// ReferencePlanned is mapped to a Go symbol that does not exist yet.
	ReferencePlanned ReferenceStatus = iota
	// ReferenceImplemented has a Go constructor or type of its own.
	ReferenceImplemented
	// ReferenceEquivalent is provided by the toolkit itself.
	ReferenceEquivalent
	// ReferenceInternal is a building block the reference exports; its
	// note names the Go primitive that replaced it.
	ReferenceInternal
)

// ReferenceComponent maps one type the reference module registers in its
// qmldir to the Go symbol that implements it.
type ReferenceComponent struct {
	Reference string
	Go        string
	Status    ReferenceStatus
	Note      string
}

// ReferenceComponents is the acceptance table for the port. Every type in
// docs/reference-types.txt must appear here, and every row marked
// implemented must name a symbol in the component registry.
var ReferenceComponents = []ReferenceComponent{
	{"FluAcrylic", "Acrylic", ReferencePlanned, ""},
	{"FluAppBar", "AppBar", ReferencePlanned, ""},
	{"FluAutoSuggestBox", "AutoSuggestBox", ReferencePlanned, ""},
	{"FluBadge", "Badge", ReferenceImplemented, ""},
	{"FluBreadcrumbBar", "BreadcrumbBar", ReferencePlanned, ""},
	{"FluButton", "Button", ReferenceImplemented, ""},
	{"FluCalendarPicker", "CalendarPicker", ReferencePlanned, ""},
	{"FluCarousel", "Carousel", ReferencePlanned, ""},
	{"FluChart", "Chart", ReferencePlanned, ""},
	{"FluCheckBox", "Checkbox", ReferenceImplemented, ""},
	{"FluClip", "Clip", ReferencePlanned, ""},
	{"FluColorPicker", "ColorPicker", ReferenceImplemented, ""},
	{"FluComboBox", "ComboBox", ReferencePlanned, "alias of Combobox"},
	{"FluContentDialog", "ContentDialog", ReferencePlanned, ""},
	{"FluContentPage", "ContentPage", ReferencePlanned, ""},
	{"FluControl", "Control", ReferencePlanned, "focusable surface base"},
	{"FluControlBackground", "ControlBackground", ReferencePlanned, ""},
	{"FluCopyableText", "CopyableText", ReferencePlanned, ""},
	{"FluDatePicker", "DatePicker", ReferenceImplemented, ""},
	{"FluDivider", "Divider", ReferenceImplemented, ""},
	{"FluDropDownButton", "DropDownButton", ReferencePlanned, ""},
	{"FluEvent", "Event", ReferencePlanned, ""},
	{"FluEventBus", "EventBus", ReferencePlanned, ""},
	{"FluExpander", "Expander", ReferencePlanned, ""},
	{"FluFilledButton", "FilledButton", ReferencePlanned, ""},
	{"FluFlipView", "FlipView", ReferencePlanned, ""},
	{"FluFocusRectangle", "FocusRectangle", ReferencePlanned, "styled focus ring"},
	{"FluFrame", "Frame", ReferencePlanned, ""},
	{"FluGroupBox", "GroupBox", ReferencePlanned, ""},
	{"FluIcon", "Icon", ReferencePlanned, ""},
	{"FluIconButton", "IconButton", ReferenceImplemented, ""},
	{"FluImage", "Image", ReferenceImplemented, ""},
	{"FluImageButton", "ImageButton", ReferencePlanned, ""},
	{"FluInfoBar", "InfoBar", ReferencePlanned, "stacked, with InfoBarStack"},
	{"FluItemDelegate", "ItemDelegate", ReferencePlanned, ""},
	{"FluLauncher", "Launcher", ReferencePlanned, ""},
	{"FluLoader", "Loader", ReferencePlanned, ""},
	{"FluLoadingButton", "LoadingButton", ReferencePlanned, ""},
	{"FluMenu", "Menu", ReferenceImplemented, ""},
	{"FluMenuBar", "MenuBar", ReferencePlanned, ""},
	{"FluMenuBarItem", "MenuBarItem", ReferencePlanned, ""},
	{"FluMenuItem", "MenuItem", ReferenceImplemented, "data type, drawn by Menu and MenuBar"},
	{"FluMenuSeparator", "MenuSeparator", ReferencePlanned, ""},
	{"FluMultilineTextBox", "MultilineTextBox", ReferencePlanned, "alias of Textarea"},
	{"FluNavigationView", "NavigationView", ReferencePlanned, ""},
	{"FluObject", "Object", ReferenceInternal, "PaneNode is the sealed nav node interface"},
	{"FluPage", "Page", ReferencePlanned, ""},
	{"FluPagination", "Pagination", ReferencePlanned, ""},
	{"FluPaneItem", "PaneItem", ReferencePlanned, ""},
	{"FluPaneItemEmpty", "PaneItemEmpty", ReferencePlanned, ""},
	{"FluPaneItemExpander", "PaneItemExpander", ReferencePlanned, ""},
	{"FluPaneItemHeader", "PaneItemHeader", ReferencePlanned, ""},
	{"FluPaneItemSeparator", "PaneItemSeparator", ReferencePlanned, ""},
	{"FluPasswordBox", "PasswordBox", ReferencePlanned, ""},
	{"FluPivot", "Pivot", ReferencePlanned, ""},
	{"FluPivotItem", "PivotItem", ReferencePlanned, ""},
	{"FluPopup", "Popup", ReferencePlanned, ""},
	{"FluProgressBar", "ProgressBar", ReferenceImplemented, ""},
	{"FluProgressButton", "ProgressButton", ReferencePlanned, ""},
	{"FluProgressRing", "ProgressRing", ReferencePlanned, ""},
	{"FluQRCode", "QRCode", ReferencePlanned, ""},
	{"FluRadioButton", "RadioButton", ReferencePlanned, ""},
	{"FluRadioButtons", "RadioButtons", ReferencePlanned, "generic alias of RadioGroup"},
	{"FluRangeSlider", "RangeSlider", ReferenceImplemented, ""},
	{"FluRatingControl", "RatingControl", ReferencePlanned, "alias of Rating"},
	{"FluRemoteLoader", "RemoteLoader", ReferencePlanned, ""},
	{"FluRouter", "Router", ReferencePlanned, ""},
	{"FluScrollBar", "ScrollBar", ReferencePlanned, ""},
	{"FluScrollIndicator", "ScrollIndicator", ReferencePlanned, ""},
	{"FluScrollablePage", "ScrollablePage", ReferencePlanned, ""},
	{"FluShadow", "Shadow", ReferencePlanned, ""},
	{"FluSheet", "Sheet", ReferencePlanned, ""},
	{"FluShortcutPicker", "ShortcutPicker", ReferencePlanned, ""},
	{"FluSlider", "Slider", ReferenceImplemented, ""},
	{"FluSpinBox", "SpinBox", ReferencePlanned, "alias of SpinButton"},
	{"FluSplitLayout", "SplitLayout", ReferencePlanned, ""},
	{"FluStaggeredLayout", "StaggeredLayout", ReferencePlanned, ""},
	{"FluStatusLayout", "StatusLayout", ReferencePlanned, ""},
	{"FluTabView", "TabView", ReferencePlanned, ""},
	{"FluTableView", "TableView", ReferencePlanned, "model-backed, over Table"},
	{"FluText", "Text", ReferenceImplemented, ""},
	{"FluTextBox", "TextBox", ReferencePlanned, "alias of Input"},
	{"FluTextBoxBackground", "TextBoxBackground", ReferencePlanned, ""},
	{"FluTextBoxMenu", "TextBoxMenu", ReferencePlanned, ""},
	{"FluTextButton", "TextButton", ReferencePlanned, ""},
	{"FluTimePicker", "TimePicker", ReferenceImplemented, ""},
	{"FluTimeline", "Timeline", ReferencePlanned, ""},
	{"FluToggleButton", "ToggleButton", ReferenceImplemented, ""},
	{"FluToggleSwitch", "ToggleSwitch", ReferencePlanned, "alias of Switch"},
	{"FluTooltip", "Tooltip", ReferenceImplemented, ""},
	{"FluTour", "Tour", ReferencePlanned, ""},
	{"FluTreeView", "TreeView", ReferencePlanned, "model-backed, over Tree"},
	{"FluWindow", "Window", ReferencePlanned, ""},
	{"FluWindowDialog", "WindowDialog", ReferencePlanned, ""},
	{"FluWindowResultLauncher", "WindowResultLauncher", ReferencePlanned, ""},
}
