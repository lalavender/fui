package fui

import (
	"strings"

	"github.com/egoist/mygo/ui"
)

// TableViewProps change how a table view looks or acts. The zero value is a
// read-only view 320 DIPs high.
type TableViewProps struct {
	// Height is the height of the view, header included, 0 for 320.
	Height float32
	// Label names the view for assistive technology.
	Label string
	// Editable edits a cell in place, in a text field, on a double click.
	Editable bool
}

// TableViewState is what a table view shows of its model: the column
// sorted and its direction, the row chosen, the filter and the cell being
// edited. The caller owns it, so two views may sort the same model
// differently.
//
// SortCol is the column sorted, -1 for none, and Ascending its direction.
// Selected is the row chosen as an index into the model, -1 for none.
// Filter hides the rows without a cell holding its text, ignoring case.
// EditingRow and EditingCol are the cell being edited, -1 for none: a
// double click on a cell of an Editable view starts one, and a new state
// need not set them.
type TableViewState struct {
	SortCol    int
	Ascending  bool
	Selected   int
	Filter     string
	EditingRow int
	EditingCol int
}

// TableView shows the rows of m as a Fluent data grid: a 36 DIP header on
// NeutralBackground2 that stays while the 40 DIP rows scroll, a click on a
// header that sorts the model by that column and flips its direction, the
// sort arrow, a filter, a row chosen by a click with the brand bar, and,
// with Editable, a cell edited by a double click and written back to the
// model on Enter or when the field loses the focus.
//
// The model is sorted in place, through TableModel.SortBy, as the header
// is clicked; the filter only hides rows, so a filtered row keeps its
// place in the model.
func TableView(c *Context, m *TableModel, s *TableViewState, p ...TableViewProps) ui.Element {
	props := firstProp(p)
	t := c.Theme
	state := s
	if state == nil {
		state = &TableViewState{Selected: -1, EditingRow: -1, EditingCol: -1}
	}
	height := props.Height
	if height <= 0 {
		height = 320
	}
	columns := []TableColumn(nil)
	if m != nil {
		columns = m.Columns
	}

	// The rows the filter keeps, as indices into the model. Sorted, the
	// model keeps the same rows in another order, so the indices stay
	// right though the sort below runs after this.
	visible := make([]int, 0, m.RowCount())
	if m != nil {
		if trimmed := strings.ToLower(strings.TrimSpace(state.Filter)); trimmed != "" {
			for i, row := range m.Rows {
				if rowContains(row, trimmed) {
					visible = append(visible, i)
				}
			}
		} else {
			for i := range m.Rows {
				visible = append(visible, i)
			}
		}
	}

	// The list counts the header as its first row, so the row the caller
	// chose is the one after it.
	row := -1
	if state.Selected >= 0 {
		for i, at := range visible {
			if at == state.Selected {
				row = i + 1
				break
			}
		}
	}
	box := ui.Box(c.Context).FillWidth()
	st := ui.Local(box, "tableview", func() ui.ListState { return ui.ListState{} })
	st.Selected = &row
	st.SelectionColor = t.C.BrandBackground2
	st.Header = func(i int) bool { return i == 0 }
	editing := ui.Local(box, "tableview.editing", func() bool { return false })
	buffer := ui.Local(box, "tableview.buffer", func() string { return "" })
	box.Children(func() {
		list := ui.List(c.Context, st, len(visible)+1).Height(height)
		list.Role(ui.RoleTable).ColumnCount(len(columns)).Label(props.Label)
		list.Rows(func(r ui.ListRow) {
			if r.Index == 0 {
				tableViewHeader(c, t, r, m, state, columns)
				return
			}
			modelRow := visible[r.Index-1]
			tableViewRow(c, t, r, m, state, columns, modelRow, props, editing, buffer)
		})
	})
	// The list writes the row chosen back as it builds, in this pass.
	if row >= 1 && row-1 < len(visible) {
		state.Selected = visible[row-1]
	} else {
		state.Selected = -1
	}
	return box
}

