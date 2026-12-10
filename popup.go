package retro

import (
	"image"

	"gioui.org/io/event"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
)

// popup draws a widget in a deferred layer above everything else in the
// window (drop-down lists, menus, calendars). A window-sized scrim below
// the popup reports presses outside of it so the owner can close it.
type popup struct {
	scrim bool // event tags: only their addresses matter
	body  bool
}

// update consumes the pending scrim events and reports whether the popup
// should be dismissed (a press outside of it, or Escape).
func (p *popup) update(gtx layout.Context) (dismissed bool) {
	for {
		e, ok := gtx.Event(
			pointer.Filter{Target: &p.scrim, Kinds: pointer.Press},
			key.Filter{Name: key.NameEscape},
		)
		if !ok {
			break
		}
		switch e := e.(type) {
		case pointer.Event:
			if e.Kind == pointer.Press {
				dismissed = true
			}
		case key.Event:
			if e.State == key.Press {
				dismissed = true
			}
		}
	}
	for {
		if _, ok := gtx.Event(pointer.Filter{Target: &p.body, Kinds: pointer.Press | pointer.Release | pointer.Scroll}); !ok {
			break
		}
	}
	return dismissed
}

// layout defers w, drawn at offset off from the current origin. With
// passThrough the scrim lets pointer events reach the widgets below it, so
// that, for example, the other menu bar headers stay hoverable.
func (p *popup) layout(gtx layout.Context, off image.Point, passThrough bool, w layout.Widget) {
	macro := op.Record(gtx.Ops)

	const huge = 1 << 20
	if passThrough {
		pass := pointer.PassOp{}.Push(gtx.Ops)
		st := clip.Rect(image.Rect(-huge, -huge, huge, huge)).Push(gtx.Ops)
		event.Op(gtx.Ops, &p.scrim)
		st.Pop()
		pass.Pop()
	} else {
		st := clip.Rect(image.Rect(-huge, -huge, huge, huge)).Push(gtx.Ops)
		event.Op(gtx.Ops, &p.scrim)
		st.Pop()
	}

	ot := op.Offset(off).Push(gtx.Ops)
	cgtx := gtx
	cgtx.Constraints.Min = image.Point{}
	body := op.Record(gtx.Ops)
	dims := w(cgtx)
	call := body.Stop()
	bs := clip.Rect{Max: dims.Size}.Push(gtx.Ops)
	event.Op(gtx.Ops, &p.body)
	bs.Pop()
	call.Add(gtx.Ops)
	ot.Pop()

	op.Defer(gtx.Ops, macro.Stop())
}
