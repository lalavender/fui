package main

import (
	"fmt"

	"github.com/egoist/mygo/ui"

	"fui"
)

// viewboxIllustration is the picture the Viewbox page scales, as the
// original's sample image.
var viewboxIllustration = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 320 180">
<defs><linearGradient id="v" x1="0" y1="0" x2="1" y2="1">
<stop offset="0" stop-color="#0f6cbd"/><stop offset="1" stop-color="#96c0f0"/></linearGradient></defs>
<rect width="320" height="180" rx="12" fill="url(#v)"/>
<circle cx="252" cy="42" r="64" fill="#ffffff" opacity=".14"/>
<circle cx="58" cy="148" r="84" fill="#ffffff" opacity=".1"/>
<path d="M40 122 L108 72 L168 106 L228 58 L284 92" fill="none" stroke="#ffffff" stroke-width="4" stroke-linecap="round" stroke-linejoin="round" opacity=".85"/>
</svg>`))

// init registers the Collections, Layout and Scrolling pages: how each
// control of those groups maps onto this port, and a demo of the ones that
// have a counterpart here.
func init() {
	// Collections.

	registerDemo("flipview", Demo{
		Status: Supported,
		Build: func(c *fui.Context, a *App) ui.Element {
			t := c.Theme
			col := ui.Column(c.Context).Gap(10).Width(680)
			current := ui.Local(col, "flipview", func() int { return 0 })
			frames := []struct{ title, body string }{
				{"Slide one", "The first item of the collection."},
				{"Slide two", "The second item, one flip away."},
				{"Slide three", "The last item; the next arrow stops here."},
			}
			col.Children(func() {
				fui.Caption1(c, "One item at a time; the arrows, the dots and Left/Right move between pages.").
					TextColor(t.C.NeutralForeground2)
				pages := make([]func(), len(frames))
				for i, f := range frames {
					pages[i] = func() {
						fui.Frame(c, func() {
							ui.Column(c.Context).Height(240).Gap(6).Center().Children(func() {
								fui.Title3(c, f.title)
								fui.Body1(c, f.body).TextColor(t.C.NeutralForeground2)
							})
						}).FillWidth()
					}
				}
				fui.FlipView(c, current, pages, fui.FlipViewProps{})
			})
			return col
		},
	})
	registerDemo("gridview", Demo{
		Status: Supported,
		Build: func(c *fui.Context, a *App) ui.Element {
			t := c.Theme
			col := ui.Column(c.Context).Gap(10).Width(680)
			selected := ui.Local(col, "gridview.selected", func() int { return 0 })
			names := []string{"Item 1", "Item 2", "Item 3", "Item 4", "Item 5", "Item 6", "Item 7", "Item 8"}
			col.Children(func() {
				fui.Caption1(c, "A collection in rows and columns; a click chooses one cell.").
					TextColor(t.C.NeutralForeground2)
				fui.GridView(c, len(names), func(i int) {
					ui.Column(c.Context).Gap(4).Children(func() {
						fui.Body1Strong(c, names[i])
						fui.Caption1(c, "Cell").TextColor(t.C.NeutralForeground3)
					})
				}, selected, fui.GridViewProps{Cols: 4, CellWidth: 150, CellHeight: 100})
				fui.Caption1(c, "Selected: "+names[*selected]).TextColor(t.C.NeutralForeground2)
			})
			return col
		},
	})
	registerDemo("itemsrepeater", Demo{
		Status: Equivalent,
		Note:   "Equivalent: fui.List over the toolkit's ui.List, which builds only the rows in view; fui.GridView lays items across. ItemsRepeater's own Layout hooks, such as FlowLayout, are not exposed.",
		Build: func(c *fui.Context, a *App) ui.Element {
			t := c.Theme
			col := ui.Column(c.Context).Gap(10).Width(680)
			names := make([]string, 500)
			for i := range names {
				names[i] = fmt.Sprintf("Message %03d", i+1)
			}
			col.Children(func() {
				fui.Caption1(c, "500 items in a slice of strings; only the rows in view are built.").
					TextColor(t.C.NeutralForeground2)
				fui.List(c, names, fui.ListProps{Height: 200, Label: "Messages"})
			})
			return col
		},
	})
	registerDemo("itemsview", Demo{
		Status: Unavailable,
		Note:   "No ItemsView here: fui.List and fui.GridView show a collection separately, but no control swaps layouts, item invocation and selection modes the way ItemsView does.",
	})
	registerDemo("listview", Demo{
		Status: Equivalent,
		Note:   "Equivalent: fui.List, which is the toolkit's virtualized ui.List with ListProps.Selected for the row chosen; fui.GroupedList adds headers. Drag to reorder is not built in.",
		Build: func(c *fui.Context, a *App) ui.Element {
			t := c.Theme
			col := ui.Column(c.Context).Gap(10).Width(680)
			selected := ui.Local(col, "listview.selected", func() int { return 0 })
			names := make([]string, 40)
			for i := range names {
				names[i] = fmt.Sprintf("Row %d", i+1)
			}
			col.Children(func() {
				fui.Caption1(c, "A vertical list of rows; a click chooses one, and the list scrolls inside its box.").
					TextColor(t.C.NeutralForeground2)
				fui.List(c, names, fui.ListProps{Selected: selected, Height: 200, Label: "Rows"})
				fui.Caption1(c, "Selected: "+names[*selected]).TextColor(t.C.NeutralForeground2)
			})
			return col
		},
	})
	registerDemo("pulltorefresh", Demo{
		Status: Unavailable,
		Note:   "No RefreshContainer here: the toolkit has no pull gesture with a refresh visual, so the closest is a Button beside a ProgressRing.",
	})
	registerDemo("tableview", Demo{
		Status: Supported,
		Build: func(c *fui.Context, a *App) ui.Element {
			t := c.Theme
			col := ui.Column(c.Context).Gap(10).Width(680)
			model := ui.Local(col, "tableview.model", func() fui.TableModel {
				return fui.TableModel{
					Columns: []fui.TableColumn{
						{Header: "Person", Width: 200},
						{Header: "Role"},
						{Header: "Status", Width: 110},
					},
					Rows: [][]string{
						{"Ada Lovelace", "Mathematician", "Active"},
						{"Grace Hopper", "Rear admiral", "Active"},
						{"Alan Turing", "Cryptanalyst", "Away"},
						{"Katherine Johnson", "Computer", "Active"},
						{"Edsger Dijkstra", "Computer scientist", "Inactive"},
					},
				}
			})
			state := ui.Local(col, "tableview.state", func() fui.TableViewState {
				return fui.TableViewState{SortCol: -1, Selected: -1, EditingRow: -1, EditingCol: -1}
			})
			col.Children(func() {
				fui.Caption1(c, "A click on a header sorts the model; a double click edits a cell.").
					TextColor(t.C.NeutralForeground2)
				fui.TableView(c, model, state, fui.TableViewProps{Height: 240, Label: "People", Editable: true})
			})
			return col
		},
	})
	registerDemo("treeview", Demo{
		Status: Supported,
		Build: func(c *fui.Context, a *App) ui.Element {
			t := c.Theme
			col := ui.Column(c.Context).Gap(10).Width(680)
			model := ui.Local(col, "treeview.model", func() fui.TreeModel {
				return fui.TreeModel{Roots: []*fui.TreeModelNode{
					{Label: "Documents", Icon: fui.Folder, Open: true, Children: []*fui.TreeModelNode{
						{Label: "Guide", Icon: fui.Document},
						{Label: "Notes", Icon: fui.Document},
					}},
					{Label: "Projects", Icon: fui.Folder, Children: []*fui.TreeModelNode{
						{Label: "Website"},
						{Label: "Mobile"},
					}},
					{Label: "Archive", Icon: fui.Folder},
				}}
			})
			state := ui.Local(col, "treeview.state", func() fui.TreeViewState {
				return fui.TreeViewState{Checked: map[string]bool{}}
			})
			col.Children(func() {
				fui.Caption1(c, "Nested nodes open with the chevron; the keys also move through them, and the check boxes are per row.").
					TextColor(t.C.NeutralForeground2)
				fui.TreeView(c, model, state, fui.TreeViewProps{ShowLines: true, Checkable: true, Label: "Files"})
			})
			return col
		},
	})

	// Layout.

	registerDemo("border", Demo{
		Status: Equivalent,
		Note:   "Equivalent: fui.Frame draws the face, the hairline border and the rounded corners around its body; a ui.Box does the same by hand.",
		Build: func(c *fui.Context, a *App) ui.Element {
			t := c.Theme
			col := ui.Column(c.Context).Gap(10).Width(680)
			col.Children(func() {
				fui.Caption1(c, "A boundary around content: fui.Frame on the left, a plain ui.Box on the right.").
					TextColor(t.C.NeutralForeground2)
				ui.Row(c.Context).Gap(12).AlignItems(ui.Stretch).Children(func() {
					fui.Frame(c, func() {
						fui.Body1(c, "A Frame around a text block.")
					}).Width(320)
					ui.Column(c.Context).Width(320).Padding(14).Gap(2).Radius(t.R.XLarge).
						Border(1, t.C.BrandStroke1).Background(t.C.BrandBackground2).Children(func() {
						fui.Body1Strong(c, "A Box with a border")
						fui.Caption1(c, "Radius, background and stroke by hand.").TextColor(t.C.NeutralForeground2)
					})
				})
			})
			return col
		},
	})
	registerDemo("canvas", Demo{
		Status: Equivalent,
		Note:   "Equivalent: a ui.Box places children with Absolute offsets in DIPs and paints free shapes in Draw; there is no Canvas with attached left/top properties.",
		Build: func(c *fui.Context, a *App) ui.Element {
			t := c.Theme
			col := ui.Column(c.Context).Gap(10).Width(680)
			col.Children(func() {
				fui.Caption1(c, "Children placed at an absolute offset, and shapes painted in the same box.").
					TextColor(t.C.NeutralForeground2)
				area := ui.Box(c.Context).Width(440).Height(180).Clip().
					Radius(t.R.Medium).Background(t.C.NeutralBackground1).
					Border(1, t.C.NeutralStroke2)
				area.Draw(func(p *ui.Painter, r ui.Rect) {
					p.Fill(ui.Rect{X: r.X + 20, Y: r.Y + 20, W: 180, H: 80}, t.C.BrandBackground, 8)
					p.Fill(ui.Rect{X: r.X + 250, Y: r.Y + 96, W: 160, H: 64}, t.C.NeutralBackground3, 8)
				})
				area.Children(func() {
					ui.Column(c.Context).Absolute().Left(36).Top(36).Gap(2).Children(func() {
						fui.Body1Strong(c, "Painted").TextColor(t.C.BrandText)
						fui.Caption1(c, "Filled in Draw(...)").TextColor(t.C.BrandText)
					})
					ui.Column(c.Context).Absolute().Left(266).Top(112).Gap(2).Children(func() {
						fui.Body1Strong(c, "Placed")
						fui.Caption1(c, "Absolute at 266, 112").TextColor(t.C.NeutralForeground2)
					})
				})
			})
			return col
		},
	})
	registerDemo("expander", Demo{
		Status: Supported,
		Build: func(c *fui.Context, a *App) ui.Element {
			t := c.Theme
			col := ui.Column(c.Context).Gap(10).Width(680)
			open := ui.Local(col, "expander.open", func() bool { return false })
			shown := ui.Local(col, "expander.shown", func() bool { return true })
			hidden := ui.Local(col, "expander.hidden", func() bool { return false })
			col.Children(func() {
				fui.Caption1(c, "A header that opens to show its body; the chevron turns as it does.").
					TextColor(t.C.NeutralForeground2)
				fui.Expander(c, "Advanced options", open, func() {
					fui.Body1(c, "The body shows while the header is open.").TextColor(t.C.NeutralForeground2)
					fui.Checkbox(c, hidden, "Show hidden files")
				}, fui.ExpanderProps{Hint: "Opens to show more controls"})
				fui.Expander(c, "Already open", shown, func() {
					fui.Body1(c, "A second expander starts open.").TextColor(t.C.NeutralForeground2)
				})
			})
			return col
		},
	})
	registerDemo("grid", Demo{
		Status: Equivalent,
		Note:   "Equivalent: ui.Grid with ColumnTracks and RowTracks, a child spanning with ColumnSpan and RowSpan. Tracks are declared on the panel, not on each child as in XAML.",
		Build: func(c *fui.Context, a *App) ui.Element {
			t := c.Theme
			col := ui.Column(c.Context).Gap(10).Width(680)
			col.Children(func() {
				fui.Caption1(c, "Three columns: a fixed 120 DIP sidebar, a share of the room, and a fixed 120 DIP column.").
					TextColor(t.C.NeutralForeground2)
				grid := ui.Grid(c.Context).Gap(8).
					ColumnTracks(ui.Fixed(120), ui.Fr(1), ui.Fixed(120))
				grid.Children(func() {
					for row := 1; row <= 3; row++ {
						for column := 1; column <= 3; column++ {
							cell := ui.Row(c.Context).Height(44).Center().Radius(t.R.Medium).
								Border(1, t.C.NeutralStroke2).Background(t.C.NeutralBackground2)
							cell.Children(func() {
								fui.Body1(c, fmt.Sprintf("Row %d, col %d", row, column))
							})
						}
					}
				})
			})
			return col
		},
	})
	registerDemo("layoutpanel", Demo{
		Status: Unavailable,
		Note:   "No LayoutPanel here: MyGo lays a view out declaratively, and exposes no Layout object an app passes to a panel to measure and arrange its children.",
	})
	registerDemo("relativepanel", Demo{
		Status: Unavailable,
		Note:   "No RelativePanel here: MyGo places children with Row, Column, Grid tracks or Absolute offsets, with no panel that solves relationships such as RightOf or AlignLeftWith.",
	})
	registerDemo("splitview", Demo{
		Status: Equivalent,
		Note:   "Equivalent: fui.SplitLayout splits two panes with a draggable handle, fui.Drawer shows a pane over the content, and NavigationView draws the app's own pane.",
		Build: func(c *fui.Context, a *App) ui.Element {
			t := c.Theme
			col := ui.Column(c.Context).Gap(10).Width(680)
			split := ui.Local(col, "splitview", func() float32 { return 220 })
			pane := func(title, body string) func() {
				return func() {
					ui.Column(c.Context).Padding(12).Gap(4).Children(func() {
						fui.Body1Strong(c, title)
						fui.Caption1(c, body).TextColor(t.C.NeutralForeground2)
					})
				}
			}
			col.Children(func() {
				fui.Caption1(c, "Two panes with a handle between them; drag it, or move it with the arrow keys.").
					TextColor(t.C.NeutralForeground2)
				fui.SplitLayout(c, split, pane("Pane", "Drag the 1 DIP handle to resize."),
					pane("Content", "The pane keeps its width.")).Height(150)
			})
			return col
		},
	})
	registerDemo("stackpanel", Demo{
		Status: Equivalent,
		Note:   "Equivalent: ui.Column stacks children down and ui.Row stacks them across; there is no separate panel type, and the orientation is the choice of container.",
		Build: func(c *fui.Context, a *App) ui.Element {
			t := c.Theme
			col := ui.Column(c.Context).Gap(10).Width(680)
			col.Children(func() {
				fui.Caption1(c, "A horizontal stack is a ui.Row, a vertical one a ui.Column.").
					TextColor(t.C.NeutralForeground2)
				ui.Row(c.Context).Gap(8).Children(func() {
					for i := 1; i <= 3; i++ {
						cell := ui.Column(c.Context).Width(140).Height(40).Center().Radius(t.R.Medium).
							Background(t.C.BrandBackground2)
						cell.Children(func() {
							fui.Body1(c, fmt.Sprintf("Across %d", i))
						})
					}
				})
				ui.Column(c.Context).Gap(8).Children(func() {
					for i := 1; i <= 3; i++ {
						cell := ui.Row(c.Context).Width(240).Height(32).Center().Radius(t.R.Medium).
							Background(t.C.NeutralBackground2)
						cell.Children(func() {
							fui.Body1(c, fmt.Sprintf("Down %d", i))
						})
					}
				})
			})
			return col
		},
	})
	registerDemo("variablesizedwrapgrid", Demo{
		Status: Equivalent,
		Note:   "Equivalent: fui.StaggeredLayout fills balanced columns with cards of any height; a per-child row and column span, as VariableSizedWrapGrid has, is not part of it.",
		Build: func(c *fui.Context, a *App) ui.Element {
			t := c.Theme
			col := ui.Column(c.Context).Gap(10).Width(680)
			lines := []int{1, 3, 2, 4, 2, 1}
			items := make([]func(), len(lines))
			for i, n := range lines {
				items[i] = func() {
					fui.Frame(c, func() {
						ui.Column(c.Context).Gap(2).Children(func() {
							fui.Body1Strong(c, fmt.Sprintf("Card %d", i+1))
							for line := 1; line <= n; line++ {
								fui.Caption1(c, fmt.Sprintf("Line %d", line)).TextColor(t.C.NeutralForeground3)
							}
						})
					})
				}
			}
			col.Children(func() {
				fui.Caption1(c, "Cards of different heights share three columns; each column fills before the next.").
					TextColor(t.C.NeutralForeground2)
				fui.StaggeredLayout(c, items, fui.StaggeredLayoutProps{Columns: 3, ItemWidth: 200})
			})
			return col
		},
	})
	registerDemo("viewbox", Demo{
		Status: Equivalent,
		Note:   "Equivalent: fui.Image with Fit scales a picture into the box it is given, and ui.Element.Scale scales a built view by a fixed factor; nothing measures a view and fits it to its parent.",
		Build: func(c *fui.Context, a *App) ui.Element {
			t := c.Theme
			col := ui.Column(c.Context).Gap(10).Width(680)
			col.Children(func() {
				fui.Caption1(c, "One picture in two boxes: Cover fills and crops, ScaleDown fits inside.").
					TextColor(t.C.NeutralForeground2)
				ui.Row(c.Context).Gap(12).AlignItems(ui.Center).Children(func() {
					fui.Image(c, viewboxIllustration, fui.ImageProps{Width: 200, Height: 110, Fit: ui.Cover})
					fui.Image(c, viewboxIllustration, fui.ImageProps{Width: 320, Height: 110, Fit: ui.ScaleDown})
				})
				fui.Caption1(c, "A built view scales by a fixed factor:").TextColor(t.C.NeutralForeground3)
				ui.Row(c.Context).Gap(8).AlignItems(ui.Center).Height(56).Children(func() {
					ui.Row(c.Context).Gap(4).Padding(6).Radius(t.R.Medium).
						Background(t.C.NeutralBackground2).Scale(1.5, 1.5).Children(func() {
						fui.Caption1(c, "Scaled 150%")
					})
				})
			})
			return col
		},
	})
	registerDemo("wrappanel", Demo{
		Status: Equivalent,
		Note:   "Equivalent: fui.StaggeredLayout wraps items into columns, or the app builds its own rows. MyGo does not measure children while building, so where the line wraps is the app's decision.",
		Build: func(c *fui.Context, a *App) ui.Element {
			t := c.Theme
			col := ui.Column(c.Context).Gap(10).Width(680)
			chips := []string{"Accessibility", "Collections", "Layout", "Scrolling", "Motion", "Text", "Media", "Status"}
			col.Children(func() {
				fui.Caption1(c, "Two rows the app lays out itself; a row of chips wraps where the code says.").
					TextColor(t.C.NeutralForeground2)
				for row := 0; row < 2; row++ {
					ui.Row(c.Context).Gap(8).Children(func() {
						for _, chip := range chips[row*4 : row*4+4] {
							cell := ui.Row(c.Context).Padding(8, 14).Height(32).Center().Radius(t.R.Large).
								Border(1, t.C.NeutralStroke1).Background(t.C.NeutralBackground1)
							cell.Children(func() {
								fui.Caption1(c, chip).TextColor(t.C.NeutralForeground1)
							})
						}
					})
				}
			})
			return col
		},
	})

	// Scrolling.

	registerDemo("annotatedscrollbar", Demo{
		Status: Unavailable,
		Note:   "No AnnotatedScrollBar here: fui.ScrollBar draws a thumb and nothing else, with no annotations or labels to jump between.",
	})
	registerDemo("pagercontrol", Demo{
		Status: Equivalent,
		Note:   "Equivalent: fui.Pagination pages through numbered pages with previous and next buttons, and Editable adds a field to jump to a typed page.",
		Build: func(c *fui.Context, a *App) ui.Element {
			t := c.Theme
			col := ui.Column(c.Context).Gap(10).Width(680)
			page := ui.Local(col, "pagercontrol", func() int { return 0 })
			col.Children(func() {
				fui.Caption1(c, "Numbered pages with previous and next; the field jumps to a typed page.").
					TextColor(t.C.NeutralForeground2)
				fui.Pagination(c, page, fui.PaginationProps{PageCount: 8, Editable: true})
				fui.Caption1(c, fmt.Sprintf("Showing page %d of 8", *page+1)).
					TextColor(t.C.NeutralForeground3)
			})
			return col
		},
	})
	registerDemo("pipspager", Demo{
		Status: Supported,
		Build: func(c *fui.Context, a *App) ui.Element {
			t := c.Theme
			col := ui.Column(c.Context).Gap(10).Width(680)
			page := ui.Local(col, "pipspager", func() int { return 0 })
			col.Children(func() {
				fui.Caption1(c, "A pager for a small collection whose page numbers need not be shown.").
					TextColor(t.C.NeutralForeground2)
				fui.Frame(c, func() {
					ui.Column(c.Context).Gap(4).Children(func() {
						fui.Title3(c, fmt.Sprintf("Page %d of 5", *page+1))
						fui.Body1(c, "The pips show where you are; the arrows move one page.").
							TextColor(t.C.NeutralForeground2)
					})
				}).FillWidth()
				ui.Row(c.Context).Gap(14).AlignItems(ui.Center).Children(func() {
					fui.PipsPager(c, page, 5)
					fui.Caption1(c, fmt.Sprintf("Showing page %d of 5", *page+1)).
						TextColor(t.C.NeutralForeground3)
				})
			})
			return col
		},
	})
	registerDemo("scrollview", Demo{
		Status: Equivalent,
		Note:   "Equivalent: ui.Scroll scrolls its children down, ui.ScrollBoth both ways and ui.ScrollHorizontal across; ScrollView's zoom is not part of them.",
		Build: func(c *fui.Context, a *App) ui.Element {
			t := c.Theme
			col := ui.Column(c.Context).Gap(10).Width(680)
			col.Children(func() {
				fui.Caption1(c, "Content taller than its box scrolls inside it.").
					TextColor(t.C.NeutralForeground2)
				scroll := ui.Scroll(c.Context).Height(180).Radius(t.R.Medium).
					Border(1, t.C.NeutralStroke2)
				scroll.Children(func() {
					ui.Column(c.Context).Gap(6).Padding(10).Children(func() {
						for i := 1; i <= 20; i++ {
							fui.Body1(c, fmt.Sprintf("Row %d of the scrolled content", i))
						}
					})
				})
			})
			return col
		},
	})
	registerDemo("scrollviewer", Demo{
		Status: Equivalent,
		Note:   "Equivalent: ui.Scroll is the toolkit's scroll container, ui.ScrollBoth when the content is wider than the box. Panning maps onto it; zooming does not.",
		Build: func(c *fui.Context, a *App) ui.Element {
			t := c.Theme
			col := ui.Column(c.Context).Gap(10).Width(680)
			col.Children(func() {
				fui.Caption1(c, "Wide content pans both ways inside a fixed box.").
					TextColor(t.C.NeutralForeground2)
				scroll := ui.ScrollBoth(c.Context).Height(180).Radius(t.R.Medium).
					Border(1, t.C.NeutralStroke2)
				scroll.Children(func() {
					ui.Row(c.Context).Gap(8).Padding(10).Children(func() {
						for i := 1; i <= 8; i++ {
							cell := ui.Column(c.Context).Width(180).Height(120).Center().Radius(t.R.Medium).
								Background(t.C.NeutralBackground2)
							cell.Children(func() {
								fui.Body1(c, fmt.Sprintf("Column %d", i))
							})
						}
					})
				})
			})
			return col
		},
	})
	registerDemo("semanticzoom", Demo{
		Status: Unavailable,
		Note:   "No SemanticZoom here: this port has no two-level zoom that switches between a detail view and an overview of the same collection; a Pivot or a SelectorBar can toggle two views by hand.",
	})
}
