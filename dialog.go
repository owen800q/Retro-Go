package retro

import (
	"image"

	"gioui.org/io/event"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/io/system"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/widget"
)

// MessageBoxButtons selects the buttons of a message box.
type MessageBoxButtons uint8

const (
	ButtonsOK MessageBoxButtons = iota
	ButtonsOKCancel
	ButtonsYesNo
	ButtonsYesNoCancel
)

// MessageBoxResult is the button that closed a message box.
type MessageBoxResult uint8

const (
	ResultNone MessageBoxResult = iota
	ResultOK
	ResultCancel
	ResultYes
	ResultNo
)

func (r MessageBoxResult) String() string {
	switch r {
	case ResultOK:
		return "OK"
	case ResultCancel:
		return "Cancel"
	case ResultYes:
		return "Yes"
	case ResultNo:
		return "No"
	}
	return "None"
}

// MessageBoxIcon selects the 32px icon of a message box.
type MessageBoxIcon uint8

const (
	MessageNone MessageBoxIcon = iota
	MessageError
	MessageQuestion
	MessageWarning
	MessageInformation
)

// Icon returns the icon drawn for i.
func (i MessageBoxIcon) Icon() Icon {
	switch i {
	case MessageError:
		return IconError
	case MessageQuestion:
		return IconHelp
	case MessageWarning:
		return IconWarning
	case MessageInformation:
		return IconInfo
	}
	return NoIcon
}

// results returns the buttons of b from left to right.
func (b MessageBoxButtons) results() []MessageBoxResult {
	switch b {
	case ButtonsOKCancel:
		return []MessageBoxResult{ResultOK, ResultCancel}
	case ButtonsYesNo:
		return []MessageBoxResult{ResultYes, ResultNo}
	case ButtonsYesNoCancel:
		return []MessageBoxResult{ResultYes, ResultNo, ResultCancel}
	}
	return []MessageBoxResult{ResultOK}
}

// cancel returns the result of Escape and of the close button: Cancel
// when offered, otherwise the only button, otherwise none.
func (b MessageBoxButtons) cancel() MessageBoxResult {
	rs := b.results()
	for _, r := range rs {
		if r == ResultCancel {
			return r
		}
	}
	if len(rs) == 1 {
		return rs[0]
	}
	return ResultNone
}

// MessageBox holds the state of a modal message box drawn inside the
// window.
//
// Show opens it; lay it out from the root of the window with MessageBoxOf.
// While open, the box blocks pointer input to the rest of the window and
// keeps the keyboard focus on its buttons (Tab cycles, Enter or Space
// presses the focused button, Escape cancels). Result reports the button
// that closed the box.
type MessageBox struct {
	// Title, Text, Buttons, Icon and Default describe the open box; they
	// are set by Show.
	Title   string
	Text    string
	Buttons MessageBoxButtons
	Icon    MessageBoxIcon
	// Default is the button focused when the box opens (the first one when
	// ResultNone).
	Default MessageBoxResult
	// OnResult, when set, is called when the box closes.
	OnResult func(MessageBoxResult)

	open    bool
	focus   bool
	win     Window
	clicks  [3]widget.Clickable
	blocker bool
	result  MessageBoxResult
	done    bool
}

// Show opens the message box.
func (m *MessageBox) Show(title, text string, buttons MessageBoxButtons, icon MessageBoxIcon) {
	m.Title, m.Text, m.Buttons, m.Icon = title, text, buttons, icon
	m.Default = ResultNone
	m.open, m.focus, m.done = true, true, false
}

// Visible reports whether the message box is open.
func (m *MessageBox) Visible() bool { return m.open }

// Close closes the message box with the given result.
func (m *MessageBox) Close(result MessageBoxResult) {
	if !m.open {
		return
	}
	m.open = false
	m.result, m.done = result, true
	if m.OnResult != nil {
		m.OnResult(result)
	}
}

// Result returns the button that closed the message box. ok is true once
// after each time the box closes.
func (m *MessageBox) Result() (result MessageBoxResult, ok bool) {
	if !m.done {
		return ResultNone, false
	}
	m.done = false
	return m.result, true
}

// MessageBoxStyle is the modal dialog: a window with a title bar and a
// close button, a 32px icon beside the message and a right-aligned button
// row above an etched line.
type MessageBoxStyle struct {
	state *MessageBox
	th    *Theme
}

// MessageBoxOf returns the message box of state.
func MessageBoxOf(th *Theme, state *MessageBox) MessageBoxStyle {
	return MessageBoxStyle{state: state, th: th}
}

