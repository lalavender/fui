// Gallery shows every Fluent component of this package in one window: the
// components, their states, and a light and a dark theme.
//
//	go run ./examples/gallery
package main

import (
	"fmt"
	"log"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"fui"
)

type app struct {
	dark bool
	page int

	name  string
	email string
	notes string

	notify  bool
	agree   bool
	plan    int
	volume  float64
	rangeLo float64
	rangeHi float64
	guests  float64
	rating  int
	toggled bool
	toolbar bool

	size   string
	combo  string
	tags   []string
	date   time.Time
	clock  time.Time
	color  ui.Color
	picked ui.Color

	tab   int
	crumb int

	dialog  bool
	drawer  bool
	popover bool
	bubble  bool
	coach   bool
	action  string

	tableRow int
	listRow  int
	treeSel  string
	toasts   []fui.ToastProps
}

var options = []string{"Small", "Medium", "Large"}
var sizes = []fui.SelectOption{
	{Value: "Small", Label: "Small", Secondary: "Fits a toolbar"},
	{Value: "Medium", Label: "Medium", Secondary: "The default size"},
	{Value: "Large", Label: "Large", Secondary: "Fits a dialog"},
}
var people = []string{"Ada Lovelace", "Grace Hopper", "Alan Turing", "Katherine Johnson", "Edsger Dijkstra"}
var swatches = []ui.Color{
	ui.Hex("#0f6cbd"), ui.Hex("#115ea3"), ui.Hex("#0f548c"), ui.Hex("#ebf3fc"),
	ui.Hex("#107c10"), ui.Hex("#bc4b09"), ui.Hex("#b10e1c"), ui.Hex("#616161"),
}

func (a *app) view(c *ui.Context) {
	t := fui.Light()
	if a.dark {
		t = fui.Dark()
	}
	fc := fui.New(c, t)
	ui.Row(fc.Context).Fill().Background(t.C.NeutralBackground2).Children(func() {
		a.sidebar(fc)
		ui.Column(fc.Context).Grow(1).Shrink(1).FillHeight().Children(func() {
			a.topBar(fc)
			ui.Scroll(c).Fill().Children(func() {
				ui.Column(fc.Context).FillWidth().Padding(24, 32).Gap(20).Children(func() {
					ui.Column(fc.Context).FillWidth().MaxWidth(900).Gap(20).Children(func() {
						a.pageContent(fc)
					})
				})
			})
		})
	})
	fui.ToastStack(fc, &a.toasts)
}

func (a *app) sidebar(c *fui.Context) {
	t := c.Theme
	items := []fui.NavItem{
		{Label: "Overview", Icon: fui.Home},
		{Label: "Buttons", Icon: fui.Add},
		{Label: "Fields", Icon: fui.Edit},
		{Label: "Choice", Icon: fui.Checkmark},
		{Label: "Selection", Icon: fui.ChevronDown},
		{Label: "Pickers", Icon: fui.Calendar},
		{Label: "Navigation", Icon: fui.MenuIcon},
		{Label: "Overlays", Icon: fui.Info},
		{Label: "Display", Icon: fui.Person},
		{Label: "Data", Icon: fui.ListIcon},
		{Label: "Feedback", Icon: fui.Warning},
		{Label: "Tokens", Icon: fui.Settings},
	}
	col := ui.Column(c.Context).Width(240).FillHeight().Padding(12, 8).
		Background(t.C.NeutralBackground1).
		BorderWidth(0, 1, 0, 0).BorderColor(t.C.NeutralStroke2)
	col.Children(func() {
		ui.Row(c.Context).Padding(4, 8).Gap(8).AlignItems(ui.Center).Children(func() {
			fui.Title1(c, "Fluent")
			fui.Badge(c, "2", fui.BadgeProps{Color: fui.BadgeBrand, Appearance: fui.BadgeTint})
		})
		fui.Caption1(c, "for MyGo").TextColor(t.C.NeutralForeground3)
		fui.Nav(c, items, &a.page, fui.NavProps{Label: "Components", Footer: func() {
			fui.Caption1(c, "Fluent 2 design tokens").TextColor(t.C.NeutralForeground3)
		}})
	})
}

func (a *app) topBar(c *fui.Context) {
	t := c.Theme
	row := ui.Row(c.Context).Height(56).Padding(0, 24).Gap(12).AlignItems(ui.Center).
		Background(t.C.NeutralBackground1).
		BorderWidth(0, 0, 1, 0).BorderColor(t.C.NeutralStroke2)
	row.Children(func() {
		fui.Subtitle1(c, pageTitles[a.page])
		ui.Spacer(c.Context)
		fui.Switch(c, &a.dark, "Dark theme")
	})
}

