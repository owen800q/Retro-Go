package retro

import (
	"image"
	"image/color"

	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
	"gioui.org/widget"
)

// EditorStyle is the white sunken text field. It turns pale yellow while it
// has the keyboard focus and pink when Error is set.
type EditorStyle struct {
	Font     font.Font
	TextSize unit.Sp
	Color    color.NRGBA
	// Hint is the italic placeholder shown while the field is empty and
	// not focused.
	Hint      string
	HintColor color.NRGBA
	// SelectionColor is the background of selected text.
	SelectionColor color.NRGBA
	// Error tints the field pink.
	Error bool
	// Width fixes the width of the field. Zero fills the available width.
	Width unit.Dp
	// MinHeight is 22 (20px plus the 1px black outline) for single-line
	// fields.
	MinHeight unit.Dp

	Editor *widget.Editor
	th     *Theme
}

// Editor returns a text field for editor. Set editor.SingleLine for the
// usual one-line input and editor.Mask for a password box.
func Editor(th *Theme, editor *widget.Editor, hint string) EditorStyle {
	sel := th.HeaderBlue2
	sel.A = 0x66
	return EditorStyle{
		Font:           font.Font{Typeface: th.Face},
		TextSize:       th.TextSize,
		Color:          th.Foreground,
		Hint:           hint,
		HintColor:      th.ForegroundMuted,
		SelectionColor: sel,
		MinHeight:      22,
		Editor:         editor,
		th:             th,
	}
}

// PasswordBox returns a single-line text field that masks its content with
// asterisks.
func PasswordBox(th *Theme, editor *widget.Editor) EditorStyle {
	editor.SingleLine = true
	if editor.Mask == 0 {
		editor.Mask = '•'
	}
	return Editor(th, editor, "")
}

// Layout draws the field.
func (e EditorStyle) Layout(gtx layout.Context) layout.Dimensions {
	th := e.th
	// Process input first so that the focus state is current.
	for {
		if _, ok := e.Editor.Update(gtx); !ok {
			break
		}
	}
	enabled := gtx.Enabled()
	focused := gtx.Focused(e.Editor)
	bg, fg := e.background(enabled, focused)

	if e.Width > 0 {
		w := gtx.Constraints.Constrain(image.Pt(gtx.Dp(e.Width), 0)).X
		gtx.Constraints.Min.X, gtx.Constraints.Max.X = w, w
	} else {
		gtx.Constraints.Min.X = gtx.Constraints.Max.X
	}
	gtx.Constraints.Min.Y = max(gtx.Constraints.Min.Y, min(gtx.Dp(e.MinHeight), gtx.Constraints.Max.Y))

	bev := th.Bevel(BevelSunkenStrong, Solid(bg))
	bev.Padding = layout.Inset{Left: 3, Right: 3}
	if !e.Editor.SingleLine {
		bev.Padding.Top, bev.Padding.Bottom = 1, 1
	}
	return bev.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		box := gtx.Constraints.Min
		inner := func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min.Y = 0
			if e.Editor.Len() == 0 && !focused && e.Hint != "" {
				l := Label(th, e.TextSize, e.Hint)
				l.Font = e.Font
				l.Font.Style = font.Italic
				l.Color = e.HintColor
				l.MaxLines = 1
				m := op.Record(gtx.Ops)
				l.Layout(gtx)
				hint := m.Stop()
				dims := e.Editor.Layout(gtx, th.Shaper, e.Font, e.TextSize, colorCall(gtx.Ops, fg), colorCall(gtx.Ops, e.SelectionColor))
				hint.Add(gtx.Ops)
				return dims
			}
			return e.Editor.Layout(gtx, th.Shaper, e.Font, e.TextSize, colorCall(gtx.Ops, fg), colorCall(gtx.Ops, e.SelectionColor))
		}
		if !e.Editor.SingleLine {
			return inner(gtx)
		}
		// Center the single line vertically.
		m := op.Record(gtx.Ops)
		dims := inner(gtx)
		call := m.Stop()
		y := max(0, (box.Y-dims.Size.Y)/2)
		st := op.Offset(image.Pt(0, y)).Push(gtx.Ops)
		call.Add(gtx.Ops)
		st.Pop()
		return layout.Dimensions{Size: image.Pt(dims.Size.X, max(box.Y, dims.Size.Y))}
	})
}

func (e EditorStyle) background(enabled, focused bool) (bg, fg color.NRGBA) {
	th := e.th
	bg, fg = th.SurfaceInset, e.Color
	switch {
	case !enabled:
		return th.Surface2, th.ForegroundDisabled
	case e.Error:
		bg = th.InputErrorBackground
	case focused && !e.Editor.ReadOnly:
		bg = th.InputFocusBackground
	case e.Editor.ReadOnly:
		bg = th.Surface3
	}
	return bg, fg
}
