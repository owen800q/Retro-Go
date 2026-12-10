package retro

import (
	"image"

	"gioui.org/font"
	"gioui.org/io/semantic"
	"gioui.org/io/system"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/unit"
	"gioui.org/widget"
)

// Window holds the state of the retro window chrome: the caption buttons
// and the title bar move area.
//
// Create the app.Window with app.Decorated(false), set Maximized from
// app.ConfigEvent and pass the actions returned by Update to
// app.Window.Perform:
//
//	case app.ConfigEvent:
//		win.Maximized = e.Config.Mode == app.Maximized
//	case app.FrameEvent:
//		gtx := app.NewContext(&ops, e)
//		w.Perform(win.Update(gtx))
//		retro.WindowFrame(th, &win, "Title").Layout(gtx, content)
type Window struct {
	// Maximized selects the restore glyph for the maximize button.
	Maximized bool

	deco widget.Decorations
}

// Update returns the window actions requested by the user through the
// caption buttons since the last call.
func (w *Window) Update(gtx layout.Context) system.Action {
	w.deco.Maximized = w.Maximized
	return w.deco.Update(gtx)
}

// WindowStyle is the window chrome: a raised frame, the navy gradient
// title bar with an icon, a bold white title and beveled caption buttons.
type WindowStyle struct {
	Title string
	// Icon is the 14px icon left of the title; NoIcon hides it.
	Icon Icon
	// Actions selects the caption buttons: any of system.ActionMinimize,
	// system.ActionMaximize and system.ActionClose.
	Actions system.Action
	// TitleBarContent is drawn between the title and the caption buttons.
	TitleBarContent layout.Widget
	// Background of the client area (the theme surface by default).
	Background Brush
	// HideFrame omits the outer raised frame, for example while the window
	// is maximized.
	HideFrame bool
	// Movable makes the title bar drag the window (true by default).
	Movable  bool
	TextSize unit.Sp
	// DropShadow is the offset of the hard drop shadow of dialogs.
	DropShadow unit.Dp

	state *Window
	th    *Theme
}

// WindowFrame returns the window chrome with all three caption buttons.
func WindowFrame(th *Theme, state *Window, title string) WindowStyle {
	return WindowStyle{
		Title:      title,
		Actions:    system.ActionMinimize | system.ActionMaximize | system.ActionClose,
		Background: Solid(th.Surface),
		Movable:    true,
		TextSize:   FontSizeMD,
		state:      state,
		th:         th,
	}
}

// Layout draws the chrome around content. The frame is as large as the
// title bar plus the content: a root window with exact constraints fills
// the whole window, a dialog shrinks to its content.
func (w WindowStyle) Layout(gtx layout.Context, content layout.Widget) layout.Dimensions {
	th := w.th
	kind := BevelRaisedStrong
	if w.HideFrame {
		kind = BevelNone
	}
	bev := th.Bevel(kind, w.Background)
	bev.DropShadow = w.DropShadow
	return bev.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		// Measure the title bar; it is drawn once the content width is known.
		m := op.Record(gtx.Ops)
		barH := w.LayoutTitleBar(gtx).Size.Y
		m.Stop()

		cgtx := gtx
		cgtx.Constraints.Max.Y = max(0, gtx.Constraints.Max.Y-barH)
		cgtx.Constraints.Min.Y = max(0, gtx.Constraints.Min.Y-barH)
		var dims layout.Dimensions
		st := op.Offset(image.Pt(0, barH)).Push(gtx.Ops)
		cl := clip.Rect{Max: cgtx.Constraints.Max}.Push(gtx.Ops)
		if content != nil {
			dims = content(cgtx)
		} else {
			dims.Size = cgtx.Constraints.Min
		}
		cl.Pop()
		st.Pop()

		bgtx := gtx
		bgtx.Constraints.Max.X = max(dims.Size.X, gtx.Constraints.Min.X)
		w.LayoutTitleBar(bgtx)
		return layout.Dimensions{Size: image.Pt(bgtx.Constraints.Max.X, barH+dims.Size.Y)}
	})
}

