package retro

import (
	"image"
	"image/color"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
)

// Glyph is a tiny pixel-art mark (arrow, check mark, caption button symbol)
// built from whole-pixel rectangles so it stays crisp at every scale.
type Glyph struct {
	Size  image.Point
	Rects []image.Rectangle
}

// The pixel glyphs shared by the controls.
var (
	GlyphArrowDown  = glyph(7, 4, 0, 0, 7, 1, 1, 1, 5, 1, 2, 2, 3, 1, 3, 3, 1, 1)
	GlyphArrowUp    = glyph(7, 4, 3, 0, 1, 1, 2, 1, 3, 1, 1, 2, 5, 1, 0, 3, 7, 1)
	GlyphArrowLeft  = glyph(4, 7, 3, 0, 1, 7, 2, 1, 1, 5, 1, 2, 1, 3, 0, 3, 1, 1)
	GlyphArrowRight = glyph(4, 7, 0, 0, 1, 7, 1, 1, 1, 5, 2, 2, 1, 3, 3, 3, 1, 1)
	GlyphCheck      = glyph(7, 7,
		6, 0, 1, 1, 5, 1, 2, 1, 0, 2, 1, 1, 4, 2, 3, 1, 0, 3, 2, 1,
		3, 3, 3, 1, 0, 4, 5, 1, 1, 5, 3, 1, 2, 6, 1, 1)
	GlyphClose = glyph(8, 7,
		0, 0, 2, 1, 6, 0, 2, 1, 1, 1, 2, 1, 5, 1, 2, 1, 2, 2, 4, 1, 3, 3, 2, 1,
		2, 4, 4, 1, 1, 5, 2, 1, 5, 5, 2, 1, 0, 6, 2, 1, 6, 6, 2, 1)
	GlyphMinimize = glyph(8, 7, 1, 5, 6, 2)
	GlyphMaximize = glyph(9, 8, 0, 0, 9, 2, 0, 2, 1, 5, 8, 2, 1, 5, 0, 7, 9, 1)
	GlyphRestore  = glyph(9, 9,
		2, 0, 7, 2, 8, 2, 1, 4, 7, 5, 1, 1, 0, 3, 7, 2, 0, 5, 1, 4, 6, 5, 1, 4, 0, 8, 7, 1)
	GlyphPlus  = glyph(5, 5, 0, 2, 5, 1, 2, 0, 1, 5)
	GlyphMinus = glyph(5, 5, 0, 2, 5, 1)
	GlyphGrip  = glyph(3, 5, 0, 0, 1, 1, 2, 0, 1, 1, 0, 2, 1, 1, 2, 2, 1, 1, 0, 4, 1, 1, 2, 4, 1, 1)
)

// glyph builds a Glyph from a w×h box and x, y, w, h quadruples.
func glyph(w, h int, quads ...int) Glyph {
	g := Glyph{Size: image.Pt(w, h)}
	for i := 0; i+3 < len(quads); i += 4 {
		x, y := quads[i], quads[i+1]
		g.Rects = append(g.Rects, image.Rect(x, y, x+quads[i+2], y+quads[i+3]))
	}
	return g
}

// Layout paints the glyph in color c. One glyph pixel covers a whole number
// of device pixels.
func (g Glyph) Layout(gtx layout.Context, c color.NRGBA) layout.Dimensions {
	s := px(gtx, 1)
	g.paint(gtx.Ops, c, image.Point{}, s)
	return layout.Dimensions{Size: g.Size.Mul(s)}
}

// paintCentered paints the glyph centered in r, shifted by off pixels.
func (g Glyph) paintCentered(gtx layout.Context, c color.NRGBA, r image.Rectangle, off image.Point) {
	s := px(gtx, 1)
	sz := g.Size.Mul(s)
	// Round towards the top-left like WPF's layout rounding does for
	// centered content.
	o := image.Pt(r.Min.X+(r.Dx()-sz.X)/2, r.Min.Y+(r.Dy()-sz.Y)/2).Add(off)
	g.paint(gtx.Ops, c, o, s)
}

func (g Glyph) paint(ops *op.Ops, c color.NRGBA, at image.Point, scale int) {
	if c.A == 0 {
		return
	}
	paint.ColorOp{Color: c}.Add(ops)
	for _, r := range g.Rects {
		rr := image.Rectangle{Min: r.Min.Mul(scale).Add(at), Max: r.Max.Mul(scale).Add(at)}
		st := clip.Rect(rr).Push(ops)
		paint.PaintOp{}.Add(ops)
		st.Pop()
	}
}
