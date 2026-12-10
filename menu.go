package retro

import (
	"image"
	"image/color"

	"gioui.org/gesture"
	"gioui.org/io/event"
	"gioui.org/io/pointer"
	"gioui.org/io/semantic"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
	"gioui.org/widget"
)

// MenuItem describes one entry of a menu.
type MenuItem struct {
	Text string
	// Icon is drawn in the 22px gutter before the text.
	Icon Icon
	// Shortcut is the gesture text shown at the right, such as "Ctrl+S".
	// It is only a label; bind the key yourself.
	Shortcut string
	Disabled bool
	// Checked draws a check mark in the gutter instead of the icon.
	Checked bool
	// Separator makes the entry an etched line; the other fields are
	// ignored.
	Separator bool
	// Items is the submenu opened by this entry.
	Items []MenuItem
	// OnClick is called when the entry is chosen.
	OnClick func()
}

// MenuSeparator returns an etched separator line entry.
func MenuSeparator() MenuItem { return MenuItem{Separator: true} }

// MenuState holds the state of a menu panel and of its open submenu.
type MenuState struct {
	clicks  []widget.Clickable
	open    int // index+1 of the entry whose submenu is open
	sub     *MenuState
	body    bool // event tag
	clicked *MenuItem
}

// Clicked returns the entry chosen since the last call, if any. The
// entry's OnClick has already been called.
func (s *MenuState) Clicked() (*MenuItem, bool) {
	c := s.clicked
	s.clicked = nil
	return c, c != nil
}

func (s *MenuState) reset() {
	*s = MenuState{clicks: s.clicks[:0]}
}

// MenuPanelStyle is the raised drop-down panel shared by menus, submenus
// and context menus.
type MenuPanelStyle struct {
	Items    []MenuItem
	TextSize unit.Sp
	// MinWidth of the panel (160 by default).
	MinWidth unit.Dp

	state *MenuState
	th    *Theme
}

// MenuPanel returns a menu panel that is laid out in place. MenuBar and
// ContextMenu show the same panel in a popup.
func MenuPanel(th *Theme, state *MenuState, items []MenuItem) MenuPanelStyle {
	return MenuPanelStyle{Items: items, TextSize: th.TextSize, MinWidth: 160, state: state, th: th}
}

// Layout draws the panel and handles its input.
func (m MenuPanelStyle) Layout(gtx layout.Context) layout.Dimensions {
	dims, clicked := m.layout(gtx, m.state, m.Items)
	if clicked != nil {
		m.state.clicked = clicked
		if clicked.OnClick != nil {
			clicked.OnClick()
		}
	}
	return dims
}