// tableViewHeader builds the header of the view: the caption of each
// column, with the sort arrow of the column sorted, and a click that sorts
// the model by it.
func tableViewHeader(c *Context, t *Theme, r ui.ListRow, m *TableModel, s *TableViewState, columns []TableColumn) {
	head := ui.Row(r.Context).Height(36).FillWidth().AlignItems(ui.Center).Shrink(0)
	head.Background(t.C.NeutralBackground2)
	head.BorderWidth(0, 0, 1, 0).BorderColor(t.C.NeutralStroke2)
	head.Role(ui.RoleRow)
	head.Children(func() {
		for i, col := range columns {
			i, col := i, col
			cell := ui.ButtonBase(r.Context).Height(36).Gap(4).AlignItems(ui.Center)
			cell.Radius(0).Background(ui.Transparent).Justify(ui.Start)
			cell.Label(col.Header).Role(ui.RoleColumnHeader)
			if cell.Hovered() {
				cell.Background(t.C.NeutralBackground3)
			}
			if cell.Clicked() {
				// A click on the column sorted turns it around; on
				// another column it sorts that one from the start.
				if s.SortCol == i {
					s.Ascending = !s.Ascending
				} else {
					s.SortCol, s.Ascending = i, true
				}
				if m != nil {
					m.SortBy(i, s.Ascending)
				}
			}
			cell = tableCell(cell, col)
			cell.Children(func() {
				txt := t.T.Caption1.Apply(ui.Text(r.Context, col.Header))
				txt.FontWeight(WeightSemibold).TextColor(t.C.NeutralForeground2)
				txt.SingleLine()
				if s.SortCol == i {
					icon := SortDesc
					if s.Ascending {
						icon = SortAsc
					}
					ui.Icon(r.Context, icon).FontSize(12).TextColor(t.C.NeutralForeground2)
				}
			})
		}
	})
}

// tableViewRow builds one data row of the view, with its hover, its brand
// bar while chosen, and its cells, one of them edited when it is the cell
// being edited.
func tableViewRow(c *Context, t *Theme, r ui.ListRow, m *TableModel, s *TableViewState, columns []TableColumn, modelRow int, props TableViewProps, editing *bool, buffer *string) {
	line := ui.Row(r.Context).Height(40).FillWidth().AlignItems(ui.Center).Shrink(0)
	line.BorderWidth(0, 0, 1, 0).BorderColor(t.C.NeutralStroke2)
	line.Role(ui.RoleRow)
	if r.Hovered() && !r.Selected() {
		line.Background(t.C.NeutralBackground2)
	}
	line.Children(func() {
		if r.Selected() {
			bar := ui.Box(r.Context).Absolute().Start(0).Top(0).Bottom(0).Width(2)
			bar.Background(t.C.BrandStroke1)
		}
		for i, col := range columns {
			i, col := i, col
			cell := ui.Row(r.Context).Height(40).AlignItems(ui.Center)
			cell = tableCell(cell, col)
			// A double click on the cell starts editing it, and still
			// chooses the row, as the systems' tables do.
			start := false
			if props.Editable && cell.RowDoubleClicked() {
				s.EditingRow, s.EditingCol = modelRow, i
				s.Selected = modelRow
				*buffer = m.Value(modelRow, i)
				*editing = true
				start = true
			}
			cell.Children(func() {
				if *editing && m != nil && s.EditingRow == modelRow && s.EditingCol == i {
					tableViewEditor(c, t, m, s, modelRow, i, buffer, editing, start)
					return
				}
				txt := t.T.Body1.Apply(ui.Text(r.Context, m.Value(modelRow, i)))
				txt.TextColor(t.C.NeutralForeground1).SingleLine().Role(ui.RoleCell)
			})
		}
	})
}

// tableViewEditor builds the field editing one cell. It writes the value
// back to the model on Enter, and when the field loses the focus.
func tableViewEditor(c *Context, t *Theme, m *TableModel, s *TableViewState, row, col int, buffer *string, editing *bool, start bool) {
	field := ui.Row(c.Context).Height(32).FillWidth().Padding(0, 6).Radius(t.R.Medium)
	var in ui.Element
	field.Children(func() {
		in = ui.TextInputBase(c.Context, buffer)
		in.Grow(1).Shrink(1).FontSize(t.T.Body1.Size)
		if start {
			in.AutoFocus()
		}
	})
	styleFieldBox(field, t, false, false, in.Focused())
	if in.Submitted() || in.FocusLeft() {
		m.SetValue(row, col, *buffer)
		s.EditingRow, s.EditingCol = -1, -1
		*editing = false
	}
}
