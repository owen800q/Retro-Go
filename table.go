package retro

import (
	"image"
	"image/color"
	"sort"

	"gioui.org/font"
	"gioui.org/io/key"
	"gioui.org/io/semantic"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget"
)

// Column describes one column of a DataGrid.
type Column struct {
	Title string
	// Width is the fixed width of the column. Zero makes the column share
	// the remaining width according to Flex.
	Width unit.Dp
	// Flex is the weight of a flexible column (1 when zero).
	Flex float32
	// Alignment of the header and of the cells: text.Start, text.Middle
	// or text.End.
	Alignment text.Alignment
	// Sortable lets the user sort by clicking the header. The table only
	// tracks the sort state; sort the rows yourself.
	Sortable bool
}

// SortOrder is the sort direction of a column.
type SortOrder uint8

const (
	SortNone SortOrder = iota
	SortAscending
	SortDescending
)

// Table holds the state of a DataGrid: scroll position, row selection and
// sort column.
type Table struct {
	ListState
	// Multi allows selecting several rows with Ctrl and Shift.
	Multi bool

	selected    map[int]bool
	anchor      int
	sortCol     int // column index + 1
	sortOrder   SortOrder
	rows        []widget.Clickable
	headers     []widget.Clickable
	changed     bool
	sortChanged bool
	widths      []int
}

// Selected reports whether row is selected.
func (t *Table) Selected(row int) bool { return t.selected[row] }

// Select replaces the selection with rows.
func (t *Table) Select(rows ...int) {
	t.selected = make(map[int]bool, len(rows))
	for _, r := range rows {
		t.selected[r] = true
	}
	if len(rows) > 0 {
		t.anchor = rows[len(rows)-1]
	}
}

// SetSelected adds row to or removes it from the selection.
func (t *Table) SetSelected(row int, selected bool) {
	if t.selected == nil {
		t.selected = make(map[int]bool)
	}
	if selected {
		t.selected[row] = true
	} else {
		delete(t.selected, row)
	}
}

// Selection returns the selected rows in ascending order.
func (t *Table) Selection() []int {
	rows := make([]int, 0, len(t.selected))
	for r := range t.selected {
		rows = append(rows, r)
	}
	sort.Ints(rows)
	return rows
}

// Changed reports whether the user changed the selection since the last
// call.
func (t *Table) Changed() bool {
	c := t.changed
	t.changed = false
	return c
}

// Sort returns the sorted column and its direction. order is SortNone when
// no column is sorted.
func (t *Table) Sort() (column int, order SortOrder) {
	if t.sortCol == 0 || t.sortOrder == SortNone {
		return -1, SortNone
	}
	return t.sortCol - 1, t.sortOrder
}

// SetSort sets the sorted column and direction.
func (t *Table) SetSort(column int, order SortOrder) {
	t.sortCol, t.sortOrder = column+1, order
}

// SortChanged reports whether the user changed the sort column or direction
// since the last call.
func (t *Table) SortChanged() bool {
	c := t.sortChanged
	t.sortChanged = false
	return c
}

func (t *Table) click(row int, mods key.Modifiers) {
	switch {
	case t.Multi && mods.Contain(key.ModShortcut):
		t.SetSelected(row, !t.selected[row])
		t.anchor = row
	case t.Multi && mods.Contain(key.ModShift):
		lo, hi := min(t.anchor, row), max(t.anchor, row)
		t.selected = make(map[int]bool, hi-lo+1)
		for r := lo; r <= hi; r++ {
			t.selected[r] = true
		}
	default:
		if len(t.selected) == 1 && t.selected[row] {
			return
		}
		t.Select(row)
	}
	t.changed = true
}

// DataGridStyle is the white sunken table: beveled bold column headers,
// mid-gray grid lines, pale amber row hover and solid amber row selection.
type DataGridStyle struct {
	Columns  []Column
	TextSize unit.Sp
	// HideHeader hides the column header row.
	HideHeader bool
	// CellPadding is the padding of every cell (6, 2 by default).
	CellPadding layout.Inset

	state *Table
	th    *Theme
}

// DataGrid returns a table with the given columns.
func DataGrid(th *Theme, state *Table, columns ...Column) DataGridStyle {
	return DataGridStyle{
		Columns:     columns,
		TextSize:    th.TextSize,
		CellPadding: layout.Inset{Top: 2, Bottom: 2, Left: 6, Right: 6},
		state:       state,
		th:          th,
	}
}