func (m MenuPanelStyle) layout(gtx layout.Context, s *MenuState, items []MenuItem) (layout.Dimensions, *MenuItem) {
	th := m.th
	if len(s.clicks) < len(items) {
		s.clicks = append(s.clicks, make([]widget.Clickable, len(items)-len(s.clicks))...)
	}
	for {
		if _, ok := gtx.Event(pointer.Filter{Target: &s.body, Kinds: pointer.Press | pointer.Release}); !ok {
			break
		}
	}
	var clicked *MenuItem
	for i := range items {
		it := &items[i]
		usable := !it.Disabled && !it.Separator && gtx.Enabled()
		c := &s.clicks[i]
		if c.Clicked(gtx) && usable {
			if len(it.Items) > 0 {
				s.open = i + 1
			} else {
				clicked = it
			}
		}
		if c.Hovered() && usable && s.open != i+1 {
			if len(it.Items) > 0 {
				s.open = i + 1
			} else {
				s.open = 0
			}
			if s.sub != nil {
				s.sub.reset()
			}
		}
	}
	if s.open > len(items) {
		s.open = 0
	}

	// Measure the label and shortcut columns.
	gutter, arrowCol := gtx.Dp(22), gtx.Dp(16)
	labelW, shortW := 0, 0
	{
		mgtx := gtx
		mgtx.Constraints = layout.Constraints{Max: image.Pt(1<<16, 1<<16)}
		macro := op.Record(gtx.Ops)
		for _, it := range items {
			if it.Separator {
				continue
			}
			l := Label(th, m.TextSize, it.Text)
			l.MaxLines = 1
			labelW = max(labelW, l.Layout(mgtx).Size.X)
			if it.Shortcut != "" {
				sl := Label(th, FontSizeXS, it.Shortcut)
				sl.MaxLines = 1
				shortW = max(shortW, sl.Layout(mgtx).Size.X)
			}
		}
		macro.Stop()
	}
	inner := gutter + gtx.Dp(2) + labelW + gtx.Dp(8) + arrowCol
	if shortW > 0 {
		inner += gtx.Dp(16) + shortW
	}
	inner = max(inner, gtx.Dp(m.MinWidth)-px(gtx, 4)-gtx.Dp(2))

	bev := th.Bevel(BevelRaisedStrong, Solid(th.Surface2))
	bev.Padding = layout.UniformInset(1)
	bev.DropShadow = 1

	rowTops := make([]int, len(items))
	pgtx := gtx
	pgtx.Constraints = layout.Constraints{Max: image.Pt(1<<16, 1<<16)}
	// The panel swallows presses between its entries; it is registered
	// below them.
	panel := op.Record(gtx.Ops)
	dims := bev.Layout(pgtx, func(gtx layout.Context) layout.Dimensions {
		y := 0
		for i := range items {
			it := &items[i]
			rowTops[i] = y
			st := op.Offset(image.Pt(0, y)).Push(gtx.Ops)
			rgtx := gtx
			rgtx.Constraints = layout.Exact(image.Pt(inner, 0))
			rgtx.Constraints.Max.Y = 1 << 16
			var d layout.Dimensions
			if it.Separator {
				d = Separator(th)(rgtx)
			} else {
				if it.Disabled {
					rgtx = rgtx.Disabled()
				}
				d = m.layoutItem(rgtx, &s.clicks[i], it, s.open == i+1, shortW)
			}
			st.Pop()
			y += d.Size.Y
		}
		return layout.Dimensions{Size: image.Pt(inner, y)}
	})
	panelCall := panel.Stop()
	st := clip.Rect{Max: dims.Size}.Push(gtx.Ops)
	event.Op(gtx.Ops, &s.body)
	st.Pop()
	panelCall.Add(gtx.Ops)

	if s.open > 0 {
		if s.sub == nil {
			s.sub = new(MenuState)
		}
		// Placement: right of the entry, overlapping the panel by 2px and
		// raised by 4px.
		off := image.Pt(dims.Size.X-gtx.Dp(2), px(gtx, 2)+gtx.Dp(1)+rowTops[s.open-1]-gtx.Dp(4))
		ost := op.Offset(off).Push(gtx.Ops)
		_, subClicked := m.layout(gtx, s.sub, items[s.open-1].Items)
		ost.Pop()
		if subClicked != nil {
			clicked = subClicked
		}
	}
	if clicked != nil {
		s.open = 0
	}
	return dims, clicked
}

func (m MenuPanelStyle) layoutItem(gtx layout.Context, click *widget.Clickable, it *MenuItem, open bool, shortW int) layout.Dimensions {
	th := m.th
	return click.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		semantic.Button.Add(gtx.Ops)
		enabled := gtx.Enabled()
		width := gtx.Constraints.Min.X
		fg, muted := th.Foreground, th.ForegroundMuted
		var bg color.NRGBA
		switch {
		case !enabled:
			fg, muted = th.ForegroundDisabled, th.ForegroundDisabled
		case click.Hovered() || open:
			bg = th.HeaderBlue2
			fg, muted = th.ForegroundOnHeader, th.ForegroundOnHeader
		}
		gutter, arrowCol := gtx.Dp(22), gtx.Dp(16)
		lgtx := gtx
		lgtx.Constraints = layout.Constraints{Max: image.Pt(1<<16, 1<<16)}

		macro := op.Record(gtx.Ops)
		l := Label(th, m.TextSize, it.Text)
		l.Color = fg
		l.MaxLines = 1
		ld := l.Layout(lgtx)
		label := macro.Stop()

		h := max(ld.Size.Y, gtx.Dp(14)) + gtx.Dp(6)
		fillRect(gtx.Ops, bg, image.Rect(0, 0, width, h))

		switch {
		case it.Checked:
			GlyphCheck.paintCentered(gtx, fg, image.Rect(0, 0, gutter, h), image.Point{})
		case it.Icon != NoIcon:
			is := gtx.Dp(14)
			st := op.Offset(image.Pt(gtx.Dp(4), (h-is)/2)).Push(gtx.Ops)
			if !enabled {
				fade := paint.PushOpacity(gtx.Ops, 0.45)
				it.Icon.LayoutSize(gtx, 14)
				fade.Pop()
			} else {
				it.Icon.LayoutSize(gtx, 14)
			}
			st.Pop()
		}

		st := op.Offset(image.Pt(gutter+gtx.Dp(2), (h-ld.Size.Y)/2)).Push(gtx.Ops)
		label.Add(gtx.Ops)
		st.Pop()

		if it.Shortcut != "" {
			sl := Label(th, FontSizeXS, it.Shortcut)
			sl.Color = muted
			sl.MaxLines = 1
			macro := op.Record(gtx.Ops)
			sd := sl.Layout(lgtx)
			call := macro.Stop()
			st := op.Offset(image.Pt(width-arrowCol-shortW, (h-sd.Size.Y)/2)).Push(gtx.Ops)
			call.Add(gtx.Ops)
			st.Pop()
		}
		if len(it.Items) > 0 {
			GlyphArrowRight.paintCentered(gtx, fg, image.Rect(width-arrowCol, 0, width, h), image.Point{})
		}
		return layout.Dimensions{Size: image.Pt(width, h)}
	})
}