func (a *app) pageContent(c *fui.Context) {
	page := pageViews[a.page]
	page(c, a)
}

func section(c *fui.Context, title string, build func()) {
	head := fui.Subtitle1(c, title)
	head.MarginTop(4)
	col := ui.Column(c.Context).FillWidth().Gap(10)
	col.Children(build)
}

func labeled(c *fui.Context, label string, build func()) ui.Element {
	col := ui.Column(c.Context).Gap(4).FillWidth()
	col.Children(func() {
		fui.Caption1(c, label).TextColor(c.Theme.C.NeutralForeground3)
		build()
	})
	return col
}

func newApp() *app {
	return &app{
		name:     "Ada Lovelace",
		email:    "ada@example.com",
		agree:    true,
		notify:   true,
		plan:     1,
		volume:   42,
		rangeLo:  20,
		rangeHi:  70,
		guests:   3,
		rating:   4,
		size:     "Medium",
		tags:     []string{"Design", "Engineering"},
		date:     time.Date(2026, 1, 2, 0, 0, 0, 0, time.Local),
		clock:    time.Date(2026, 1, 2, 9, 30, 0, 0, time.Local),
		color:    ui.Hex("#0f6cbd"),
		picked:   ui.Hex("#107c10"),
		tableRow: 1,
		listRow:  0,
		treeSel:  "Guide",
	}
}

func main() {
	a := newApp()
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:   "Fluent UI for MyGo",
			Width:   1180,
			Height:  820,
			Content: ui.View(a.view),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}

func overviewPage(c *fui.Context, a *app) {
	t := c.Theme
	fui.Display(c, "Fluent UI")
	fui.Body2(c, "The Fluent 2 design system for MyGo's native toolkit: every component, one theme, no webview.").TextColor(t.C.NeutralForeground2)
	ui.Row(c.Context).Gap(12).Children(func() {
		for _, card := range []struct{ value, label string }{
			{"65+", "components"},
			{"2", "themes"},
			{"0", "dependencies"},
		} {
			fui.Card(c, func() {
				ui.Column(c.Context).Gap(2).Children(func() {
					fui.Title2(c, card.value)
					fui.Caption1(c, card.label).TextColor(t.C.NeutralForeground3)
				})
			}, fui.CardProps{NoShadow: true})
		}
	})
	fui.MessageBar(c, fui.MessageInfo, "These pages use the same components an app would, with their real state.", fui.MessageBarProps{})
	fui.Body1(c, "Pick a page on the left. The switch above the pages flips the theme from Fluent light to Fluent dark.")
}

func buttonsPage(c *fui.Context, a *app) {
	t := c.Theme
	fui.Title2(c, "Button")
	fui.Body1(c, "A push button, in the appearances and sizes of Fluent 2.").TextColor(t.C.NeutralForeground2)

	section(c, "Appearances", func() {
		ui.Row(c.Context).Gap(8).Children(func() {
			fui.Button(c, "Primary", fui.ButtonProps{Appearance: fui.AppearancePrimary})
			fui.Button(c, "Secondary")
			fui.Button(c, "Outline", fui.ButtonProps{Appearance: fui.AppearanceOutline})
			fui.Button(c, "Subtle", fui.ButtonProps{Appearance: fui.AppearanceSubtle})
			fui.Button(c, "Transparent", fui.ButtonProps{Appearance: fui.AppearanceTransparent})
		})
	})
	section(c, "Sizes and states", func() {
		ui.Row(c.Context).Gap(8).Children(func() {
			fui.Button(c, "Small", fui.ButtonProps{Size: fui.SizeSmall})
			fui.Button(c, "Medium")
			fui.Button(c, "Large", fui.ButtonProps{Size: fui.SizeLarge})
			fui.Button(c, "Danger", fui.ButtonProps{Danger: true})
			fui.Button(c, "Danger primary", fui.ButtonProps{Appearance: fui.AppearancePrimary, Danger: true})
			fui.Button(c, "Disabled", fui.ButtonProps{Disabled: true})
		})
	})
	section(c, "Icons", func() {
		ui.Row(c.Context).Gap(8).Children(func() {
			fui.Button(c, "Save", fui.ButtonProps{Appearance: fui.AppearancePrimary, Icon: fui.Save})
			fui.Button(c, "Download", fui.ButtonProps{Icon: fui.Download})
			fui.IconButton(c, fui.Settings, "Settings")
			fui.IconButton(c, fui.Share, "Share")
			fui.IconButton(c, fui.Delete, "Delete", fui.ButtonProps{Danger: true, Appearance: fui.AppearanceSubtle})
		})
	})
	section(c, "Compound, toggle and menu", func() {
		ui.Row(c.Context).Gap(8).Children(func() {
			fui.CompoundButton(c, "Upload", "Send a file from this Mac", fui.ButtonProps{Icon: fui.Upload})
			fui.CompoundButton(c, "Create", "Start a new document", fui.ButtonProps{Icon: fui.Add, Disabled: true})
		})
		ui.Row(c.Context).Gap(8).Children(func() {
			fui.ToggleButton(c, &a.toggled, "Bold")
			fui.ToggleButton(c, &a.toolbar, "Grid", fui.ButtonProps{Icon: fui.Grid})
			fui.MenuButton(c, "More", menuItems(a))
			fui.SplitButton(c, "Save", func() { a.action = "Saved" }, menuItems(a), fui.MenuButtonProps{Appearance: fui.AppearancePrimary})
		})
		if a.action != "" {
			fui.Caption1(c, "Last action: "+a.action).TextColor(t.C.NeutralForeground3)
		}
	})
}

