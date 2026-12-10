package retro_test

import (
	"image"
	"testing"
	"time"

	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/widget"

	retro "github.com/owen800q/Retro-Go"
	"github.com/owen800q/Retro-Go/internal/snapshot"
)

// stage lays out one widget at an offset inside an off-screen frame and
// feeds it input. Positions passed to its methods are relative to the
// widget.
type stage struct {
	t   *testing.T
	f   *snapshot.Frame
	th  *retro.Theme
	off image.Point
	w   layout.Widget
}

func newStage(t *testing.T, width, height int, w layout.Widget) *stage {
	s := &stage{t: t, f: snapshot.NewFrame(width, height), th: newTheme(), off: image.Pt(10, 10)}
	if w != nil {
		s.set(w)
	}
	return s
}

// set replaces the widget and lays it out.
func (s *stage) set(w layout.Widget) {
	s.w = w
	s.frame()
}

func (s *stage) frame() {
	for i := 0; i < 2; i++ {
		s.f.Layout(onSurface(s.th, func(gtx layout.Context) layout.Dimensions {
			defer op.Offset(s.off).Push(gtx.Ops).Pop()
			gtx.Constraints.Max = gtx.Constraints.Max.Sub(s.off.Mul(2))
			return s.w(gtx)
		}))
	}
}

func (s *stage) click(x, y int) {
	s.f.Click(x+s.off.X, y+s.off.Y)
	s.frame()
}

func (s *stage) clickWith(x, y int, b pointer.Buttons, m key.Modifiers) {
	s.f.ClickWith(x+s.off.X, y+s.off.Y, b, m)
	s.frame()
}

func (s *stage) key(name key.Name) {
	s.f.Key(name, 0)
	s.frame()
}

func (s *stage) snap(name string) {
	rasterize(s.t, name, s.f)
}

func TestButtonClick(t *testing.T) {
	var click widget.Clickable
	clicks := 0
	s := newStage(t, 200, 60, nil)
	s.set(func(gtx layout.Context) layout.Dimensions {
		if click.Clicked(gtx) {
			clicks++
		}
		return retro.Button(s.th, &click, "Execute").Layout(gtx)
	})
	s.click(10, 10)
	if clicks != 1 {
		t.Errorf("clicks = %d, want 1", clicks)
	}
	// A disabled button ignores clicks.
	s.set(func(gtx layout.Context) layout.Dimensions {
		gtx = gtx.Disabled()
		if click.Clicked(gtx) {
			clicks++
		}
		return retro.Button(s.th, &click, "Execute").Layout(gtx)
	})
	s.click(10, 10)
	if clicks != 1 {
		t.Errorf("disabled button: clicks = %d, want 1", clicks)
	}
}

func TestSelectionControls(t *testing.T) {
	var check, toggle, sw widget.Bool
	var radio widget.Enum
	s := newStage(t, 300, 200, nil)
	s.set(func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(retro.CheckBox(s.th, &check, "Check").Layout),              // y 0..15
			layout.Rigid(layout.Spacer{Height: 5}.Layout),                           // 15..20
			layout.Rigid(retro.RadioButton(s.th, &radio, "a", "Option A").Layout),   // 20..35
			layout.Rigid(layout.Spacer{Height: 5}.Layout),                           // 35..40
			layout.Rigid(retro.RadioButton(s.th, &radio, "b", "Option B").Layout),   // 40..55
			layout.Rigid(layout.Spacer{Height: 5}.Layout),                           // 55..60
			layout.Rigid(retro.ToggleSwitch(s.th, &sw, "Switch").Layout),            // 60..78
			layout.Rigid(layout.Spacer{Height: 2}.Layout),                           // 78..80
			layout.Rigid(retro.ToggleButton(s.th, &toggle, "Toggle button").Layout), // 80..104
		)
	})
	s.click(7, 7)
	if !check.Value {
		t.Error("check box was not checked by a click")
	}
	s.click(7, 7)
	if check.Value {
		t.Error("check box was not unchecked by a second click")
	}
	s.click(7, 47)
	if radio.Value != "b" {
		t.Errorf("radio = %q, want b", radio.Value)
	}
	s.click(7, 27)
	if radio.Value != "a" {
		t.Errorf("radio = %q, want a", radio.Value)
	}
	s.click(10, 69)
	if !sw.Value {
		t.Error("switch was not turned on by a click")
	}
	s.click(20, 92)
	if !toggle.Value {
		t.Error("toggle button was not checked by a click")
	}
	s.snap("selection-states")
}