// Menu is a top-level menu of a menu bar.
type Menu struct {
	Title    string
	Items    []MenuItem
	Disabled bool
}

// MenuBar holds the state of a menu bar.
type MenuBar struct {
	open    int // index+1 of the open menu
	headers []gesture.Click
	panel   MenuState
	popup   popup
}

// Close closes the open menu, if any.
func (m *MenuBar) Close() {
	m.open = 0
	m.panel.reset()
}

// MenuBarStyle is the menu bar pinned to the top of a window. The headers
// turn header blue while hovered or open.
type MenuBarStyle struct {
	Menus    []Menu
	TextSize unit.Sp

	state *MenuBar
	th    *Theme
}

// MenuBarOf returns a menu bar showing menus.
func MenuBarOf(th *Theme, state *MenuBar, menus ...Menu) MenuBarStyle {
	return MenuBarStyle{Menus: menus, TextSize: th.TextSize, state: state, th: th}
}

// Layout draws the bar across the available width and the open menu in a
// popup.
func (m MenuBarStyle) Layout(gtx layout.Context) layout.Dimensions {
	th, s := m.th, m.state
	if len(s.headers) < len(m.Menus) {
		s.headers = append(s.headers, make([]gesture.Click, len(m.Menus)-len(s.headers))...)
	}
	enabled := gtx.Enabled()

	// Input: a press on a header toggles its menu; a press elsewhere
	// closes the open menu; hovering another header switches menus.
	dismissed := s.open > 0 && s.popup.update(gtx)
	pressed := -1
	for i := range m.Menus {
		for {
			e, ok := s.headers[i].Update(gtx.Source)
			if !ok {
				break
			}
			if e.Kind == gesture.KindPress && !m.Menus[i].Disabled && enabled {
				pressed = i
			}
		}
	}
	switch {
	case pressed >= 0:
		if s.open == pressed+1 {
			s.Close()
		} else {
			s.Close()
			s.open = pressed + 1
		}
	case dismissed:
		s.Close()
	case s.open > 0:
		for i := range m.Menus {
			if s.headers[i].Hovered() && s.open != i+1 && !m.Menus[i].Disabled {
				s.Close()
				s.open = i + 1
			}
		}
	}
	if s.open > len(m.Menus) || !enabled {
		s.Close()
	}

	line := px(gtx, 1)
	width := gtx.Constraints.Max.X
	padX, padY := gtx.Dp(2), gtx.Dp(1)

	macro := op.Record(gtx.Ops)
	x, h := padX, 0
	openX := 0
	for i, menu := range m.Menus {
		st := op.Offset(image.Pt(x, padY)).Push(gtx.Ops)
		hgtx := gtx
		hgtx.Constraints = layout.Constraints{Max: gtx.Constraints.Max}
		if menu.Disabled {
			hgtx = hgtx.Disabled()
		}
		d := m.layoutHeader(hgtx, i, menu)
		st.Pop()
		if s.open == i+1 {
			openX = x
		}
		x += d.Size.X
		h = max(h, d.Size.Y)
	}
	call := macro.Stop()
	total := h + 2*padY + line
	fillRect(gtx.Ops, th.Surface2, image.Rect(0, 0, width, total-line))
	fillRect(gtx.Ops, th.BorderMid, image.Rect(0, total-line, width, total))
	call.Add(gtx.Ops)

	if s.open > 0 {
		items := m.Menus[s.open-1].Items
		s.popup.layout(gtx, image.Pt(openX, total), true, func(gtx layout.Context) layout.Dimensions {
			panel := MenuPanel(th, &s.panel, items)
			panel.TextSize = m.TextSize
			dims := panel.Layout(gtx)
			if _, ok := s.panel.Clicked(); ok {
				s.Close()
				gtx.Execute(op.InvalidateCmd{})
			}
			return dims
		})
	}
	return layout.Dimensions{Size: image.Pt(width, total)}
}

