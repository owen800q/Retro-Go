package retro

import (
	"image"
	"image/color"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
	"gioui.org/widget"
)

// TreeNode is a node of a tree view. The node itself holds its expansion
// and input state, so keep the same nodes between frames.
type TreeNode struct {
	Text     string
	Children []*TreeNode
	Expanded bool

	toggle widget.Clickable
	click  widget.Clickable
}

// Tree holds the state of a tree view.
type Tree struct {
	// Selected is the selected node, or nil.
	Selected *TreeNode
	ListState

	changed bool
	rows    []treeRow
}

type treeRow struct {
	node  *TreeNode
	depth int
}

// Changed reports whether the user changed the selection since the last
// call.
func (t *Tree) Changed() bool {
	c := t.changed
	t.changed = false
	return c
}

// TreeViewStyle is a white sunken tree with boxed +/- expanders. The
// selected node is solid amber.
type TreeViewStyle struct {
	Roots    []*TreeNode
	TextSize unit.Sp

	state *Tree
	th    *Theme
}

// TreeView returns a tree view showing roots.
func TreeView(th *Theme, state *Tree, roots []*TreeNode) TreeViewStyle {
	return TreeViewStyle{Roots: roots, TextSize: th.TextSize, state: state, th: th}
}

// Layout draws the tree. It fills the available width and the minimum
// height constraint.
func (t TreeViewStyle) Layout(gtx layout.Context) layout.Dimensions {
	th, s := t.th, t.state
	s.rows = s.rows[:0]
	var walk func(nodes []*TreeNode, depth int)
	walk = func(nodes []*TreeNode, depth int) {
		for _, n := range nodes {
			if n.toggle.Clicked(gtx) && len(n.Children) > 0 {
				n.Expanded = !n.Expanded
			}
			for {
				c, ok := n.click.Update(gtx)
				if !ok {
					break
				}
				if s.Selected != n {
					s.Selected = n
					s.changed = true
				}
				if c.NumClicks > 1 && len(n.Children) > 0 {
					n.Expanded = !n.Expanded
				}
			}
			s.rows = append(s.rows, treeRow{n, depth})
			if n.Expanded {
				walk(n.Children, depth+1)
			}
		}
	}
	walk(t.Roots, 0)

	bg := th.SurfaceInset
	if !gtx.Enabled() {
		bg = th.Surface2
	}
	bev := th.Bevel(BevelSunkenStrong, Solid(bg))
	bev.Padding = layout.UniformInset(2)
	gtx.Constraints.Min.X = gtx.Constraints.Max.X
	return bev.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return List(th, &s.ListState).Layout(gtx, len(s.rows), func(gtx layout.Context, i int) layout.Dimensions {
			return t.layoutRow(gtx, s.rows[i])
		})
	})
}

func (t TreeViewStyle) layoutRow(gtx layout.Context, row treeRow) layout.Dimensions {
	th, s := t.th, t.state
	n := row.node
	cell := gtx.Dp(16)
	indent := row.depth * cell
	gtx.Constraints.Min = image.Point{}

	// Header: 3,1 padding; pale amber on hover, amber when selected.
	hst := op.Offset(image.Pt(indent+cell, 0)).Push(gtx.Ops)
	hd := n.click.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		fg := th.Foreground
		var bg color.NRGBA
		switch {
		case !gtx.Enabled():
			fg = th.ForegroundDisabled
		case s.Selected == n:
			bg, fg = th.Accent, th.ForegroundOnAccent
		case n.click.Hovered():
			bg = th.AccentPale
		}
		m := op.Record(gtx.Ops)
		dims := layout.Inset{Top: 1, Bottom: 1, Left: 3, Right: 3}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			l := Label(th, t.TextSize, n.Text)
			l.Color = fg
			l.MaxLines = 1
			return l.Layout(gtx)
		})
		call := m.Stop()
		fillRect(gtx.Ops, bg, image.Rectangle{Max: dims.Size})
		call.Add(gtx.Ops)
		return dims
	})
	hst.Pop()
	h := max(hd.Size.Y, cell)

	if len(n.Children) > 0 {
		est := op.Offset(image.Pt(indent, (h-cell)/2)).Push(gtx.Ops)
		n.toggle.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			// 9px box: dark 1px border, white fill, pixel plus / minus.
			b := px(gtx, 9)
			o := (cell - b) / 2
			r := image.Rect(o, o, o+b, o+b)
			fillRect(gtx.Ops, th.SurfaceInset, r)
			ringRect(gtx.Ops, th.BorderDark, r, px(gtx, 1))
			g := GlyphPlus
			if n.Expanded {
				g = GlyphMinus
			}
			g.paint(gtx.Ops, th.Foreground, r.Min.Add(image.Pt(px(gtx, 2), px(gtx, 2))), px(gtx, 1))
			return layout.Dimensions{Size: image.Pt(cell, cell)}
		})
		est.Pop()
	}
	return layout.Dimensions{Size: image.Pt(indent+cell+hd.Size.X, h)}
}