// LayoutTitleBar draws only the title bar, filling the available width.
func (w WindowStyle) LayoutTitleBar(gtx layout.Context) layout.Dimensions {
	th := w.th
	width := gtx.Constraints.Max.X
	gtx.Constraints.Min = image.Point{}

	m := op.Record(gtx.Ops)
	dims := layout.Inset{Top: 3, Bottom: 3, Left: 6, Right: 6}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Min.X = gtx.Constraints.Max.X
		children := make([]layout.FlexChild, 0, 8)
		children = append(children, layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			title := func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min.X = gtx.Constraints.Max.X
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						if w.Icon == NoIcon {
							return layout.Dimensions{}
						}
						return layout.Inset{Right: 6}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
							return w.Icon.LayoutSize(gtx, 14)
						})
					}),
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						l := Label(th, w.TextSize, w.Title)
						l.Font.Weight = font.Bold
						l.Color = th.ForegroundOnHeader
						l.Shadow = th.TextShadow
						l.ShadowOffset = image.Pt(0, 1)
						l.MaxLines = 1
						return l.Layout(gtx)
					}),
				)
			}
			if w.Movable {
				return w.state.deco.LayoutMove(gtx, title)
			}
			return title(gtx)
		}))
		if w.TitleBarContent != nil {
			children = append(children, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Inset{Right: 6}.Layout(gtx, w.TitleBarContent)
			}))
		}
		first := true
		caption := func(action system.Action, glyph Glyph, label string) {
			if w.Actions&action == 0 {
				return
			}
			gap := unit.Dp(6)
			if first {
				gap = 0
			}
			first = false
			children = append(children, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Inset{Left: gap}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return w.layoutCaption(gtx, w.state.deco.Clickable(action), glyph, label)
				})
			}))
		}
		caption(system.ActionMinimize, GlyphMinimize, "Minimize")
		if w.state.Maximized {
			caption(system.ActionMaximize, GlyphRestore, "Restore")
		} else {
			caption(system.ActionMaximize, GlyphMaximize, "Maximize")
		}
		caption(system.ActionClose, GlyphClose, "Close")
		return layout.Flex{Alignment: layout.Middle}.Layout(gtx, children...)
	})
	call := m.Stop()

	line := px(gtx, 1)
	size := image.Pt(width, dims.Size.Y+line)
	th.Gradients.TitleBar.Paint(gtx.Ops, image.Rect(0, 0, width, dims.Size.Y))
	fillRect(gtx.Ops, th.TitleBarBorder, image.Rect(0, dims.Size.Y, width, size.Y))
	call.Add(gtx.Ops)
	return layout.Dimensions{Size: size}
}

func (w WindowStyle) layoutCaption(gtx layout.Context, click *widget.Clickable, glyph Glyph, label string) layout.Dimensions {
	th := w.th
	gtx.Constraints = layout.Exact(image.Pt(gtx.Dp(16), gtx.Dp(14)))
	return click.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		semantic.Button.Add(gtx.Ops)
		semantic.DescriptionOp(label).Add(gtx.Ops)
		size := gtx.Constraints.Min
		bev := th.Bevel(BevelRaised, Solid(th.Surface))
		fg := th.Foreground
		off := image.Point{}
		switch {
		case !gtx.Enabled():
			fg.A = 0x66
		case click.Pressed():
			bev.Kind = BevelSunken
			off = image.Pt(px(gtx, 1), px(gtx, 1))
		case click.Hovered():
			bev.Background = Solid(th.AccentSoft)
		}
		bev.Paint(gtx, size)
		glyph.paintCentered(gtx, fg, image.Rectangle{Max: size}, off)
		return layout.Dimensions{Size: size}
	})
}
