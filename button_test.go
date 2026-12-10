package retro_test

import (
	"image"
	"testing"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/widget"

	retro "github.com/owen800q/Retro-Go"
)

func TestButtonRender(t *testing.T) {
	th := newTheme()
	var a, b, c widget.Clickable
	img := render(t, "buttons", 320, 60, th, func(gtx layout.Context) layout.Dimensions {
		defer op.Offset(image.Pt(10, 10)).Push(gtx.Ops).Pop()
		return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
			layout.Rigid(retro.Button(th, &a, "Execute").Layout),
			layout.Rigid(layout.Spacer{Width: 8}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return retro.Button(th, &b, "Disabled").Layout(gtx.Disabled())
			}),
			layout.Rigid(layout.Spacer{Width: 8}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				btn := retro.Button(th, &c, "Track Shipment")
				btn.Icon = retro.IconExport
				return btn.Layout(gtx)
			}),
		)
	})
	// Raised strong bevel: black outline, white top-left, dark bottom-right.
	wantPixel(t, img, 10, 10, th.BorderBlack, "outline")
	wantPixel(t, img, 11, 11, th.BorderLight, "highlight")
	wantPixel(t, img, 12, 32, th.BorderDark, "shadow")
	wantPixel(t, img, 10, 33, th.BorderBlack, "outline bottom")
	wantPixel(t, img, 10, 34, th.Surface, "below")
}
