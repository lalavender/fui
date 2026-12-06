package main

// Demos for the Menus & toolbars, Navigation, Dialogs & flyouts, Status &
// info and Media pages of the WinUI 3 Gallery.

import (
	"fmt"
	"image"
	"image/color"

	"github.com/egoist/mygo/ui"

	"fui"
)

// appDemoPages lists the pages this file gives a demo.
var appDemoPages = []string{
	"appbarbutton", "appbarseparator", "appbartogglebutton", "commandbar",
	"commandbarflyout", "menubar", "menuflyout", "standarduicommand",
	"swipecontrol", "xamluicommand",
	"breadcrumbbar", "navigationview", "pivot", "selectorbar", "tabview",
	"contentdialog", "flyout", "popup", "teachingtip",
	"infobadge", "infobar", "progressbar", "progressring", "tooltip",
	"animatedvisualplayer", "captureelementpreview", "chart", "image",
	"inkcanvas", "mapcontrol", "mediaplayerelement", "personpicture",
	"sound", "webview2",
}

func init() {
	registerDemo("appbarbutton", Demo{
		Status: Equivalent,
		Note: "There is no AppBarButton here: a command of an app bar is Button " +
			"with AppearanceSubtle and an Icon, or IconButton for one that shows " +
			"its icon alone. Fluent's Button keeps the icon and the label in one " +
			"row instead of stacking them, so a bar of icon-over-label buttons " +
			"needs icons that read at 16 DIPs.",
		Build: func(c *fui.Context, a *App) ui.Element {
			col := demoColumn(c)
			col.Children(func() {
				demoLabel(c, "Commands as subtle buttons, label beside icon")
				ui.Row(c.Context).Gap(4).Children(func() {
					fui.Button(c, "New", fui.ButtonProps{Appearance: fui.AppearanceSubtle, Icon: fui.Add})
					fui.Button(c, "Edit", fui.ButtonProps{Appearance: fui.AppearanceSubtle, Icon: fui.Edit})
					fui.Button(c, "Share", fui.ButtonProps{Appearance: fui.AppearanceSubtle, Icon: fui.Share})
					fui.Button(c, "Delete", fui.ButtonProps{Appearance: fui.AppearanceSubtle, Icon: fui.Delete, Danger: true})
					fui.Button(c, "Locked", fui.ButtonProps{Appearance: fui.AppearanceSubtle, Icon: fui.Lock, Disabled: true})
				})
				demoLabel(c, "Icon alone, named for assistive technology")
				ui.Row(c.Context).Gap(4).Children(func() {
					fui.IconButton(c, fui.Add, "New")
					fui.IconButton(c, fui.Edit, "Edit")
					fui.IconButton(c, fui.Settings, "Settings")
				})
			})
			return col
		},
	})
	registerDemo("appbarseparator", Demo{
		Status: Equivalent,
		Note: "The vertical rule between groups of commands is a 1 DIP Box in " +
			"NeutralStroke2, as the example draws it; Divider and MenuSeparator are " +
			"the horizontal rules between sections of a page or rows of a menu.",
		Build: func(c *fui.Context, a *App) ui.Element {
			col := demoColumn(c)
			col.Children(func() {
				demoLabel(c, "Three groups of commands, two rules between them")
				fui.CommandBar(c, func() {
					fui.Button(c, "New", fui.ButtonProps{Appearance: fui.AppearanceSubtle, Icon: fui.Add})
					fui.Button(c, "Open", fui.ButtonProps{Appearance: fui.AppearanceSubtle, Icon: fui.Folder})
					rule(c, 6)
					fui.Button(c, "Cut", fui.ButtonProps{Appearance: fui.AppearanceSubtle, Icon: fui.Cut})
					fui.Button(c, "Copy", fui.ButtonProps{Appearance: fui.AppearanceSubtle, Icon: fui.Copy})
					fui.Button(c, "Paste", fui.ButtonProps{Appearance: fui.AppearanceSubtle, Icon: fui.Paste})
					rule(c, 6)
					fui.Button(c, "Delete", fui.ButtonProps{Appearance: fui.AppearanceSubtle, Icon: fui.Delete, Danger: true})
				}, fui.ToolbarProps{Label: "File and edit commands"})
			})
			return col
		},
	})
	registerDemo("appbartogglebutton", Demo{
		Status: Equivalent,
		Note: "An AppBarToggleButton is ToggleButton with AppearanceSubtle and an " +
			"Icon: the pressed state comes from the theme, and the label sits beside " +
			"the icon as it does on the Button it is built from.",
		Build: func(c *fui.Context, a *App) ui.Element {
			col := demoColumn(c)
			bold := ui.Local(col, "bold", func() bool { return true })
			italic := ui.Local(col, "italic", func() bool { return false })
			grid := ui.Local(col, "grid", func() bool { return true })
			col.Children(func() {
				ui.Row(c.Context).Gap(4).Children(func() {
					fui.ToggleButton(c, bold, "Bold", fui.ButtonProps{Icon: fui.Edit})
					fui.ToggleButton(c, italic, "Italic", fui.ButtonProps{Icon: fui.Edit})
					fui.ToggleButton(c, grid, "Grid", fui.ButtonProps{Icon: fui.Grid})
					fui.ToggleButton(c, new(bool), "Unavailable", fui.ButtonProps{Icon: fui.Lock, Disabled: true})
				})
				demoLabel(c, fmt.Sprintf("Bold %s, italic %s, grid %s",
					onOff(*bold), onOff(*italic), onOff(*grid)))
			})
			return col
		},
	})
	registerDemo("commandbar", Demo{
		Status: Supported,
		Build: func(c *fui.Context, a *App) ui.Element {
			col := demoColumn(c)
			last := ui.Local(col, "last", func() string { return "" })
			col.Children(func() {
				demoLabel(c, "A bar of commands, with a line under it")
				fui.CommandBar(c, func() {
					fui.Button(c, "Add", fui.ButtonProps{Appearance: fui.AppearancePrimary, Icon: fui.Add})
					fui.Button(c, "Edit", fui.ButtonProps{Appearance: fui.AppearanceSubtle, Icon: fui.Edit})
					fui.Button(c, "Share", fui.ButtonProps{Appearance: fui.AppearanceSubtle, Icon: fui.Share})
					fui.MenuButton(c, "More", []fui.MenuItem{
						{Label: "Duplicate", Icon: fui.Copy, OnSelect: func() { *last = "Duplicate" }},
						{Label: "Rename", Icon: fui.Edit, Shortcut: "F2", OnSelect: func() { *last = "Rename" }},
						{Divider: true},
						{Label: "Delete", Icon: fui.Delete, OnSelect: func() { *last = "Delete" }},
					}, fui.MenuButtonProps{Appearance: fui.AppearanceSubtle})
				}, fui.ToolbarProps{Label: "Actions"})
				demoLabel(c, "The same row without the line is Toolbar")
				fui.Toolbar(c, func() {
					fui.IconButton(c, fui.Checkmark, "Accept")
					fui.IconButton(c, fui.Clock, "Later")
					fui.IconButton(c, fui.Dismiss, "Reject")
				}, fui.ToolbarProps{Label: "Answer"})
				if *last != "" {
					demoLabel(c, "Last command: "+*last)
				}
			})
			return col
		},
	})
	registerDemo("commandbarflyout", Demo{
		Status: Equivalent,
		Note: "CommandBarFlyout has no control here. Its mini toolbar is a Toolbar " +
			"inside a Popover, and its menu half is a MenuButton of MenuItems, as the " +
			"example composes them; a MenuButton alone covers the common case of a " +
			"flyout that is only commands.",
		Build: func(c *fui.Context, a *App) ui.Element {
			col := demoColumn(c)
			open := ui.Local(col, "flyout", func() bool { return false })
			col.Children(func() {
				anchor := fui.Button(c, "Show command bar flyout", fui.ButtonProps{
					OnClick: func() { *open = !*open },
				})
				fui.Popover(c, anchor, open, func() {
					ui.Column(c.Context).Gap(8).Width(240).Children(func() {
						fui.Toolbar(c, func() {
							fui.IconButton(c, fui.Cut, "Cut")
							fui.IconButton(c, fui.Copy, "Copy")
							fui.IconButton(c, fui.Paste, "Paste")
						}, fui.ToolbarProps{Label: "Edit"})
						fui.Divider(c)
						fui.Caption1(c, "The rest of the commands in a menu").
							TextColor(c.Theme.C.NeutralForeground3)
						fui.MenuButton(c, "More", []fui.MenuItem{
							{Label: "Duplicate", Icon: fui.Copy},
							{Label: "Delete", Icon: fui.Delete},
						})
					})
				}, fui.PopoverProps{Width: 280})
				demoLabel(c, "A mini toolbar and a menu over the object they act on.")
			})
			return col
		},
	})
	registerDemo("menubar", Demo{
		Status: Supported,
		Build: func(c *fui.Context, a *App) ui.Element {
			col := demoColumn(c)
			last := ui.Local(col, "last", func() string { return "" })
			grid := ui.Local(col, "grid", func() bool { return true })
			col.Children(func() {
				fui.MenuBar(c, []fui.MenuBarItem{
					{Label: "File", Items: []fui.MenuItem{
						{Label: "New", Icon: fui.Add, Shortcut: "⌘N", OnSelect: func() { *last = "New" }},
						{Label: "Open", Icon: fui.Folder, Shortcut: "⌘O", OnSelect: func() { *last = "Open" }},
						{Label: "Save", Icon: fui.Save, Shortcut: "⌘S", OnSelect: func() { *last = "Save" }},
						{Divider: true},
						{Label: "Export", Submenu: []fui.MenuItem{
							{Label: "PDF", OnSelect: func() { *last = "Export PDF" }},
							{Label: "HTML", OnSelect: func() { *last = "Export HTML" }},
						}},
						{Label: "Print", Disabled: true},
					}},
					{Label: "Edit", Items: []fui.MenuItem{
						{Label: "Undo", Shortcut: "⌘Z", OnSelect: func() { *last = "Undo" }},
						{Label: "Redo", Shortcut: "⇧⌘Z", OnSelect: func() { *last = "Redo" }},
						{Divider: true},
						{Label: "Find", Icon: fui.Search, OnSelect: func() { *last = "Find" }},
					}},
					{Label: "View", Items: []fui.MenuItem{
						{Label: "Grid", Checked: grid, OnSelect: func() { *last = "Grid" }},
						{Label: "List", OnSelect: func() { *last = "List" }},
					}},
					{Label: "Help", Disabled: true},
				})
				if *last == "" {
					demoLabel(c, "Click a title to open its menu; Escape closes it.")
				} else {
					demoLabel(c, "Last command: "+*last)
				}
			})
			return col
		},
	})
	registerDemo("menuflyout", Demo{
		Status: Equivalent,
		Note: "MenuFlyout maps to MenuButton, which opens a list of MenuItems on a " +
			"click: icons, shortcuts, a check item, submenus and a separator all " +
			"carry over. Attach it to any element instead of a button with Menu, " +
			"which opens the same list on a right click.",
		Build: func(c *fui.Context, a *App) ui.Element {
			col := demoColumn(c)
			last := ui.Local(col, "last", func() string { return "" })
			pinned := ui.Local(col, "pinned", func() bool { return true })
			col.Children(func() {
				fui.MenuButton(c, "Show flyout menu", []fui.MenuItem{
					{Label: "Cut", Icon: fui.Cut, Shortcut: "⌘X", OnSelect: func() { *last = "Cut" }},
					{Label: "Copy", Icon: fui.Copy, Shortcut: "⌘C", OnSelect: func() { *last = "Copy" }},
					{Label: "Paste", Icon: fui.Paste, Shortcut: "⌘V", OnSelect: func() { *last = "Paste" }},
					{Divider: true},
					{Label: "Sort by", Submenu: []fui.MenuItem{
						{Label: "Name", OnSelect: func() { *last = "Sort by name" }},
						{Label: "Date modified", OnSelect: func() { *last = "Sort by date" }},
					}},
					{Label: "Pinned", Checked: pinned, OnSelect: func() { *last = "Pinned" }},
					{Label: "Delete", Icon: fui.Delete, Disabled: true},
				})
				if *last == "" {
					demoLabel(c, "A click opens the menu; a choice or Escape closes it.")
				} else {
					demoLabel(c, "Last choice: "+*last)
				}
			})
			return col
		},
	})
	registerDemo("standarduicommand", Demo{
		Status: Guidance,
		Note: "The practice: describe a command once, with its label, icon, " +
			"shortcut and what it runs, and build every control that runs it from " +
			"that description. In Go the description is a struct of a closure and " +
			"its fields; the example wires one command to a button and to a menu row, " +
			"so both say the same thing.",
		Build: func(c *fui.Context, a *App) ui.Element {
			col := demoColumn(c)
			ran := ui.Local(col, "ran", func() string { return "" })
			col.Children(func() {
				save := appCommand{
					label:    "Save",
					icon:     fui.Save,
					shortcut: "⌘S",
					run:      func() { *ran = "Save" },
				}
				demoLabel(c, "One command, built into a button and a menu")
				ui.Row(c.Context).Gap(8).AlignItems(ui.Center).Children(func() {
					fui.Button(c, save.label, save.button())
					fui.MenuBar(c, []fui.MenuBarItem{{
						Label: "File",
						Items: []fui.MenuItem{save.item()},
					}})
				})
				if *ran != "" {
					demoLabel(c, "The command ran: "+*ran)
				}
			})
			return col
		},
	})
	registerDemo("swipecontrol", Demo{
		Status: Supported,
		Note: "Drag a row with the pointer to the left: it reveals its actions and " +
			"stays open past the halfway point, as the WinUI control does.",
		Build: func(c *fui.Context, a *App) ui.Element {
			col := demoColumn(c)
			col.Children(func() {
				demoLabel(c, "Two rows, each with actions behind it")
				for _, row := range []struct{ name, sub string }{
					{"Ada Lovelace", "Design review, 09:30"},
					{"Grace Hopper", "Release notes, 11:00"},
				} {
					row := row
					fui.SwipeControl(c, []fui.SwipeAction{
						{Label: "Pin", Icon: fui.Pin},
						{Label: "Delete", Icon: fui.Delete},
					}, func() {
						ui.Row(c.Context).FillWidth().Height(64).Padding(0, 16).
							Gap(12).AlignItems(ui.Center).Children(func() {
							fui.Avatar(c, row.name)
							ui.Column(c.Context).Gap(2).Children(func() {
								fui.Body1Strong(c, row.name)
								fui.Caption1(c, row.sub).TextColor(c.Theme.C.NeutralForeground3)
							})
						})
					}, fui.SwipeControlProps{})
				}
			})
			return col
		},
	})
	registerDemo("xamluicommand", Demo{
		Status: Guidance,
		Note: "XamlUICommand is a command plus an access key, a description and a " +
			"keyboard accelerator. Here the command is the closure and struct the " +
			"StandardUICommand page shows, the accelerator is a menu row's Shortcut " +
			"or a key bound with fui.NewHotkey, and the description is the anchor's " +
			"Tooltip or Element.Description. There is no command object left to " +
			"bind, which is why this page shows no example of its own.",
	})
	registerDemo("breadcrumbbar", Demo{
		Status: Supported,
		Note: "BreadcrumbBar is kept as Breadcrumb's alias so the WinUI name " +
			"resolves; a click on any but the last item sets the chosen index.",
		Build: func(c *fui.Context, a *App) ui.Element {
			col := demoColumn(c)
			chosen := ui.Local(col, "chosen", func() int { return 2 })
			trail := []string{"Home", "Library", "Components"}
			col.Children(func() {
				fui.BreadcrumbBar(c, trail, chosen, fui.BreadcrumbProps{Label: "Path"})
				demoLabel(c, fmt.Sprintf("Chosen: %s (%d of %d)", trail[*chosen],
					*chosen+1, len(trail)))
			})
			return col
		},
	})
	registerDemo("navigationview", Demo{
		Status: Supported,
		Note: "Content is any builder, so the page beside the pane is the app's " +
			"own; the pane here keeps its rows, its header, its expander and its " +
			"footer in one NavigationState.",
		Build: func(c *fui.Context, a *App) ui.Element {
			box := ui.Box(c.Context).Width(640).Height(320).
				Border(1, c.Theme.C.NeutralStroke1).Radius(c.Theme.R.Large).Clip()
			state := ui.Local(box, "nav", func() fui.NavigationState {
				return fui.NavigationState{
					Current: "home",
					Items: []fui.PaneNode{
						fui.PaneItem{Key: "home", Title: "Home", Icon: fui.Home},
						fui.PaneItem{Key: "activity", Title: "Activity", Icon: fui.Clock, Badge: 2},
						fui.PaneItemExpander{Key: "library", Title: "Library", Icon: fui.Folder,
							Children: []fui.PaneNode{
								fui.PaneItem{Key: "documents", Title: "Documents", Icon: fui.Document},
								fui.PaneItem{Key: "images", Title: "Images", Icon: fui.Grid},
							}},
						fui.PaneItemSeparator{Space: 8},
						fui.PaneItemHeader{Key: "more", Title: "More"},
						fui.PaneItem{Key: "settings", Title: "Settings", Icon: fui.Settings},
					},
					Footer: []fui.PaneNode{
						fui.PaneItem{Key: "account", Title: "Account", Icon: fui.PersonIcon},
					},
				}
			})
			box.Children(func() {
				fui.NavigationView(c, state, fui.NavigationViewProps{
					Title: "Workspace",
					Logo:  fui.Home,
					Content: func(pc *fui.Context) {
						fui.Body1(pc, "Page: "+state.Current)
					},
				})
			})
			return box
		},
	})
	registerDemo("pivot", Demo{
		Status: Supported,
		Build: func(c *fui.Context, a *App) ui.Element {
			col := demoColumn(c)
			chosen := ui.Local(col, "pivot", func() int { return 0 })
			col.Children(func() {
				fui.PivotItems(c, chosen, []fui.PivotItem{
					{Title: "Properties", Body: func() {
						fui.Body1(c, "The properties of the item.")
					}},
					{Title: "History", Body: func() {
						fui.Body1(c, "What changed, and when.")
					}},
					{Title: "Summary", Body: func() {
						fui.Body1(c, "The short version of the page.")
					}},
				})
				demoLabel(c, "The tab row is Tabs; the body under it is the page.")
			})
			return col
		},
	})
	registerDemo("selectorbar", Demo{
		Status: Supported,
		Build: func(c *fui.Context, a *App) ui.Element {
			col := demoColumn(c)
			chosen := ui.Local(col, "selector", func() int { return 1 })
			labels := []string{"All", "Active", "Archived"}
			col.Children(func() {
				fui.SelectorBar(c, chosen, labels)
				fui.Body1(c, "Showing: "+labels[*chosen])
				demoLabel(c, "A click chooses; the arrows, Home and End move from the keyboard.")
			})
			return col
		},
	})
	registerDemo("tabview", Demo{
		Status: Supported,
		Build: func(c *fui.Context, a *App) ui.Element {
			col := demoColumn(c)
			tabs := ui.Local(col, "tabs", func() fui.TabViewState {
				return fui.TabViewState{Tabs: []fui.TabViewTab{
					{Title: "Properties", Closable: true},
					{Title: "History", Closable: true},
				}}
			})
			bodies := []string{"The properties page.", "The history page."}
			for i := range tabs.Tabs {
				i := i
				body := "A new page, added by the plus."
				if i < len(bodies) {
					body = bodies[i]
				}
				tabs.Tabs[i].Body = func() { fui.Body1(c, body) }
			}
			col.Children(func() {
				fui.TabView(c, tabs)
				demoLabel(c, "The plus adds a tab; the close button takes one away.")
			})
			return col
		},
	})
	registerDemo("contentdialog", Demo{
		Status: Supported,
		Build: func(c *fui.Context, a *App) ui.Element {
			col := demoColumn(c)
			open := ui.Local(col, "open", func() bool { return false })
			result := ui.Local(col, "result", func() string { return "" })
			col.Children(func() {
				fui.Button(c, "Show dialog", fui.ButtonProps{OnClick: func() { *open = true }})
				fui.ContentDialog(c, open, fui.ContentDialogProps{
					Title:        "Delete this file?",
					Message:      "The file moves to the trash. You can put it back later.",
					NeutralText:  "Cancel",
					PositiveText: "Delete",
					OnNeutral:    func() { *result = "Cancelled" },
					OnPositive:   func() { *result = "Deleted" },
				})
				if *result != "" {
					demoLabel(c, "Result: "+*result)
				}
			})
			return col
		},
	})
	registerDemo("flyout", Demo{
		Status: Equivalent,
		Note: "Flyout maps to Popover: a panel beside the anchor it is given, " +
			"closed by a press outside it or by Escape. The panel is placed under " +
			"its anchor; WinUI's other placements are not exposed.",
		Build: func(c *fui.Context, a *App) ui.Element {
			col := demoColumn(c)
			open := ui.Local(col, "open", func() bool { return false })
			col.Children(func() {
				anchor := fui.Button(c, "Show flyout", fui.ButtonProps{
					OnClick: func() { *open = !*open },
				})
				fui.Popover(c, anchor, open, func() {
					ui.Column(c.Context).Gap(8).Width(220).Children(func() {
						fui.Body1Strong(c, "Rename this file")
						fui.Caption1(c, "A panel beside its anchor.").
							TextColor(c.Theme.C.NeutralForeground3)
						fui.Button(c, "Rename", fui.ButtonProps{
							Appearance: fui.AppearancePrimary,
							OnClick:    func() { *open = false },
						})
					})
				}, fui.PopoverProps{Width: 260})
			})
			return col
		},
	})
	registerDemo("popup", Demo{
		Status: Supported,
		Note: "Modal dims the window behind the panel and closes it on a press " +
			"outside, as a modal popup does.",
		Build: func(c *fui.Context, a *App) ui.Element {
			col := demoColumn(c)
			open := ui.Local(col, "open", func() bool { return false })
			col.Children(func() {
				anchor := fui.Button(c, "Show popup", fui.ButtonProps{
					OnClick: func() { *open = true },
				})
				fui.Popup(c, open, anchor, func() {
					ui.Column(c.Context).Gap(8).Width(220).Children(func() {
						fui.Body1Strong(c, "A popup panel")
						fui.Caption1(c, "Anchored to its button, closed by a press outside it.").
							TextColor(c.Theme.C.NeutralForeground3)
						fui.Button(c, "Close", fui.ButtonProps{OnClick: func() { *open = false }})
					})
				}, fui.PopupProps{Width: 240})
			})
			return col
		},
	})
	registerDemo("teachingtip", Demo{
		Status: Equivalent,
		Note: "TeachingTip maps to TeachingBubble, which shows the same callout " +
			"with a title, a body, a Got it button and a close button; Coachmark is " +
			"the tip over the pulsing beacon of a target. The tip's tail and " +
			"preferred placement are not exposed.",
		Build: func(c *fui.Context, a *App) ui.Element {
			col := demoColumn(c)
			open := ui.Local(col, "open", func() bool { return false })
			col.Children(func() {
				anchor := fui.Button(c, "Show teaching tip", fui.ButtonProps{
					OnClick: func() { *open = !*open },
				})
				fui.TeachingBubble(c, anchor, open, "Try the theme switch",
					"It flips every token in the window, not one page.")
				demoLabel(c, "Coachmark anchors the same tip to a beacon.")
			})
			return col
		},
	})
	registerDemo("infobadge", Demo{
		Status: Equivalent,
		Note: "InfoBadge maps to CounterBadge for a count, which draws nothing at " +
			"zero as the InfoBadge count form does, and to Badge for a word or a " +
			"status tone; PresenceBadge is the dot.",
		Build: func(c *fui.Context, a *App) ui.Element {
			col := demoColumn(c)
			col.Children(func() {
				demoLabel(c, "Counts")
				ui.Row(c.Context).Gap(10).AlignItems(ui.Center).Children(func() {
					fui.CounterBadge(c, 3)
					fui.CounterBadge(c, 128, fui.CounterBadgeProps{Color: fui.BadgeDanger})
					fui.CounterBadge(c, 0)
				})
				demoLabel(c, "Status tones")
				ui.Row(c.Context).Gap(10).AlignItems(ui.Center).Children(func() {
					fui.Badge(c, "New", fui.BadgeProps{Color: fui.BadgeBrand, Appearance: fui.BadgeTint})
					fui.Badge(c, "Beta", fui.BadgeProps{Color: fui.BadgeNeutral, Appearance: fui.BadgeOutline})
					fui.Badge(c, "Synced", fui.BadgeProps{Color: fui.BadgeSuccess, Appearance: fui.BadgeTint})
					fui.PresenceBadge(c, fui.PresenceOnline)
				})
			})
			return col
		},
	})
	registerDemo("infobar", Demo{
		Status: Supported,
		Build: func(c *fui.Context, a *App) ui.Element {
			col := demoColumn(c)
			dismissed := ui.Local(col, "dismissed", func() bool { return false })
			col.Children(func() {
				fui.InfoBar(c, fui.MessageInfo, "Informational", fui.InfoBarProps{
					Body: "Something happened.",
				})
				fui.InfoBar(c, fui.MessageSuccess, "Success", fui.InfoBarProps{
					Body: "The change was saved.",
				})
				if *dismissed {
					demoLabel(c, "The warning was dismissed.")
				} else {
					fui.InfoBar(c, fui.MessageWarning, "Storage is low", fui.InfoBarProps{
						Body:        "Two gigabytes are left.",
						Dismissible: true,
						OnDismiss:   func() { *dismissed = true },
					})
				}
				fui.InfoBar(c, fui.MessageError, "The upload failed", fui.InfoBarProps{
					Body: "Check the connection.",
					Actions: func() {
						fui.Link(c, "Retry", "https://example.com/retry")
					},
				})
			})
			return col
		},
	})
	registerDemo("progressbar", Demo{
		Status: Supported,
		Build: func(c *fui.Context, a *App) ui.Element {
			col := demoColumn(c)
			value := ui.Local(col, "value", func() float64 { return 0.42 })
			col.Children(func() {
				fui.Slider(c, value, 0, 1, fui.SliderProps{Step: 0.05, ShowValue: true})
				fui.ProgressBar(c, *value, fui.ProgressBarProps{Label: fmt.Sprintf("Uploading, %.0f%%", *value*100), Thickness: 4})
				fui.ProgressBar(c, 0, fui.ProgressBarProps{Indeterminate: true, Label: "Connecting"})
				demoLabel(c, "The slider above is the value of the first bar.")
			})
			return col
		},
	})
	registerDemo("progressring", Demo{
		Status: Supported,
		Build: func(c *fui.Context, a *App) ui.Element {
			col := demoColumn(c)
			value := ui.Local(col, "value", func() float64 { return 0.65 })
			col.Children(func() {
				ui.Row(c.Context).Gap(24).AlignItems(ui.Center).Children(func() {
					fui.ProgressRing(c, *value)
					fui.ProgressRing(c, *value, fui.ProgressRingProps{Size: 64, Thickness: 4})
					fui.ProgressRing(c, 0, fui.ProgressRingProps{Indeterminate: true, Size: 48})
				})
				fui.Slider(c, value, 0, 1, fui.SliderProps{Step: 0.05, ShowValue: true})
				demoLabel(c, "Two determinate rings and one that spins, for work of unknown length.")
			})
			return col
		},
	})
	registerDemo("tooltip", Demo{
		Status: Supported,
		Build: func(c *fui.Context, a *App) ui.Element {
			col := demoColumn(c)
			col.Children(func() {
				demoLabel(c, "Rest the pointer on a control, or focus it, to see its tip")
				ui.Row(c.Context).Gap(12).AlignItems(ui.Center).Children(func() {
					info := fui.IconButton(c, fui.Info, "About")
					fui.Tooltip(c, info, "Shows the build number.")
					button := fui.Button(c, "Hover or focus me")
					fui.Tooltip(c, button, "A tooltip on hover and on focus.")
				})
				demoLabel(c, "A tooltip is also the anchor's description to assistive technology.")
			})
			return col
		},
	})
	registerDemo("animatedvisualplayer", Demo{
		Status: Supported,
		Note: "This player plays frames the app supplies; it does not parse " +
			"Lottie, so an animation is drawn or decoded into bitmaps first.",
		Build: func(c *fui.Context, a *App) ui.Element {
			col := demoColumn(c)
			player := ui.Local(col, "player", func() fui.AnimatedVisualPlayer {
				return fui.AnimatedVisualPlayer{Frames: appFrames, FPS: 4}
			})
			playing := ui.Local(col, "playing", func() bool { return true })
			player.Playing = *playing
			col.Children(func() {
				ui.Row(c.Context).Gap(16).AlignItems(ui.Center).Children(func() {
					fui.PlayAnimatedVisual(c, player,
						fui.AnimatedVisualPlayerProps{Width: 72, Height: 72}).
						Label("A four-frame animation")
					fui.ToggleButton(c, playing, "Playing", fui.ButtonProps{Icon: fui.Play})
					demoLabel(c, fmt.Sprintf("Frame %d of %d", player.Frame+1, len(player.Frames)))
				})
				demoLabel(c, "Four frames at four frames a second, wrapping at the end.")
			})
			return col
		},
	})
	registerDemo("captureelementpreview", Demo{
		Status: Unavailable,
		Note: "There is no camera capture here: the toolkit has no MediaCapture, " +
			"no preview surface and no device enumeration, so a live preview cannot " +
			"be shown. ui.Video plays a decoded file instead, which is not a camera.",
	})
	registerDemo("chart", Demo{
		Status: Supported,
		Build: func(c *fui.Context, a *App) ui.Element {
			col := demoColumn(c)
			col.Children(func() {
				ui.Row(c.Context).Gap(16).Children(func() {
					fui.Chart(c, fui.ChartLine, appChartData,
						fui.ChartProps{Width: 320, Height: 180, Legend: true, ShowGrid: true})
					fui.Chart(c, fui.ChartBar, appChartData,
						fui.ChartProps{Width: 320, Height: 180, Legend: true})
				})
				fui.Chart(c, fui.ChartPie, appChartShare,
					fui.ChartProps{Width: 260, Height: 160, Legend: true})
				demoLabel(c, "One painter draws line, bar and pie charts from ChartData.")
			})
			return col
		},
	})
	registerDemo("image", Demo{
		Status: Supported,
		Note: "An animated GIF is not Image's job here: decode it with " +
			"ui.NewGIFDecoder and show it with ui.Video.",
		Build: func(c *fui.Context, a *App) ui.Element {
			col := demoColumn(c)
			col.Children(func() {
				demoLabel(c, "Cover, the default fit, and contain")
				ui.Row(c.Context).Gap(16).Children(func() {
					fui.Image(c, appDemoSVG, fui.ImageProps{Width: 240, Height: 135})
					fui.Image(c, appDemoSVG, fui.ImageProps{Width: 180, Height: 135, Fit: ui.Contain})
				})
				demoLabel(c, "An SVG parsed once at package level, drawn at any size.")
			})
			return col
		},
	})
	registerDemo("inkcanvas", Demo{
		Status: Unavailable,
		Note: "There is no ink surface and no ink toolbar: the toolkit draws and " +
			"hit-tests elements but keeps no stroke model, so freehand drawing, tool " +
			"selection and saving strokes would all be app code over raw pointer " +
			"events.",
	})
	registerDemo("mapcontrol", Demo{
		Status: Unavailable,
		Note: "There is no map here: the toolkit has no tile provider, no " +
			"geographic projection and no pin layer, so a symbolic map cannot be " +
			"drawn without a map service of the app's own.",
	})
	registerDemo("mediaplayerelement", Demo{
		Status: Equivalent,
		Note: "MediaPlayerElement maps to the toolkit's ui.Video over a " +
			"*ui.VideoPlayer, made by ui.NewVideoPlayer of a decoded file or of a " +
			"system video; it draws into an element as Image does, with Fit, and the " +
			"player carries play, pause, seek, loop and volume. The page has no " +
			"example because the gallery ships no media file, and a video paints " +
			"only while a real window shows it.",
	})
	registerDemo("personpicture", Demo{
		Status: Equivalent,
		Note: "PersonPicture maps to Avatar, which shows initials or a picture in " +
			"a circle at any size, and to Persona, which adds the name, a secondary " +
			"line and the presence dot; Facepile and AvatarGroup are the group forms.",
		Build: func(c *fui.Context, a *App) ui.Element {
			col := demoColumn(c)
			col.Children(func() {
				demoLabel(c, "Avatar, in three sizes")
				ui.Row(c.Context).Gap(12).AlignItems(ui.Center).Children(func() {
					fui.Avatar(c, "Ada Lovelace", fui.AvatarProps{Size: 24})
					fui.Avatar(c, "Ada Lovelace", fui.AvatarProps{Size: 40})
					fui.Avatar(c, "Ada Lovelace", fui.AvatarProps{Size: 64})
				})
				demoLabel(c, "Persona, with presence")
				fui.Persona(c, "Ada Lovelace", "Mathematician",
					fui.PersonaProps{Presence: fui.PresenceOnline})
				fui.Persona(c, "Grace Hopper", "Rear admiral",
					fui.PersonaProps{Presence: fui.PresenceAway})
			})
			return col
		},
	})
	registerDemo("sound", Demo{
		Status: Equivalent,
		Note: "Sound has no control here: the toolkit's audio package decodes and " +
			"plays it, as audio.DecodeSound then sound.NewPlayer(), with Play, Pause, " +
			"Stop, Seek, SetVolume, SetPan, SetSpeed and OnEnd. Nothing draws while " +
			"a sound plays, which is why this page has no example.",
	})
	registerDemo("webview2", Demo{
		Status: Equivalent,
		Note: "WebView2 maps to the toolkit's ui.WebView, which shows a web view " +
			"made by mygo.Window.NewWebView in the element's box, scriptable from Go " +
			"and taking the pointer and the keyboard where it shows. The page has no " +
			"example because a web view is a system view painted under the UI, which " +
			"an in-memory test frame cannot show.",
	})
}