func TestTabs(t *testing.T) {
	var tabs retro.Tabs
	s := newStage(t, 400, 120, nil)
	s.set(func(gtx layout.Context) layout.Dimensions {
		tc := retro.TabControl(s.th, &tabs,
			retro.TabItem{Title: "Header"}, retro.TabItem{Title: "Items"},
			retro.TabItem{Title: "Log", Disabled: true})
		return tc.Layout(gtx, func(gtx layout.Context, i int) layout.Dimensions {
			return retro.Body(s.th, "page").Layout(gtx)
		})
	})
	// Find the tabs by scanning the strip: click across it until the
	// selection changes.
	selected := func(x int) int {
		s.click(x, 10)
		return tabs.Selected
	}
	found := false
	for x := 40; x < 200; x += 10 {
		if selected(x) == 1 {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("clicking the second tab did not select it")
	}
	if !tabs.Changed() {
		t.Error("Changed() = false after switching tabs")
	}
	for x := 5; x < 390; x += 5 {
		if selected(x) == 2 {
			t.Fatal("a disabled tab was selected")
		}
	}
	s.snap("tabs")
}

func TestComboBox(t *testing.T) {
	var combo retro.Combo
	items := []string{"DHL Freight", "UPS Ground", "FedEx Express"}
	s := newStage(t, 300, 160, nil)
	s.set(func(gtx layout.Context) layout.Dimensions {
		c := retro.ComboBox(s.th, &combo, items)
		c.Width = 200
		return c.Layout(gtx)
	})
	s.click(100, 11)
	if !combo.Open() {
		t.Fatal("combo did not open on click")
	}
	s.snap("combo-open")
	// Rows are below the 22px field; the second row is around y = 22+1+18+9.
	s.click(50, 50)
	if combo.Open() {
		t.Error("combo stayed open after choosing an item")
	}
	if combo.Value != "UPS Ground" {
		t.Errorf("combo value = %q, want UPS Ground", combo.Value)
	}
	if !combo.Changed() {
		t.Error("Changed() = false after choosing an item")
	}
	// A press outside closes the drop-down without changing the value.
	s.click(100, 11)
	if !combo.Open() {
		t.Fatal("combo did not reopen")
	}
	s.click(260, 130)
	if combo.Open() {
		t.Error("combo stayed open after a press outside")
	}
	if combo.Value != "UPS Ground" {
		t.Errorf("combo value changed to %q by an outside press", combo.Value)
	}
	// Escape closes it too.
	s.click(100, 11)
	s.key(key.NameEscape)
	if combo.Open() {
		t.Error("combo stayed open after Escape")
	}
}

func TestMenuBar(t *testing.T) {
	var bar retro.MenuBar
	chosen := ""
	menus := func() []retro.Menu {
		return []retro.Menu{
			{Title: "File", Items: []retro.MenuItem{
				{Text: "New", Icon: retro.IconNew, Shortcut: "Ctrl+N", OnClick: func() { chosen = "New" }},
				{Text: "Open…", Icon: retro.IconOpen, OnClick: func() { chosen = "Open" }},
				{Text: "Save As…", Disabled: true, OnClick: func() { chosen = "SaveAs" }},
				retro.MenuSeparator(),
				{Text: "More", Items: []retro.MenuItem{
					{Text: "Sub item", OnClick: func() { chosen = "Sub" }},
				}},
			}},
			{Title: "Edit", Items: []retro.MenuItem{{Text: "Cut", OnClick: func() { chosen = "Cut" }}}},
		}
	}
	s := newStage(t, 360, 200, nil)
	s.set(func(gtx layout.Context) layout.Dimensions {
		return retro.MenuBarOf(s.th, &bar, menus()...).Layout(gtx)
	})
	s.click(15, 8) // File
	s.snap("menu-open")
	s.click(40, 50) // second row: Open…
	if chosen != "Open" {
		t.Errorf("chosen = %q, want Open", chosen)
	}
	// Disabled entries do nothing.
	chosen = ""
	s.click(15, 8)
	s.click(40, 70)
	if chosen != "" {
		t.Errorf("a disabled entry fired %q", chosen)
	}
	// Pressing outside closes the menu without choosing anything.
	s.click(300, 180)
	s.click(40, 30)
	if chosen != "" {
		t.Errorf("an entry of a closed menu fired %q", chosen)
	}
}

func TestListBoxAndTree(t *testing.T) {
	var lb retro.ListBox
	lb.Selected = -1
	var tree retro.Tree
	leaf := &retro.TreeNode{Text: "Leaf"}
	root := &retro.TreeNode{Text: "Root", Children: []*retro.TreeNode{leaf}}
	s := newStage(t, 400, 160, nil)
	s.set(func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints = layout.Exact(image.Pt(150, 100))
				l := retro.ListBoxOf(s.th, &lb, []string{"One", "Two", "Three"})
				l.Disabled = func(i int) bool { return i == 2 }
				return l.Layout(gtx)
			}),
			layout.Rigid(layout.Spacer{Width: 10}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints = layout.Exact(image.Pt(150, 100))
				return retro.TreeView(s.th, &tree, []*retro.TreeNode{root}).Layout(gtx)
			}),
		)
	})
	s.click(40, 28) // second row
	if lb.Selected != 1 {
		t.Errorf("list box selection = %d, want 1", lb.Selected)
	}
	s.click(40, 46) // disabled third row
	if lb.Selected != 1 {
		t.Errorf("list box selected a disabled row: %d", lb.Selected)
	}
	// Tree: the expander box is at the left of the root row.
	s.click(160+9, 10)
	if !root.Expanded {
		t.Fatal("clicking the expander did not expand the root")
	}
	s.click(160+60, 28)
	if tree.Selected != leaf {
		t.Errorf("tree selection = %v, want the leaf", tree.Selected)
	}
	s.snap("list-tree")
}

