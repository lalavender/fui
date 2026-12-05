package fui

import (
	"sort"
	"strings"

	"github.com/egoist/mygo/ui"
)

// TableModel is the data of a table: its columns and its rows of cell
// text, in the order of the columns. It draws nothing; a table view owns
// the selection and the sort it shows.
type TableModel struct {
	// Columns are the columns of the table.
	Columns []TableColumn
	// Rows hold one cell per column, cells past the end of a short row
	// reading empty.
	Rows [][]string
}

// RowCount returns how many rows the model holds.
func (m *TableModel) RowCount() int {
	if m == nil {
		return 0
	}
	return len(m.Rows)
}

// Value returns the cell at row and col, or empty for a cell outside the
// model.
func (m *TableModel) Value(row, col int) string {
	if m == nil || row < 0 || row >= len(m.Rows) || col < 0 || col >= len(m.Rows[row]) {
		return ""
	}
	return m.Rows[row][col]
}

// SetValue sets the cell at row and col, growing a short row to reach it.
// It ignores a row or column outside the model.
func (m *TableModel) SetValue(row, col int, v string) {
	if m == nil || row < 0 || row >= len(m.Rows) || col < 0 {
		return
	}
	line := m.Rows[row]
	for len(line) <= col {
		line = append(line, "")
	}
	line[col] = v
	m.Rows[row] = line
}

// AppendRow adds row at the end of the model.
func (m *TableModel) AppendRow(row []string) {
	if m == nil {
		return
	}
	m.Rows = append(m.Rows, row)
}

// InsertRow inserts row at at, which is clamped into the model, so that
// at past the last row appends.
func (m *TableModel) InsertRow(at int, row []string) {
	if m == nil {
		return
	}
	at = min(max(at, 0), len(m.Rows))
	m.Rows = append(m.Rows, nil)
	copy(m.Rows[at+1:], m.Rows[at:])
	m.Rows[at] = row
}

// RemoveRow removes the row at at, ignoring one outside the model.
func (m *TableModel) RemoveRow(at int) {
	if m == nil || at < 0 || at >= len(m.Rows) {
		return
	}
	m.Rows = append(m.Rows[:at], m.Rows[at+1:]...)
}

// SortBy sorts the rows in place on the text of column col, stably, so
// that rows with the same text keep their order. It ignores a column
// outside the model.
func (m *TableModel) SortBy(col int, ascending bool) {
	if m == nil || col < 0 {
		return
	}
	sort.SliceStable(m.Rows, func(i, j int) bool {
		a, b := m.Value(i, col), m.Value(j, col)
		if ascending {
			return a < b
		}
		return a > b
	})
}

// Filter returns a new model holding the rows with a cell that contains
// query, ignoring case and surrounding space, and the same columns. The
// rows and columns are copies, so editing the result leaves the original
// alone.
func (m *TableModel) Filter(query string) *TableModel {
	if m == nil {
		return &TableModel{}
	}
	out := &TableModel{Columns: append([]TableColumn(nil), m.Columns...)}
	q := strings.ToLower(strings.TrimSpace(query))
	for _, row := range m.Rows {
		if q != "" && !rowContains(row, q) {
			continue
		}
		out.Rows = append(out.Rows, append([]string(nil), row...))
	}
	return out
}

// rowContains reports whether any cell of row contains the lower-case
// query q, ignoring the case of the cell.
func rowContains(row []string, q string) bool {
	for _, cell := range row {
		if strings.Contains(strings.ToLower(cell), q) {
			return true
		}
	}
	return false
}

// TreeModelNode is one node of a tree, with the nodes inside it.
type TreeModelNode struct {
	// Label is the node's text.
	Label string
	// Icon shows beside the label, or nil.
	Icon *ui.SVG
	// Open shows the node's children.
	Open bool
	// Children are the nodes inside this one.
	Children []*TreeModelNode
}

// TreeModel is the data of a tree: its root nodes and their children, each
// node open or closed. It draws nothing; a tree view shows the nodes.
type TreeModel struct {
	// Roots are the nodes at the top of the tree.
	Roots []*TreeModelNode
}

// Count returns how many nodes the tree holds, shown or not.
func (m *TreeModel) Count() int {
	if m == nil {
		return 0
	}
	return countNodes(m.Roots)
}

// Visible returns how many nodes the tree shows: its roots, and the
// children of the nodes that are open.
func (m *TreeModel) Visible() int {
	if m == nil {
		return 0
	}
	return visibleNodes(m.Roots)
}

func countNodes(nodes []*TreeModelNode) int {
	n := 0
	for _, node := range nodes {
		if node == nil {
			continue
		}
		n += 1 + countNodes(node.Children)
	}
	return n
}

func visibleNodes(nodes []*TreeModelNode) int {
	n := 0
	for _, node := range nodes {
		if node == nil {
			continue
		}
		n++
		if node.Open {
			n += visibleNodes(node.Children)
		}
	}
	return n
}

// CollapseAll closes every node of the tree, so that only its roots show.
func CollapseAll(m *TreeModel) {
	if m == nil {
		return
	}
	setOpen(m.Roots, false)
}

// ExpandAll opens every node of the tree, so that all of it shows.
func ExpandAll(m *TreeModel) {
	if m == nil {
		return
	}
	setOpen(m.Roots, true)
}

// setOpen sets the open state of every node, at every depth.
func setOpen(nodes []*TreeModelNode, open bool) {
	for _, node := range nodes {
		if node == nil {
			continue
		}
		node.Open = open
		setOpen(node.Children, open)
	}
}