func menuItems(a *app) []fui.MenuItem {
	return []fui.MenuItem{
		{Label: "Save", Icon: fui.Save, Shortcut: "⌘S", OnSelect: func() { a.action = "Save" }},
		{Label: "Save as…", OnSelect: func() { a.action = "Save as…" }},
		{Divider: true, Label: ""},
		{Label: "Share", Icon: fui.Share, Submenu: []fui.MenuItem{
			{Label: "Copy link", OnSelect: func() { a.action = "Copy link" }},
			{Label: "Email", OnSelect: func() { a.action = "Email" }},
		}},
		{Label: "Delete", Icon: fui.Delete, Disabled: true},
	}
}

func fieldsPage(c *fui.Context, a *app) {
	t := c.Theme
	fui.Title2(c, "Fields")
	fui.Body1(c, "Text fields with labels, hints and validation, and the fieldset that groups them.").TextColor(t.C.NeutralForeground2)

	section(c, "Text fields", func() {
		fui.Field(c, "Name", func() ui.Element {
			return fui.Input(c, &a.name, fui.InputProps{Placeholder: "Ada Lovelace"})
		}, fui.FieldProps{Required: true, Hint: "As it appears on your ID."})
		fui.Field(c, "Email", func() ui.Element {
			return fui.Input(c, &a.email, fui.InputProps{Placeholder: "ada@example.com", Before: fui.Mail, Invalid: true})
		}, fui.FieldProps{Message: "Enter a valid email address.", Level: fui.MessageError})
		fui.Field(c, "Notes", func() ui.Element {
			return fui.Textarea(c, &a.notes, fui.InputProps{Placeholder: "Anything else?"})
		}, fui.FieldProps{Hint: "Markdown is supported."})
	})
	section(c, "More field states", func() {
		ui.Row(c.Context).Gap(12).Children(func() {
			labeled(c, "With an icon after", func() {
				fui.Input(c, &a.email, fui.InputProps{Placeholder: "Search people", After: fui.Person})
			}).Width(280)
			labeled(c, "Read-only", func() {
				fui.Input(c, &a.name, fui.InputProps{ReadOnly: true})
			}).Width(280)
			labeled(c, "Disabled", func() {
				fui.Input(c, &a.email, fui.InputProps{Disabled: true})
			}).Width(280)
		})
	})
}

func choicePage(c *fui.Context, a *app) {
	t := c.Theme
	fui.Title2(c, "Choice")
	fui.Body1(c, "Check boxes, radio buttons, switches, sliders, steppers and stars.").TextColor(t.C.NeutralForeground2)

	section(c, "Check boxes and switches", func() {
		fui.Checkbox(c, &a.agree, "I agree to the terms of service")
		fui.Checkbox(c, &a.notify, "Email me about updates")
		fui.Checkbox(c, &a.toolbar, "Disabled choice", fui.CheckboxProps{Disabled: true})
		fui.Switch(c, &a.notify, "Send notifications")
		fui.Switch(c, &a.agree, "Unavailable switch", fui.SwitchProps{Disabled: true})
	})
	section(c, "Radio group", func() {
		plans := []fui.RadioOption[int]{
			{Value: 0, Label: "Free", Hint: "For personal projects"},
			{Value: 1, Label: "Pro", Hint: "For small teams"},
			{Value: 2, Label: "Enterprise", Hint: "For organizations"},
		}
		fui.RadioGroup(c, &a.plan, plans, fui.RadioGroupProps{})
	})
	section(c, "Sliders", func() {
		ui.Row(c.Context).Gap(24).Children(func() {
			col := ui.Column(c.Context).Gap(12).Width(360)
			col.Children(func() {
				labeled(c, "Volume", func() {
					fui.Slider(c, &a.volume, 0, 100, fui.SliderProps{ShowValue: true})
				})
				labeled(c, "Range", func() {
					fui.RangeSlider(c, &a.rangeLo, &a.rangeHi, 0, 100, fui.SliderProps{})
				})
			})
			labeled(c, "Guests", func() {
				fui.SpinButton(c, &a.guests, 1, 20, fui.SpinButtonProps{Step: 1, Suffix: "people"}).Width(200)
			}).Width(220)
		})
	})
	section(c, "Rating", func() {
		fui.Rating(c, &a.rating, 5, fui.RatingProps{Label: "Rating"})
		fui.Caption1(c, fmt.Sprintf("%d out of 5", a.rating)).TextColor(t.C.NeutralForeground3)
	})
}