// Layout draws the open message box centered in the available space, above
// everything else in the window, and blocks pointer input to the widgets
// below. Call it from the root of the window. It draws nothing while the
// box is closed.
func (m MessageBoxStyle) Layout(gtx layout.Context) layout.Dimensions {
	th, s := m.th, m.state
	if !s.open {
		return layout.Dimensions{}
	}
	results := s.Buttons.results()

	// Input.
	for {
		e, ok := gtx.Event(key.Filter{Name: key.NameEscape})
		if !ok {
			break
		}
		if e, ok := e.(key.Event); ok && e.State == key.Press {
			if c := s.Buttons.cancel(); c != ResultNone {
				s.Close(c)
			}
		}
	}
	for {
		if _, ok := gtx.Event(pointer.Filter{Target: &s.blocker, Kinds: pointer.Press | pointer.Release | pointer.Move | pointer.Enter | pointer.Leave}); !ok {
			break
		}
	}
	if s.win.Update(gtx)&system.ActionClose != 0 {
		if c := s.Buttons.cancel(); c != ResultNone {
			s.Close(c)
		}
	}
	for i, r := range results {
		if s.clicks[i].Clicked(gtx) {
			s.Close(r)
		}
	}
	if !s.open {
		gtx.Execute(op.InvalidateCmd{})
		return layout.Dimensions{}
	}
	// Keep the keyboard focus inside the box.
	focused := -1
	for i := range results {
		if gtx.Focused(&s.clicks[i]) {
			focused = i
		}
	}
	for {
		e, ok := gtx.Event(key.Filter{Name: key.NameTab, Optional: key.ModShift})
		if !ok {
			break
		}
		if e, ok := e.(key.Event); ok && e.State == key.Press {
			step := 1
			if e.Modifiers.Contain(key.ModShift) {
				step = len(results) - 1
			}
			focused = (max(focused, 0) + step) % len(results)
			gtx.Execute(key.FocusCmd{Tag: &s.clicks[focused]})
		}
	}
	if s.focus || focused < 0 {
		s.focus = false
		def := 0
		for i, r := range results {
			if r == s.Default {
				def = i
			}
		}
		gtx.Execute(key.FocusCmd{Tag: &s.clicks[def]})
	}

	size := gtx.Constraints.Max
	macro := op.Record(gtx.Ops)
	area := clip.Rect{Max: size}.Push(gtx.Ops)
	event.Op(gtx.Ops, &s.blocker)
	area.Pop()

	dgtx := gtx
	dgtx.Constraints = layout.Exact(size)
	layout.Center.Layout(dgtx, func(gtx layout.Context) layout.Dimensions {
		win := WindowFrame(th, &s.win, s.Title)
		win.Actions = system.ActionClose
		win.Movable = false
		win.DropShadow = 2
		if s.Buttons.cancel() == ResultNone {
			win.Actions = 0
		}
		gtx.Constraints.Min = image.Pt(min(gtx.Dp(320), gtx.Constraints.Max.X), 0)
		return win.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			body := m.layoutBody(gtx)
			width := max(body.Size.X, gtx.Constraints.Min.X)
			st := op.Offset(image.Pt(0, body.Size.Y)).Push(gtx.Ops)
			gtx.Constraints.Min.X, gtx.Constraints.Max.X = width, width
			footer := m.layoutFooter(gtx, results)
			st.Pop()
			return layout.Dimensions{Size: image.Pt(width, body.Size.Y+footer.Size.Y)}
		})
	})
	op.Defer(gtx.Ops, macro.Stop())
	return layout.Dimensions{Size: size}
}

func (m MessageBoxStyle) layoutBody(gtx layout.Context) layout.Dimensions {
	th, s := m.th, m.state
	gtx.Constraints.Min = image.Point{}
	return layout.UniformInset(12).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				icon := s.Icon.Icon()
				if icon == NoIcon {
					return layout.Dimensions{}
				}
				return layout.Inset{Right: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return icon.LayoutSize(gtx, 32)
				})
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min.X = 0
				gtx.Constraints.Max.X = min(gtx.Constraints.Max.X, gtx.Dp(420))
				return Body(th, s.Text).Layout(gtx)
			}),
		)
	})
}

func (m MessageBoxStyle) layoutFooter(gtx layout.Context, results []MessageBoxResult) layout.Dimensions {
	th, s := m.th, m.state
	width := gtx.Constraints.Max.X
	line := px(gtx, 1)
	gtx.Constraints.Min = image.Pt(width, 0)
	macro := op.Record(gtx.Ops)
	dims := layout.Inset{Top: 6, Bottom: 6, Left: 8, Right: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		children := make([]layout.FlexChild, 0, 2*len(results))
		for i, r := range results {
			if i > 0 {
				children = append(children, layout.Rigid(layout.Spacer{Width: 4}.Layout))
			}
			children = append(children, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				b := Button(th, &s.clicks[i], r.String())
				b.MinWidth = 64
				return b.Layout(gtx)
			}))
		}
		return layout.Flex{Spacing: layout.SpaceStart, Alignment: layout.Middle}.Layout(gtx, children...)
	})
	call := macro.Stop()
	fillRect(gtx.Ops, th.BorderLight, image.Rect(0, 0, width, line))
	fillRect(gtx.Ops, th.BorderDark, image.Rect(0, line, width, 2*line))
	st := op.Offset(image.Pt(0, 2*line)).Push(gtx.Ops)
	call.Add(gtx.Ops)
	st.Pop()
	return layout.Dimensions{Size: image.Pt(width, dims.Size.Y+2*line)}
}
