package fui

// OfficialSource is the Microsoft catalog a component comes from.
type OfficialSource string

const (
	// OfficialV9 is Fluent UI React v9.
	OfficialV9 OfficialSource = "v9"
	// OfficialV8 is Fluent UI React v8.
	OfficialV8 OfficialSource = "v8"
	// OfficialWeb is Fluent UI Web Components.
	OfficialWeb OfficialSource = "web"
	// OfficialWinUI is WinUI and the Windows controls.
	OfficialWinUI OfficialSource = "winui"
)

// OfficialComponent maps a component found missing from the official
// Fluent UI catalogs to the Go symbol that now implements it.
type OfficialComponent struct {
	Name   string
	Go     string
	Source OfficialSource
	Done   bool
	Note   string
}

// OfficialComponents is the acceptance table for the official catalog
// work: every row must be implemented, registered, and shown in the
// gallery.
var OfficialComponents = []OfficialComponent{
	// Fluent UI React v9, missing or partial in the first port.
	{Name: "Alert", Done: true, Go: "Alert", Source: OfficialV9},
	{Name: "InfoButton", Done: true, Go: "InfoButton", Source: OfficialV9},
	{Name: "Overflow", Done: true, Go: "Overflow", Source: OfficialV9},
	{Name: "AvatarGroup", Done: true, Go: "AvatarGroup", Source: OfficialV9},
	{Name: "RatingDisplay", Done: true, Go: "RatingDisplay", Source: OfficialV9},
	{Name: "InteractionTag", Done: true, Go: "InteractionTag", Source: OfficialV9},
	{Name: "DataGrid", Done: true, Go: "DataGrid", Source: OfficialV9},
	{Name: "ColorArea", Done: true, Go: "ColorArea", Source: OfficialV9},
	{Name: "ColorSlider", Done: true, Go: "ColorSlider", Source: OfficialV9},
	{Name: "AlphaSlider", Done: true, Go: "AlphaSlider", Source: OfficialV9},
	{Name: "NavDrawer", Done: true, Go: "NavDrawer", Source: OfficialV9},
	{Name: "ListItem", Done: true, Go: "ListItem", Source: OfficialV9},

	// Fluent UI React v8 components with no Fluent 2 counterpart here.
	{Name: "ActivityItem", Done: true, Go: "ActivityItem", Source: OfficialV8},
	{Name: "Announced", Done: true, Go: "Announced", Source: OfficialV8},
	{Name: "Autofill", Done: true, Go: "Autofill", Source: OfficialV8},
	{Name: "ButtonGrid", Done: true, Go: "ButtonGrid", Source: OfficialV8},
	{Name: "DocumentCard", Done: true, Go: "DocumentCard", Source: OfficialV8},
	{Name: "PeoplePicker", Done: true, Go: "PeoplePicker", Source: OfficialV8},
	{Name: "HoverCard", Done: true, Go: "HoverCard", Source: OfficialV8},
	{Name: "Keytips", Done: true, Go: "Keytips", Source: OfficialV8},
	{Name: "MarqueeSelection", Done: true, Go: "MarqueeSelection", Source: OfficialV8},
	{Name: "OverflowSet", Done: true, Go: "OverflowSet", Source: OfficialV8},
	{Name: "ResizeGroup", Done: true, Go: "ResizeGroup", Source: OfficialV8},
	{Name: "ResponsiveMode", Done: true, Go: "ResponsiveMode", Source: OfficialV8},
	{Name: "Sticky", Done: true, Go: "Sticky", Source: OfficialV8},
	{Name: "ThemeGenerator", Done: true, Go: "GenerateTheme", Source: OfficialV8, Note: "the v8 tool is a function here"},
	{Name: "WeeklyDayPicker", Done: true, Go: "WeeklyDayPicker", Source: OfficialV8},
	{Name: "ShimmeredDetailsList", Done: true, Go: "ShimmeredDetailsList", Source: OfficialV8},

	// Fluent UI Web Components.
	{Name: "AnchorButton", Done: true, Go: "AnchorButton", Source: OfficialWeb},

	// WinUI and the Windows controls.
	{Name: "PipsPager", Done: true, Go: "PipsPager", Source: OfficialWinUI},
	{Name: "AnimatedIcon", Done: true, Go: "AnimatedIcon", Source: OfficialWinUI},
	{Name: "SelectorBar", Done: true, Go: "SelectorBar", Source: OfficialWinUI},
	{Name: "RepeatButton", Done: true, Go: "RepeatButton", Source: OfficialWinUI},
	{Name: "ToggleSplitButton", Done: true, Go: "ToggleSplitButton", Source: OfficialWinUI},
	{Name: "GridView", Done: true, Go: "GridView", Source: OfficialWinUI},
	{Name: "SwipeControl", Done: true, Go: "SwipeControl", Source: OfficialWinUI},
	{Name: "AnimatedVisualPlayer", Done: true, Go: "AnimatedVisualPlayer", Source: OfficialWinUI},
}