func selectionPage(c *fui.Context, a *app) {
	t := c.Theme
	fui.Title2(c, "Selection")
	fui.Body1(c, "List boxes, tags, comboboxes and a search field.").TextColor(t.C.NeutralForeground2)

	section(c, "List boxes", func() {
		ui.Row(c.Context).Gap(12).Children(func() {
			fui.Field(c, "Size", func() ui.Element {
				return fui.Select(c, &a.size, options, fui.SelectProps{})
			}, fui.FieldProps{Hint: "A list box of plain options."}).Width(250)
			fui.Field(c, "Plan", func() ui.Element {
				return fui.Dropdown(c, &a.size, sizes, fui.SelectProps{})
			}, fui.FieldProps{Hint: "Options with a second line."}).Width(250)
			fui.Field(c, "Combobox", func() ui.Element {
				return fui.Combobox(c, &a.combo, options, fui.ComboboxProps{Placeholder: "Type to filter"})
			}, fui.FieldProps{Hint: "Type, then choose."}).Width(250)
		})
	})
	section(c, "Tags", func() {
		fui.TagGroup(c, a.tags, fui.TagGroupProps{Label: "Topics"})
		fui.Field(c, "Topics", func() ui.Element {
			return fui.TagPicker(c, &a.tags, fui.TagPickerProps{Placeholder: "Add a topic", Suggestions: []string{"Design", "Engineering", "Research", "Marketing"}})
		}, fui.FieldProps{Hint: "Enter adds a tag."})
	})
	section(c, "Search", func() {
		fui.SearchBox(c, &a.notes, fui.SearchBoxProps{Placeholder: "Search components"})
	})
}

func pickersPage(c *fui.Context, a *app) {
	t := c.Theme
	fui.Title2(c, "Pickers")
	fui.Body1(c, "Dates, times and colors.").TextColor(t.C.NeutralForeground2)

	section(c, "Date and time", func() {
		ui.Row(c.Context).Gap(12).Children(func() {
			fui.Field(c, "Due date", func() ui.Element {
				return fui.DatePicker(c, &a.date, fui.DatePickerProps{})
			}, fui.FieldProps{Hint: a.date.Format("Monday, Jan 2, 2006")}).Width(250)
			fui.Field(c, "Starts at", func() ui.Element {
				return fui.TimePicker(c, &a.clock, fui.TimePickerProps{})
			}, fui.FieldProps{Hint: a.clock.Format("3:04 PM")}).Width(250)
		})
	})
	section(c, "Color", func() {
		ui.Row(c.Context).Gap(20).Children(func() {
			labeled(c, "Color picker", func() {
				fui.ColorPicker(c, &a.color, fui.ColorPickerProps{Label: "Brand color", Colors: swatches})
			}).Width(240)
			labeled(c, "Swatches", func() {
				fui.SwatchColorPicker(c, &a.picked, swatches, fui.SwatchColorPickerProps{Label: "Accent", Columns: 4})
			}).Width(240)
		})
	})
}