func TestDataGrid(t *testing.T) {
	var table retro.Table
	table.Multi = true
	s := newStage(t, 400, 160, nil)
	s.set(func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints = layout.Exact(image.Pt(300, 120))
		g := retro.DataGrid(s.th, &table,
			retro.Column{Title: "Doc", Width: 100, Sortable: true},
			retro.Column{Title: "Carrier"})
		return g.Layout(gtx, 4, func(gtx layout.Context, r, c int) layout.Dimensions {
			return retro.Body(s.th, "cell").Layout(gtx)
		})
	})
	// Header is ~20px; rows follow at ~19px each.
	s.click(150, 30)
	if got := table.Selection(); len(got) != 1 || got[0] != 0 {
		t.Fatalf("selection = %v, want [0]", got)
	}
	s.clickWith(150, 68, pointer.ButtonPrimary, key.ModShift)
	if got := table.Selection(); len(got) != 3 {
		t.Errorf("shift selection = %v, want rows 0-2", got)
	}
	s.clickWith(150, 49, pointer.ButtonPrimary, key.ModShortcut)
	if table.Selected(1) {
		t.Errorf("ctrl click did not deselect row 1: %v", table.Selection())
	}
	if !table.Changed() {
		t.Error("Changed() = false after selecting rows")
	}
	s.click(50, 10)
	if col, order := table.Sort(); col != 0 || order != retro.SortAscending {
		t.Errorf("sort = (%d, %d), want (0, ascending)", col, order)
	}
	s.click(50, 10)
	if _, order := table.Sort(); order != retro.SortDescending {
		t.Errorf("second click: order = %d, want descending", order)
	}
	s.click(200, 10) // not sortable
	if col, _ := table.Sort(); col != 0 {
		t.Errorf("clicking a non-sortable header changed the sort column to %d", col)
	}
	s.snap("datagrid")
}

