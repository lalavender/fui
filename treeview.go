package fui

import (
	"strconv"

	"github.com/egoist/mygo/ui"
)

// TreeViewProps change how a tree view looks or acts. The zero value is a
// plain tree without lines or check boxes.
type TreeViewProps struct {
	// ShowLines draws a NeutralStroke3 line under each level of depth.
	ShowLines bool
	// Checkable puts a check box on every row, toggling the state's
	// Checked map by node label.
	Checkable bool
	// Label names the tree for assistive technology.
	Label string
}

// TreeViewState is what a tree view shows of its model: the label of the
// node chosen, and the nodes checked, by label. The caller owns it.
type TreeViewState struct {
	// Selected is the label of the node chosen, "" for none.
	Selected string
	// Checked holds the labels of the nodes checked, which a check box
	// toggles when the view is Checkable.
	Checked map[string]bool
}

// TreeView shows the nodes of m as a Fluent tree: 32 DIP high rows indented
// 16 DIPs a level, a chevron that opens and closes a node by writing its
// Open field, node icons, hover and a chosen row with the brand bar, the
// lines of each level, and a check box per row when Checkable.
//
// It is a TreeBase, so Up and Down move through the rows, Right opens a
// node or moves into it, Left closes it or moves out, and assistive
// technology sees a tree with each item's level and open state.
func TreeView(c *Context, m *TreeModel, s *TreeViewState, p ...TreeViewProps) ui.Element {
	props := firstProp(p)
	t := c.Theme
	state := s
	if state == nil {
		state = &TreeViewState{}
	}
	if props.Checkable && state.Checked == nil {
		state.Checked = map[string]bool{}
	}
	tree := ui.TreeBase(c.Context)
	tree.Root.FillWidth().Gap(0)
	if props.Label != "" {
		tree.Root.Label(props.Label)
	}
	flags := ui.Local(tree.Root, "treeview.open", func() map[string]*treeOpenFlag {
		return map[string]*treeOpenFlag{}
	})

	var build func(nodes []*TreeModelNode, path string, depth int)
	build = func(nodes []*TreeModelNode, path string, depth int) {
		for i, node := range nodes {
			if node == nil {
				continue
			}
			key := path + "." + strconv.Itoa(i)
			var flag *treeOpenFlag
			if len(node.Children) > 0 {
				flag = treeOpenFlagAt(flags, key, node)
			}
			c.Key(key)
			item := tree.Item(treeOpenPointer(flag))
			row := item.Row.Height(32).FillWidth().AlignItems(ui.Center).Shrink(0).Gap(6)
			start := 8 + 16*float32(depth)
			if !props.ShowLines {
				row.PaddingStart(start)
			} else {
				row.PaddingStart(8)
			}
			chosen := state.Selected != "" && state.Selected == node.Label
			switch {
			case chosen:
				row.Background(t.C.BrandBackground2)
			case row.Hovered():
				row.Background(t.C.NeutralBackground3)
			}
			row.AccessSelected(chosen)
			row.Label(node.Label)
			if row.Clicked() {
				state.Selected = node.Label
			}
			row.Children(func() {
				if chosen {
					bar := ui.Box(c.Context).Absolute().Start(0).Top(0).Bottom(0).Width(2)
					bar.Background(t.C.BrandStroke1)
				}
				if props.ShowLines {
					for range depth {
						treeLine(c, t)
					}
				}
				treeArrow(c, t, treeOpenPointer(flag), node.Label)
				if props.Checkable {
					treeCheckBox(c, t, node.Label, state.Checked[node.Label], func() {
						state.Checked[node.Label] = !state.Checked[node.Label]
					})
				}
				if node.Icon != nil {
					ui.Icon(c.Context, node.Icon).FontSize(16).TextColor(t.C.NeutralForeground2)
				}
				txt := t.T.Body1.Apply(ui.Text(c.Context, node.Label))
				txt.TextColor(t.C.NeutralForeground1).SingleLine()
			})
			// The chevron and the keyboard toggle the flag; the model
			// follows it, and a node the caller opened or closed is
			// followed back.
			if flag != nil {
				treeOpenSync(flag, node)
			}
			if len(node.Children) > 0 {
				item.Group(func() {
					build(node.Children, key, depth+1)
				})
			}
		}
	}
	roots := []*TreeModelNode(nil)
	if m != nil {
		roots = m.Roots
	}
	tree.Root.Children(func() {
		build(roots, "", 0)
	})
	return tree.Root
}

// treeOpenFlag is the open state of one node of a tree view, as the
// toolkit holds it across builds, and the value the model held last, to
// notice a caller opening or closing the node behind the view's back.
type treeOpenFlag struct {
	open *bool
	last bool
}

// treeOpenFlagAt returns the flag of the node at key, made from the node's
// own Open the first time, and following the model when the caller changed
// it since the last build.
func treeOpenFlagAt(flags *map[string]*treeOpenFlag, key string, n *TreeModelNode) *treeOpenFlag {
	flag, ok := (*flags)[key]
	if !ok {
		open := n.Open
		flag = &treeOpenFlag{open: &open, last: n.Open}
		(*flags)[key] = flag
		return flag
	}
	if n.Open != flag.last {
		*flag.open = n.Open
	}
	return flag
}

// treeOpenPointer returns the open pointer of an item, nil for a leaf.
func treeOpenPointer(flag *treeOpenFlag) *bool {
	if flag == nil {
		return nil
	}
	return flag.open
}

// treeOpenSync writes the flag back to the node, as the model's state.
func treeOpenSync(flag *treeOpenFlag, n *TreeModelNode) {
	n.Open = *flag.open
	flag.last = n.Open
}

// treeLine draws the line of one level of a row, in NeutralStroke3, as
// continuous as the rows under it make it.
func treeLine(c *Context, t *Theme) ui.Element {
	seg := ui.Box(c.Context).Width(16).Height(32).Shrink(0)
	seg.Draw(func(p *ui.Painter, r ui.Rect) {
		p.Fill(ui.Rect{X: r.X + 8, Y: r.Y, W: 1, H: r.H}, t.C.NeutralStroke3, 0)
	})
	return seg
}

// treeCheckBox draws the check box of a tree row, toggling the state when
// clicked.
func treeCheckBox(c *Context, t *Theme, label string, checked bool, toggle func()) ui.Element {
	box := ui.ButtonBase(c.Context).Size(20, 20).Padding(0).Shrink(0).Radius(t.R.Small)
	box.Role(ui.RoleCheckBox).Checked(checked).Label("Check " + label)
	if box.Clicked() {
		toggle()
	}
	box.Children(func() {
		face, stroke, ink, _ := checkColors(t, checked, box.Hovered(), false)
		mark := ui.Box(c.Context).Size(16, 16).Radius(t.R.Small).Center().
			Background(face).Border(1, stroke).TextColor(ink)
		mark.Children(func() {
			if checked {
				ui.Icon(c.Context, Checkmark).FontSize(12)
			}
		})
	})
	return box
}