func navigationPage(c *fui.Context, a *app) {
	t := c.Theme
	fui.Title2(c, "Navigation")
	fui.Body1(c, "Tabs, breadcrumbs, links, accordions and bars.").TextColor(t.C.NeutralForeground2)

	section(c, "Tabs", func() {
		fui.Tabs(c, &a.tab, []string{"Overview", "Activity", "Settings"}, fui.TabsProps{})
		pills := fui.Tabs(c, &a.tab, []string{"Day", "Week", "Month"}, fui.TabsProps{Appearance: fui.TabsPills})
		pills.Width(360)
		fui.Caption1(c, fmt.Sprintf("Tab %d chosen", a.tab)).TextColor(t.C.NeutralForeground3)
	})
	section(c, "Breadcrumb and link", func() {
		fui.Breadcrumb(c, []string{"Home", "Library", "Components"}, &a.crumb, fui.BreadcrumbProps{Label: "Path"})
		fui.Link(c, "Fluent 2 design tokens", "https://fluent2.microsoft.design/design-tokens", fui.LinkProps{External: true})
	})
	section(c, "Accordion", func() {
		fui.Accordion(c, []fui.AccordionItem{
			{Title: "What is Fluent 2?", Body: func() {
				fui.Body1(c, "A design system from Microsoft, shared across its products.")
			}},
			{Title: "Is it themed?", Body: func() {
				fui.Body1(c, "Yes: every component reads the theme's colors, radii and type.")
			}},
			{Title: "Where do the tokens come from?", Body: func() {
				fui.Body1(c, "Fluent 2's web light and dark palettes, resolved in Go.")
			}},
		}, fui.AccordionProps{Multiple: true})
	})
	section(c, "Bars", func() {
		fui.Toolbar(c, func() {
			fui.IconButton(c, fui.Checkmark, "Bold")
			fui.IconButton(c, fui.Grid, "Grid")
			fui.IconButton(c, fui.ListIcon, "List")
			fui.Button(c, "Share", fui.ButtonProps{Appearance: fui.AppearanceSubtle, Icon: fui.Share})
		}, fui.ToolbarProps{Label: "View"})
		fui.CommandBar(c, func() {
			fui.Button(c, "New", fui.ButtonProps{Appearance: fui.AppearancePrimary, Icon: fui.Add})
			fui.Button(c, "Edit", fui.ButtonProps{Appearance: fui.AppearanceSubtle, Icon: fui.Edit})
			fui.Button(c, "Delete", fui.ButtonProps{Appearance: fui.AppearanceSubtle, Icon: fui.Delete, Danger: true})
		}, fui.ToolbarProps{Label: "Actions"})
	})
}

func overlaysPage(c *fui.Context, a *app) {
	t := c.Theme
	fui.Title2(c, "Overlays")
	fui.Body1(c, "Dialogs, drawers, popovers, menus, tips and teaching bubbles.").TextColor(t.C.NeutralForeground2)

	section(c, "Surfaces", func() {
		ui.Row(c.Context).Gap(8).Children(func() {
			fui.Button(c, "Open dialog", fui.ButtonProps{OnClick: func() { a.dialog = true }})
			fui.Button(c, "Open drawer", fui.ButtonProps{OnClick: func() { a.drawer = true }})
			anchor := fui.Button(c, "Open popover", fui.ButtonProps{OnClick: func() { a.popover = !a.popover }})
			fui.Popover(c, anchor, &a.popover, func() {
				ui.Column(c.Context).Gap(4).Width(220).Children(func() {
					fui.Body1Strong(c, "Popover")
					fui.Caption1(c, "A panel beside its anchor.").TextColor(t.C.NeutralForeground3)
				})
			}, fui.PopoverProps{})
			tip := fui.IconButton(c, fui.Info, "About")
			fui.Tooltip(c, tip, "A tooltip on hover and focus.")
		})
	})
	section(c, "Menus", func() {
		ui.Row(c.Context).Gap(8).Children(func() {
			fui.MenuButton(c, "Menu", menuItems(a))
			fui.SplitButton(c, "Publish", func() { a.action = "Published" }, menuItems(a), fui.MenuButtonProps{Appearance: fui.AppearancePrimary})
			card := fui.Card(c, func() {
				ui.Column(c.Context).Gap(2).Children(func() {
					fui.Body1Strong(c, "Right-click this card")
					fui.Caption1(c, "For a context menu.").TextColor(t.C.NeutralForeground3)
				})
			}, fui.CardProps{NoShadow: true})
			fui.ContextMenu(c, card, menuItems(a))
		})
	})
	section(c, "Teaching", func() {
		ui.Row(c.Context).Gap(8).Children(func() {
			anchor := fui.Button(c, "Teaching bubble", fui.ButtonProps{OnClick: func() { a.bubble = !a.bubble }})
			fui.TeachingBubble(c, anchor, &a.bubble, "Try the theme switch", "It flips every token in the window, not a page.")
			beacon := fui.Button(c, "Coachmark", fui.ButtonProps{OnClick: func() { a.coach = !a.coach }})
			fui.Coachmark(c, beacon, &a.coach, "New here?", "Start with the Overview page.")
		})
	})
	section(c, "Toasts", func() {
		ui.Row(c.Context).Children(func() {
			fui.Button(c, "Show a toast", fui.ButtonProps{OnClick: func() {
				a.toasts = append(a.toasts, fui.ToastProps{
					Title: "Meeting in 5 minutes",
					Body:  "Design review, in the small room.",
					Level: fui.MessageInfo,
					OnDismiss: func() {
						if len(a.toasts) > 0 {
							a.toasts = a.toasts[1:]
						}
					},
				})
			}})
		})
		fui.Caption1(c, "The toast stack is pinned to the window's bottom right.").TextColor(t.C.NeutralForeground3)
	})

	fui.Dialog(c, &a.dialog, "Rename this file", func() {
		fui.Body1(c, "The name appears in Finder and in the app.")
		fui.Field(c, "Name", func() ui.Element {
			return fui.Input(c, &a.name, fui.InputProps{})
		}, fui.FieldProps{})
		ui.Row(c.Context).Gap(8).Justify(ui.End).Children(func() {
			fui.Button(c, "Cancel", fui.ButtonProps{OnClick: func() { a.dialog = false }})
			fui.Button(c, "Save", fui.ButtonProps{Appearance: fui.AppearancePrimary, OnClick: func() { a.dialog = false }})
		})
	}, fui.DialogProps{Subtitle: "Unsaved changes are kept."})

	fui.Drawer(c, &a.drawer, "Details", func() {
		for _, row := range []struct{ k, v string }{
			{"Kind", "Document"}, {"Size", "24 KB"}, {"Modified", "Today, 09:30"},
		} {
			ui.Row(c.Context).Gap(8).Children(func() {
				fui.Caption1(c, row.k).Width(90).TextColor(t.C.NeutralForeground3)
				fui.Body1(c, row.v)
			})
		}
	}, fui.DrawerProps{})
}