func TestPaginationClicks(t *testing.T) {
	pager := retro.Pager{Page: 2}
	s := newStage(t, 400, 60, nil)
	s.set(func(gtx layout.Context) layout.Dimensions {
		return retro.Pagination(s.th, &pager, 20).Layout(gtx)
	})
	// Buttons are 22px wide with 1px between: ‹ 1 2 3 4 5 … 20 ›.
	s.click(3*23+10, 10)
	if pager.Page != 3 {
		t.Errorf("page = %d after clicking 3, want 3", pager.Page)
	}
	s.click(8*23+10, 10) // ›
	if pager.Page != 4 {
		t.Errorf("page = %d after clicking next, want 4", pager.Page)
	}
	s.click(10, 10) // ‹
	if pager.Page != 3 {
		t.Errorf("page = %d after clicking previous, want 3", pager.Page)
	}
	s.click(6*23+10, 10) // …
	if pager.Page != 3 {
		t.Errorf("page = %d after clicking the ellipsis, want 3", pager.Page)
	}
	s.snap("pagination")
}

func TestCalendarAndDatePicker(t *testing.T) {
	var cal retro.Calendar
	cal.Selected = time.Date(2026, 3, 17, 0, 0, 0, 0, time.UTC)
	var dp retro.DatePicker
	dp.SetDate(time.Date(2026, 3, 17, 0, 0, 0, 0, time.Local))
	s := newStage(t, 460, 220, nil)
	s.set(func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{}.Layout(gtx,
			layout.Rigid(retro.CalendarOf(s.th, &cal).Layout),
			layout.Rigid(layout.Spacer{Width: 10}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				d := retro.DatePickerOf(s.th, &dp)
				d.Width = 200
				return d.Layout(gtx)
			}),
		)
	})
	if got := cal.Month(); got.Month() != time.March || got.Year() != 2026 {
		t.Fatalf("calendar month = %v, want March 2026", got)
	}
	s.snap("calendar")
	s.click(4+182-8, 4+8) // ›
	if got := cal.Month().Month(); got != time.April {
		t.Errorf("next month = %v, want April", got)
	}
	s.click(4+8, 4+8) // ‹
	if got := cal.Month().Month(); got != time.March {
		t.Errorf("previous month = %v, want March", got)
	}
	// The picker: open, then choose a day in its calendar.
	x0 := 190 + 10
	s.click(x0+200-12, 11)
	if !dp.Open() {
		t.Fatal("date picker did not open")
	}
	s.snap("datepicker-open")
	// First grid row starts ~36px below the popup top (22 + 4 + header + weekdays).
	s.click(x0+4+13, 22+4+36+9+18) // second row, first column: Sunday March 1
	if dp.Open() {
		t.Error("date picker stayed open after choosing a day")
	}
	if got, ok := dp.Date(); !ok || got.Month() != time.March || got.Day() != 1 {
		t.Errorf("picked date = %v (%v), text %q; want 2026-03-01", got, ok, dp.Editor.Text())
	}
}