// demoColumn is the column every demo builds in: the card's width, capped
// so a page keeps its examples in one readable measure.
func demoColumn(c *fui.Context) ui.Element {
	return ui.Column(c.Context).FillWidth().MaxWidth(700).Gap(10)
}

// demoLabel is the caption over or under one example.
func demoLabel(c *fui.Context, text string) ui.Element {
	return fui.Caption1(c, text).TextColor(c.Theme.C.NeutralForeground3)
}

// rule draws the vertical line between groups of commands in a bar.
func rule(c *fui.Context, margin float32) {
	e := ui.Box(c.Context).Width(1).Height(20).Background(c.Theme.C.NeutralStroke2)
	e.MarginX(margin)
}

// onOff names a toggle's state in a caption.
func onOff(v bool) string {
	if v {
		return "on"
	}
	return "off"
}

// appCommand is the bundle a WinUI StandardUICommand carries: what a
// command is called, the icon it shows, the shortcut it answers to, and
// what it runs. In Go a closure and these fields are the whole command.
type appCommand struct {
	label    string
	icon     *ui.SVG
	shortcut string
	run      func()
}

// item is the command as a row of a menu.
func (cmd appCommand) item() fui.MenuItem {
	return fui.MenuItem{Label: cmd.label, Icon: cmd.icon, Shortcut: cmd.shortcut, OnSelect: cmd.run}
}