func displayPage(c *fui.Context, a *app) {
	t := c.Theme
	fui.Title2(c, "Display")
	fui.Body1(c, "People, badges, cards, pictures and loading placeholders.").TextColor(t.C.NeutralForeground2)

	section(c, "Avatars and personas", func() {
		ui.Row(c.Context).Gap(12).AlignItems(ui.Center).Children(func() {
			for _, size := range []float32{24, 32, 40, 56} {
				fui.Avatar(c, "Ada Lovelace", fui.AvatarProps{Size: size})
			}
			fui.Facepile(c, people, fui.FacepileProps{})
		})
		ui.Row(c.Context).Gap(24).Children(func() {
			fui.Persona(c, "Ada Lovelace", "Mathematician", fui.PersonaProps{Presence: fui.PresenceOnline})
			fui.Persona(c, "Grace Hopper", "Rear admiral", fui.PersonaProps{Presence: fui.PresenceAway})
			fui.Persona(c, "Alan Turing", "Cryptanalyst", fui.PersonaProps{Presence: fui.PresenceBusy})
		})
	})
	section(c, "Badges", func() {
		ui.Row(c.Context).Gap(8).Children(func() {
			fui.Badge(c, "Filled", fui.BadgeProps{Color: fui.BadgeBrand})
			fui.Badge(c, "Tint", fui.BadgeProps{Color: fui.BadgeBrand, Appearance: fui.BadgeTint})
			fui.Badge(c, "Outline", fui.BadgeProps{Color: fui.BadgeBrand, Appearance: fui.BadgeOutline})
			fui.Badge(c, "Success", fui.BadgeProps{Color: fui.BadgeSuccess, Appearance: fui.BadgeTint})
			fui.Badge(c, "Warning", fui.BadgeProps{Color: fui.BadgeWarning, Appearance: fui.BadgeTint})
			fui.Badge(c, "Danger", fui.BadgeProps{Color: fui.BadgeDanger})
			fui.CounterBadge(c, 12)
			fui.CounterBadge(c, 3, fui.CounterBadgeProps{Color: fui.BadgeDanger})
		})
		ui.Row(c.Context).Gap(10).AlignItems(ui.Center).Children(func() {
			for _, p := range []fui.Presence{fui.PresenceOnline, fui.PresenceAway, fui.PresenceBusy, fui.PresenceOffline} {
				fui.PresenceBadge(c, p)
			}
			fui.Caption1(c, "Available, away, busy, offline").TextColor(t.C.NeutralForeground3)
		})
	})
	section(c, "Cards", func() {
		ui.Row(c.Context).Gap(12).Children(func() {
			fui.Card(c, func() {
				ui.Column(c.Context).Gap(4).Width(200).Children(func() {
					fui.Caption1(c, "RELEASE").TextColor(t.C.NeutralForeground3)
					fui.Subtitle2(c, "Fluent 2 tokens")
					fui.Body1(c, "Light and dark, resolved in Go.").TextColor(t.C.NeutralForeground3)
					fui.Link(c, "Open the guide", "https://fluent2.microsoft.design/")
				})
			}, fui.CardProps{Interactive: true})
			fui.Card(c, func() {
				ui.Column(c.Context).Gap(4).Width(200).Children(func() {
					fui.Caption1(c, "SELECTED").TextColor(t.C.NeutralForeground3)
					fui.Subtitle2(c, "Chosen card")
					fui.Body1(c, "A 2px brand border marks it.").TextColor(t.C.NeutralForeground3)
				})
			}, fui.CardProps{Selected: true, NoShadow: true})
		})
	})
	section(c, "Image and placeholders", func() {
		ui.Row(c.Context).Gap(16).Children(func() {
			fui.Image(c, illustration, fui.ImageProps{Width: 240, Height: 135, Radius: 8})
			ui.Column(c.Context).Gap(8).Width(260).Children(func() {
				fui.Skeleton(c, fui.SkeletonProps{Height: 12})
				fui.Skeleton(c, fui.SkeletonProps{Width: 200, Height: 12})
				fui.Shimmer(c, fui.ShimmerProps{Lines: 2})
			})
		})
	})
}