func TestMessageBox(t *testing.T) {
	var box retro.MessageBox
	var got []retro.MessageBoxResult
	box.OnResult = func(r retro.MessageBoxResult) { got = append(got, r) }
	var below widget.Clickable
	belowClicks := 0
	s := newStage(t, 500, 300, nil)
	s.off = image.Point{}
	s.set(func(gtx layout.Context) layout.Dimensions {
		if below.Clicked(gtx) {
			belowClicks++
		}
		gtx.Constraints.Min = gtx.Constraints.Max
		retro.Button(s.th, &below, "Below").Layout(gtx)
		retro.MessageBoxOf(s.th, &box).Layout(gtx)
		return layout.Dimensions{Size: gtx.Constraints.Max}
	})
	s.click(250, 150)
	if belowClicks != 1 {
		t.Fatalf("clicks below = %d before the box opens, want 1", belowClicks)
	}

	box.Show("Confirm Delete", "Delete document 6000068252? This action cannot be undone.", retro.ButtonsOKCancel, retro.MessageWarning)
	s.frame()
	s.snap("messagebox")
	// The box blocks the widgets below.
	s.click(20, 20)
	if belowClicks != 1 {
		t.Errorf("a click reached the widget below the modal box")
	}
	if !box.Visible() {
		t.Fatal("box closed by a click outside")
	}
	// Enter presses the focused default button (OK).
	s.key(key.NameReturn)
	if box.Visible() {
		t.Fatal("Enter did not close the box")
	}
	if r, ok := box.Result(); !ok || r != retro.ResultOK {
		t.Errorf("result = %v (%v), want OK", r, ok)
	}
	if _, ok := box.Result(); ok {
		t.Error("Result reported the same close twice")
	}

	// Escape cancels.
	box.Show("Exit", "Save changes?", retro.ButtonsYesNoCancel, retro.MessageQuestion)
	s.frame()
	s.key(key.NameEscape)
	if r, ok := box.Result(); !ok || r != retro.ResultCancel {
		t.Errorf("Escape: result = %v (%v), want Cancel", r, ok)
	}
	// Tab moves to the next button; Enter presses it.
	box.Show("Exit", "Save changes?", retro.ButtonsYesNoCancel, retro.MessageQuestion)
	s.frame()
	s.key(key.NameTab)
	s.key(key.NameReturn)
	if r, ok := box.Result(); !ok || r != retro.ResultNo {
		t.Errorf("Tab+Enter: result = %v (%v), want No", r, ok)
	}
	// Yes/No has no cancel button: Escape does nothing.
	box.Show("Question", "Proceed?", retro.ButtonsYesNo, retro.MessageQuestion)
	s.frame()
	s.key(key.NameEscape)
	if !box.Visible() {
		t.Error("Escape closed a Yes/No box")
	}
	box.Close(retro.ResultNo)
	want := []retro.MessageBoxResult{retro.ResultOK, retro.ResultCancel, retro.ResultNo, retro.ResultNo}
	if len(got) != len(want) {
		t.Fatalf("OnResult calls = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("OnResult[%d] = %v, want %v", i, got[i], want[i])
		}
	}
}

func TestContextMenu(t *testing.T) {
	var menu retro.ContextMenu
	chosen := ""
	s := newStage(t, 300, 200, nil)
	s.set(func(gtx layout.Context) layout.Dimensions {
		items := []retro.MenuItem{
			{Text: "Copy", OnClick: func() { chosen = "Copy" }},
			{Text: "Paste", OnClick: func() { chosen = "Paste" }},
		}
		return retro.ContextMenuOf(s.th, &menu, items).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return retro.Bevel{Kind: retro.BevelFlat}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return layout.Dimensions{Size: image.Pt(200, 100)}
			})
		})
	})
	s.clickWith(40, 30, pointer.ButtonSecondary, 0)
	s.snap("contextmenu")
	s.click(40+20, 30+30) // second entry
	if chosen != "Paste" {
		t.Errorf("chosen = %q, want Paste", chosen)
	}
}

func TestSliderAndExpander(t *testing.T) {
	var f widget.Float
	var open widget.Bool
	s := newStage(t, 300, 120, nil)
	s.set(func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Max.X = 200
				return retro.Slider(s.th, &f).Layout(gtx)
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Max.X = 200
				return retro.Expander(s.th, &open, "Sections").Layout(gtx, retro.Body(s.th, "Content").Layout)
			}),
		)
	})
	s.click(150, 9)
	if f.Value < 0.6 || f.Value > 0.9 {
		t.Errorf("slider value = %.2f after clicking at 3/4, want ≈0.75", f.Value)
	}
	s.click(100, 18+10)
	if !open.Value {
		t.Error("expander did not open on a header click")
	}
	s.snap("slider-expander")
}