// Layout draws the table with the given number of rows. cell draws the
// content of one cell. The table fills the available width and the minimum
// height constraint.
func (d DataGridStyle) Layout(gtx layout.Context, rows int, cell func(gtx layout.Context, row, col int) layout.Dimensions) layout.Dimensions {
	th, s := d.th, d.state
	if len(s.rows) < rows {
		s.rows = append(s.rows, make([]widget.Clickable, rows-len(s.rows))...)
	}
	if len(s.headers) < len(d.Columns) {
		s.headers = append(s.headers, make([]widget.Clickable, len(d.Columns)-len(s.headers))...)
	}
	enabled := gtx.Enabled()
	for r := 0; r < rows; r++ {
		for {
			c, ok := s.rows[r].Update(gtx)
			if !ok {
				break
			}
			s.click(r, c.Modifiers)
		}
	}
	for c, col := range d.Columns {
		if s.headers[c].Clicked(gtx) && col.Sortable {
			switch {
			case s.sortCol != c+1 || s.sortOrder == SortNone:
				s.sortCol, s.sortOrder = c+1, SortAscending
			case s.sortOrder == SortAscending:
				s.sortOrder = SortDescending
			default:
				s.sortOrder = SortAscending
			}
			s.sortChanged = true
		}
	}

	bg := th.SurfaceInset
	if !enabled {
		bg = th.Surface2
	}
	gtx.Constraints.Min.X = gtx.Constraints.Max.X
	return th.Bevel(BevelSunkenStrong, Solid(bg)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		avail := gtx.Constraints.Max.X
		if s.scrollable {
			avail -= gtx.Dp(ScrollBarWidth)
		}
		s.widths = d.columnWidths(gtx, avail, s.widths)
		headerH := 0
		if !d.HideHeader {
			headerH = d.layoutHeader(gtx).Size.Y
		}
		st := op.Offset(image.Pt(0, headerH)).Push(gtx.Ops)
		lgtx := gtx
		lgtx.Constraints.Max.Y = max(0, gtx.Constraints.Max.Y-headerH)
		lgtx.Constraints.Min.Y = max(0, gtx.Constraints.Min.Y-headerH)
		dims := List(th, &s.ListState).Layout(lgtx, rows, func(gtx layout.Context, r int) layout.Dimensions {
			return d.layoutRow(gtx, r, cell)
		})
		st.Pop()
		return layout.Dimensions{Size: image.Pt(gtx.Constraints.Max.X, dims.Size.Y+headerH)}
	})
}

func (d DataGridStyle) columnWidths(gtx layout.Context, avail int, widths []int) []int {
	widths = widths[:0]
	fixed := 0
	var flex float32
	for _, c := range d.Columns {
		if c.Width > 0 {
			fixed += gtx.Dp(c.Width)
		} else {
			flex += flexOf(c)
		}
	}
	rest := max(0, avail-fixed)
	used := 0
	lastFlex := -1
	for i, c := range d.Columns {
		w := gtx.Dp(c.Width)
		if c.Width <= 0 {
			w = max(int(float32(rest)*flexOf(c)/flex), gtx.Dp(20))
			lastFlex = i
		}
		widths = append(widths, w)
		used += w
	}
	// Give the rounding remainder to the last flexible column.
	if lastFlex >= 0 && used < avail {
		widths[lastFlex] += avail - used
	}
	return widths
}

func flexOf(c Column) float32 {
	if c.Flex > 0 {
		return c.Flex
	}
	return 1
}