func dataPage(c *fui.Context, a *app) {
	t := c.Theme
	fui.Title2(c, "Data")
	fui.Body1(c, "A table, lists and a tree.").TextColor(t.C.NeutralForeground2)

	section(c, "Table", func() {
		fui.Table(c, []fui.TableColumn{
			{Header: "Name", Width: 220},
			{Header: "Role"},
			{Header: "Status"},
		}, [][]string{
			{"Ada Lovelace", "Mathematician", "Active"},
			{"Grace Hopper", "Rear admiral", "Active"},
			{"Alan Turing", "Cryptanalyst", "Away"},
			{"Katherine Johnson", "Computer", "Active"},
			{"Edsger Dijkstra", "Computer scientist", "Inactive"},
		}, fui.TableProps{Selected: &a.tableRow, Height: 260, Label: "People"})
	})
	section(c, "Lists", func() {
		ui.Row(c.Context).Gap(16).Children(func() {
			fui.List(c, []string{"Inbox", "Drafts", "Sent", "Archive"}, fui.ListProps{Selected: &a.listRow, Height: 180, Label: "Mailboxes"}).Width(380)
			fui.GroupedList(c, []fui.ListGroup{
				{Header: "Today", Items: []string{"Design review", "Standup"}},
				{Header: "Tomorrow", Items: []string{"Release", "Retro"}},
			}, fui.ListProps{Height: 180}).Width(380)
		})
	})
	section(c, "Tree", func() {
		fui.Tree(c, []fui.TreeNode{
			{Label: "Documents", Icon: fui.Folder, Children: []fui.TreeNode{
				{Label: "Guide", Icon: fui.Document},
				{Label: "Notes", Icon: fui.Document},
			}},
			{Label: "Projects", Icon: fui.Folder, Children: []fui.TreeNode{
				{Label: "Website", Icon: fui.Folder},
				{Label: "Mobile", Icon: fui.Folder},
			}},
			{Label: "Archive", Icon: fui.Folder},
		}, fui.TreeProps{Selected: &a.treeSel, Label: "Files"})
	})
}

func feedbackPage(c *fui.Context, a *app) {
	t := c.Theme
	fui.Title2(c, "Feedback")
	fui.Body1(c, "Bars, progress, spinners, shimmers and hints.").TextColor(t.C.NeutralForeground2)

	section(c, "Message bars", func() {
		fui.MessageBar(c, fui.MessageInfo, "A new version is ready to install.", fui.MessageBarProps{})
		fui.MessageBar(c, fui.MessageSuccess, "Your changes were saved.", fui.MessageBarProps{})
		fui.MessageBar(c, fui.MessageWarning, "Your session ends in five minutes.", fui.MessageBarProps{
			Actions: func() { fui.Link(c, "Stay signed in", "https://example.com") },
		})
		fui.MessageBar(c, fui.MessageError, "The upload failed.", fui.MessageBarProps{Dismissible: true, OnDismiss: func() { a.action = "dismissed" }})
	})
	section(c, "Progress", func() {
		fui.ProgressBar(c, 0.42, fui.ProgressBarProps{Label: "Uploading, 42%"})
		fui.ProgressBar(c, 0, fui.ProgressBarProps{Indeterminate: true, Label: "Connecting"})
		ui.Row(c.Context).Gap(16).AlignItems(ui.Center).Children(func() {
			fui.Spinner(c, fui.SpinnerProps{Label: "Loading"})
			fui.Spinner(c, fui.SpinnerProps{Size: 32})
			fui.Caption1(c, "Spinners turn a brand arc over a muted ring.").TextColor(t.C.NeutralForeground3)
		})
	})
	section(c, "Hints", func() {
		fui.InfoLabel(c, "Storage", "Files count toward your team's plan.")
		fui.Fieldset(c, "Notifications", func() {
			fui.Checkbox(c, &a.notify, "Product updates")
			fui.Checkbox(c, &a.agree, "Weekly summary")
			fui.Switch(c, &a.toolbar, "Mentions")
		}, fui.FieldsetProps{Hint: "Choose what reaches your inbox."})
	})
}