func (m MenuBarStyle) layoutHeader(gtx layout.Context, i int, menu Menu) layout.Dimensions {
	th, s := m.th, m.state
	fg := th.Foreground
	var bg color.NRGBA
	switch {
	case !gtx.Enabled():
		fg = th.ForegroundDisabled
	case s.open == i+1 || s.headers[i].Hovered():
		bg, fg = th.HeaderBlue2, th.ForegroundOnHeader
	}
	macro := op.Record(gtx.Ops)
	dims := layout.Inset{Top: 2, Bottom: 3, Left: 8, Right: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		l := Label(th, m.TextSize, menu.Title)
		l.Color = fg
		l.MaxLines = 1
		return l.Layout(gtx)
	})
	call := macro.Stop()
	fillRect(gtx.Ops, bg, image.Rectangle{Max: dims.Size})
	call.Add(gtx.Ops)
	st := clip.Rect{Max: dims.Size}.Push(gtx.Ops)
	semantic.Button.Add(gtx.Ops)
	s.headers[i].Add(gtx.Ops)
	st.Pop()
	return dims
}

// ContextMenu holds the state of a context menu.
type ContextMenu struct {
	open  bool
	pos   image.Point
	panel MenuState
	popup popup
	tag   bool
}

// Show opens the menu at pos, relative to the area passed to Layout.
func (c *ContextMenu) Show(pos image.Point) {
	c.panel.reset()
	c.open = true
	c.pos = pos
}

// Close closes the menu.
func (c *ContextMenu) Close() {
	c.open = false
	c.panel.reset()
}

// ContextMenuStyle shows a menu panel when its area is right-clicked.
type ContextMenuStyle struct {
	Items []MenuItem

	state *ContextMenu
	th    *Theme
}

// ContextMenuOf returns a context menu offering items.
func ContextMenuOf(th *Theme, state *ContextMenu, items []MenuItem) ContextMenuStyle {
	return ContextMenuStyle{Items: items, state: state, th: th}
}

// Layout draws w and opens the menu at the pointer when w is clicked with
// the secondary button.
func (c ContextMenuStyle) Layout(gtx layout.Context, w layout.Widget) layout.Dimensions {
	th, s := c.th, c.state
	if s.open && s.popup.update(gtx) {
		s.Close()
	}
	for {
		e, ok := gtx.Event(pointer.Filter{Target: &s.tag, Kinds: pointer.Press})
		if !ok {
			break
		}
		if pe, ok := e.(pointer.Event); ok && pe.Buttons.Contain(pointer.ButtonSecondary) && gtx.Enabled() {
			s.Show(pe.Position.Round())
		}
	}
	dims := w(gtx)
	pass := pointer.PassOp{}.Push(gtx.Ops)
	st := clip.Rect{Max: dims.Size}.Push(gtx.Ops)
	event.Op(gtx.Ops, &s.tag)
	st.Pop()
	pass.Pop()

	if s.open {
		s.popup.layout(gtx, s.pos, false, func(gtx layout.Context) layout.Dimensions {
			dims := MenuPanel(th, &s.panel, c.Items).Layout(gtx)
			if _, ok := s.panel.Clicked(); ok {
				s.Close()
				gtx.Execute(op.InvalidateCmd{})
			}
			return dims
		})
	}
	return dims
}