func (d DataGridStyle) layoutHeader(gtx layout.Context) layout.Dimensions {
	th, s := d.th, d.state
	x, h := 0, 0
	for c, col := range d.Columns {
		w := s.widths[c]
		st := op.Offset(image.Pt(x, 0)).Push(gtx.Ops)
		hgtx := gtx
		hgtx.Constraints = layout.Constraints{Min: image.Pt(w, 0), Max: image.Pt(w, gtx.Constraints.Max.Y)}
		click := &s.headers[c]
		dims := click.Layout(hgtx, func(gtx layout.Context) layout.Dimensions {
			semantic.Button.Add(gtx.Ops)
			bev := th.Bevel(BevelRaised, th.Gradients.Toolbar)
			bev.Padding = layout.Inset{Top: 2, Bottom: 2, Left: 5, Right: 5}
			fg := th.Foreground
			switch {
			case !gtx.Enabled():
				fg = th.ForegroundDisabled
			case click.Pressed():
				bev.Kind = BevelSunken
				bev.Background = th.Gradients.ButtonHover
			case click.Hovered():
				bev.Background = th.Gradients.ButtonHover
			}
			arrow := Glyph{}
			if s.sortCol == c+1 {
				switch s.sortOrder {
				case SortAscending:
					arrow = GlyphArrowUp
				case SortDescending:
					arrow = GlyphArrowDown
				}
			}
			dims := bev.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				defer clip.Rect{Max: gtx.Constraints.Max}.Push(gtx.Ops).Pop()
				aw := 0
				if len(arrow.Rects) > 0 {
					aw = arrow.Size.X*px(gtx, 1) + gtx.Dp(4)
				}
				lgtx := gtx
				lgtx.Constraints.Min.X = max(0, gtx.Constraints.Min.X-aw)
				lgtx.Constraints.Max.X = max(0, gtx.Constraints.Max.X-aw)
				l := Label(th, d.TextSize, col.Title)
				l.Font.Weight = font.Bold
				l.Color = fg
				l.MaxLines = 1
				l.Alignment = col.Alignment
				ld := l.Layout(lgtx)
				if aw > 0 {
					r := image.Rect(gtx.Constraints.Max.X-aw+gtx.Dp(4), 0, gtx.Constraints.Max.X, ld.Size.Y)
					arrow.paintCentered(gtx, fg, r, image.Point{})
				}
				return layout.Dimensions{Size: image.Pt(gtx.Constraints.Min.X, ld.Size.Y)}
			})
			return dims
		})
		st.Pop()
		x += w
		h = max(h, dims.Size.Y)
	}
	return layout.Dimensions{Size: image.Pt(x, h)}
}

func (d DataGridStyle) layoutRow(gtx layout.Context, r int, cell func(gtx layout.Context, row, col int) layout.Dimensions) layout.Dimensions {
	th, s := d.th, d.state
	line := px(gtx, 1)
	click := &s.rows[r]
	gtx.Constraints.Min = image.Point{}
	return click.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		type laid struct {
			call op.CallOp
			size image.Point
		}
		cells := make([]laid, len(d.Columns))
		h, total := 0, 0
		for c := range d.Columns {
			w := s.widths[c]
			total += w
			cgtx := gtx
			cgtx.Constraints = layout.Constraints{Max: image.Pt(max(0, w-line), 1<<16)}
			m := op.Record(gtx.Ops)
			dims := d.CellPadding.Layout(cgtx, func(gtx layout.Context) layout.Dimensions {
				if cell == nil {
					return layout.Dimensions{}
				}
				return cell(gtx, r, c)
			})
			cells[c] = laid{m.Stop(), dims.Size}
			h = max(h, dims.Size.Y)
		}
		rowH := h + line

		var bg color.NRGBA
		switch {
		case s.selected[r]:
			bg = th.Accent
		case click.Hovered() && gtx.Enabled():
			bg = th.AccentPale
		}
		fillRect(gtx.Ops, bg, image.Rect(0, 0, total, rowH))

		x := 0
		for c, col := range d.Columns {
			w := s.widths[c]
			cw := w - line
			off := 0
			switch col.Alignment {
			case text.End:
				off = cw - cells[c].size.X
			case text.Middle:
				off = (cw - cells[c].size.X) / 2
			}
			cst := clip.Rect(image.Rect(x, 0, x+cw, h)).Push(gtx.Ops)
			ost := op.Offset(image.Pt(x+max(0, off), (h-cells[c].size.Y)/2)).Push(gtx.Ops)
			cells[c].call.Add(gtx.Ops)
			ost.Pop()
			cst.Pop()
			x += w
			fillRect(gtx.Ops, th.BorderMid, image.Rect(x-line, 0, x, rowH))
		}
		fillRect(gtx.Ops, th.BorderMid, image.Rect(0, h, total, rowH))
		return layout.Dimensions{Size: image.Pt(total, rowH)}
	})
}