func tokensPage(c *fui.Context, a *app) {
	t := c.Theme
	fui.Title2(c, "Tokens")
	fui.Body1(c, "The Fluent 2 tokens every component draws with, as the current theme resolves them.").TextColor(t.C.NeutralForeground2)

	section(c, "Colors", func() {
		type swatch struct {
			name string
			c    ui.Color
		}
		groups := [][]swatch{
			{{"foreground1", t.C.NeutralForeground1}, {"foreground2", t.C.NeutralForeground2}, {"foreground3", t.C.NeutralForeground3}, {"disabled", t.C.NeutralForegroundDisabled}},
			{{"background1", t.C.NeutralBackground1}, {"background2", t.C.NeutralBackground2}, {"background3", t.C.NeutralBackground3}, {"stroke1", t.C.NeutralStroke1}},
			{{"brand", t.C.BrandBackground}, {"brand hover", t.C.BrandBackgroundHover}, {"brand fg", t.C.BrandForeground1}, {"brand bg2", t.C.BrandBackground2}},
			{{"danger", t.C.DangerForeground}, {"warning", t.C.WarningForeground}, {"success", t.C.SuccessForeground}, {"info", t.C.InfoForeground}},
		}
		for _, group := range groups {
			ui.Row(c.Context).Gap(8).Children(func() {
				for _, s := range group {
					ui.Column(c.Context).Gap(4).Width(120).Children(func() {
						ui.Box(c.Context).Height(40).FillWidth().Radius(t.R.Medium).
							Border(1, t.C.NeutralStroke2).Background(s.c)
						fui.Caption2(c, s.name).TextColor(t.C.NeutralForeground3)
					})
				}
			})
		}
	})
	section(c, "Type", func() {
		ui.Column(c.Context).Gap(6).Children(func() {
			fui.Display(c, "Display 68")
			fui.Title3(c, "Title 32")
			fui.Title2(c, "Title 28")
			fui.Title1(c, "Title 20")
			fui.Subtitle2(c, "Subtitle 16")
			fui.Body2(c, "Body2 16 · The quick brown fox jumps over the lazy dog.")
			fui.Body1(c, "Body1 14 · The quick brown fox jumps over the lazy dog.")
			fui.Caption1(c, "Caption1 12 · The quick brown fox jumps over the lazy dog.").TextColor(t.C.NeutralForeground3)
		})
	})
	section(c, "Shape", func() {
		ui.Row(c.Context).Gap(12).Children(func() {
			for _, r := range []struct {
				name string
				v    float32
			}{{"medium 4", t.R.Medium}, {"large 6", t.R.Large}, {"xlarge 8", t.R.XLarge}} {
				ui.Column(c.Context).Gap(4).Children(func() {
					ui.Box(c.Context).Size(72, 48).Radius(r.v).Background(t.C.BrandBackground2).
						Border(1, t.C.BrandStroke2)
					fui.Caption1(c, r.name).TextColor(t.C.NeutralForeground3)
				})
			}
			ui.Column(c.Context).Gap(4).Children(func() {
				sh := ui.Box(c.Context).Size(72, 48).Radius(t.R.Medium).Background(t.C.NeutralBackground1)
				t.Shadow(sh, 16)
				fui.Caption1(c, "shadow 16").TextColor(t.C.NeutralForeground3)
			})
		})
	})
}

var illustration = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 320 180">
<defs><linearGradient id="g" x1="0" y1="0" x2="1" y2="1">
<stop offset="0" stop-color="#0f6cbd"/><stop offset="1" stop-color="#96c0f0"/></linearGradient></defs>
<rect width="320" height="180" rx="12" fill="url(#g)"/>
<circle cx="250" cy="40" r="70" fill="#ffffff" opacity=".12"/>
<circle cx="60" cy="150" r="90" fill="#ffffff" opacity=".08"/>
<path d="M40 120 L110 70 L170 105 L230 55 L285 90" fill="none" stroke="#ffffff" stroke-width="4" stroke-linecap="round" stroke-linejoin="round" opacity=".85"/>
</svg>`))

var pageTitles = []string{
	"Overview", "Button", "Fields", "Choice", "Selection", "Pickers",
	"Navigation", "Overlays", "Display", "Data", "Feedback", "Tokens",
}

var pageViews = []func(*fui.Context, *app){
	overviewPage, buttonsPage, fieldsPage, choicePage, selectionPage, pickersPage,
	navigationPage, overlaysPage, displayPage, dataPage, feedbackPage, tokensPage,
}