// button is the command as a button.
func (cmd appCommand) button() fui.ButtonProps {
	return fui.ButtonProps{Icon: cmd.icon, OnClick: cmd.run}
}

// appDemoSVG is the picture the Image page shows, parsed once.
var appDemoSVG = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 320 180">
<defs><linearGradient id="sky" x1="0" y1="0" x2="0" y2="1">
<stop offset="0" stop-color="#0f6cbd"/><stop offset="1" stop-color="#b4d6fa"/></linearGradient></defs>
<rect width="320" height="180" rx="10" fill="url(#sky)"/>
<circle cx="252" cy="44" r="26" fill="#ffffff" opacity=".55"/>
<path d="M0 140 L70 96 L128 124 L196 84 L262 112 L320 92 L320 180 L0 180 Z" fill="#0f548c" opacity=".85"/>
<path d="M0 152 L84 120 L150 146 L224 116 L320 140 L320 180 L0 180 Z" fill="#115ea3"/>
</svg>`))

// appChartData is the category data the Chart page draws as a line and as
// bars.
var appChartData = fui.ChartData{
	Labels: []string{"Q1", "Q2", "Q3", "Q4"},
	Series: []fui.ChartSeries{
		{Name: "Revenue", Values: []float64{32, 48, 41, 62}},
		{Name: "Costs", Values: []float64{18, 24, 30, 28}},
	},
}

// appChartShare is the one-series data the Chart page draws as a pie.
var appChartShare = fui.ChartData{
	Labels: []string{"Desktop", "Mobile", "Web"},
	Series: []fui.ChartSeries{{Name: "Share", Values: []float64{52, 33, 15}}},
}

// appFrames draws the four frames the AnimatedVisualPlayer page plays: a
// bar stepping across a brand-colored square.
var appFrames = demoFrames()

func demoFrames() []*ui.Bitmap {
	frames := make([]*ui.Bitmap, 0, 4)
	for i := 0; i < 4; i++ {
		img := image.NewRGBA(image.Rect(0, 0, 32, 32))
		for y := 0; y < 32; y++ {
			for x := 0; x < 32; x++ {
				img.Set(x, y, color.RGBA{R: 15, G: 108, B: 189, A: 255})
			}
		}
		for y := 10; y < 22; y++ {
			for x := 4 + i*6; x < 10+i*6 && x < 32; x++ {
				img.Set(x, y, color.RGBA{R: 255, G: 255, B: 255, A: 255})
			}
		}
		frames = append(frames, ui.NewBitmap(img))
	}
	return frames
}
