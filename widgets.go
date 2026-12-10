package retro

import (
	"image"
	"image/color"
	"strconv"

	"gioui.org/font"
	"gioui.org/io/pointer"
	"gioui.org/io/semantic"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget"
)

// Tone is the semantic color of tags and message strips.
type Tone uint8

const (
	ToneNone Tone = iota
	ToneInfo
	ToneWarning
	ToneError
	ToneSuccess
)

func (t Tone) String() string {
	switch t {
	case ToneInfo:
		return "Info"
	case ToneWarning:
		return "Warning"
	case ToneError:
		return "Error"
	case ToneSuccess:
		return "Success"
	}
	return "None"
}

// Icon returns the status icon of the tone, or NoIcon for ToneNone.
func (t Tone) Icon() Icon {
	switch t {
	case ToneInfo:
		return IconInfo
	case ToneWarning:
		return IconWarning
	case ToneError:
		return IconError
	case ToneSuccess:
		return IconSuccess
	}
	return NoIcon
}

// toneColors returns the text, background and border colors of a tone.
func (th *Theme) toneColors(t Tone) (fg, bg, border color.NRGBA) {
	switch t {
	case ToneInfo:
		return th.StatusInfo, th.StatusInfoBackground, th.StatusInfo
	case ToneWarning:
		return th.StatusWarningText, th.StatusWarningBackground, th.StatusWarning
	case ToneError:
		return white, th.StatusError, th.StatusErrorBorder
	case ToneSuccess:
		return th.StatusSuccess, th.StatusSuccessBackground, th.StatusSuccess
	}
	return th.Foreground, th.Surface2, th.BorderMid
}

// TagStyle is the small status tag: 10px text in a 1px tone-colored box.
type TagStyle struct {
	Text string
	Tone Tone
	// Close, when set, adds a bold × that reports clicks to it.
	Close *widget.Clickable

	th *Theme
}

// Tag returns a status tag.
func Tag(th *Theme, tone Tone, txt string) TagStyle {
	return TagStyle{Text: txt, Tone: tone, th: th}
}

// Layout draws the tag.
func (t TagStyle) Layout(gtx layout.Context) layout.Dimensions {
	th := t.th
	fg, bg, border := th.toneColors(t.Tone)
	gtx.Constraints.Min = image.Point{}
	bev := th.Bevel(BevelFlat, Solid(bg))
	bev.Colors.Flat = border
	bev.Padding = layout.Inset{Left: 5, Right: 5}
	return bev.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				l := Label(th, FontSizeXS, t.Text)
				l.Color = fg
				l.MaxLines = 1
				return l.Layout(gtx)
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				if t.Close == nil {
					return layout.Dimensions{}
				}
				return layout.Inset{Left: 3}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return closeCross(gtx, th, t.Close, fg, FontSizeXS)
				})
			}),
		)
	})
}

// closeCross is the bold × of closable tags and message strips.
func closeCross(gtx layout.Context, th *Theme, click *widget.Clickable, fg color.NRGBA, size unit.Sp) layout.Dimensions {
	return click.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		semantic.Button.Add(gtx.Ops)
		semantic.DescriptionOp("Close").Add(gtx.Ops)
		l := Label(th, size, "×")
		l.Font.Weight = font.Bold
		l.Color = fg
		if !click.Hovered() {
			l.Color.A = uint8(uint32(l.Color.A) * 0xCC / 0xFF)
		}
		dims := layout.Inset{Left: 2, Right: 1}.Layout(gtx, l.Layout)
		st := clip.Rect{Max: dims.Size}.Push(gtx.Ops)
		pointer.CursorPointer.Add(gtx.Ops)
		st.Pop()
		return dims
	})
}

// MessageStripStyle is the inline message: a status icon, the text and an
// optional × in a 1px tone-colored box across the available width.
type MessageStripStyle struct {
	Text string
	Tone Tone
	// Icon overrides the icon of the tone.
	Icon Icon
	// HideIcon omits the icon.
	HideIcon bool
	// Close, when set, adds a × that reports clicks to it.
	Close *widget.Clickable

	th *Theme
}

// MessageStrip returns an inline message.
func MessageStrip(th *Theme, tone Tone, txt string) MessageStripStyle {
	return MessageStripStyle{Text: txt, Tone: tone, Icon: tone.Icon(), th: th}
}

// Layout draws the strip.
func (m MessageStripStyle) Layout(gtx layout.Context) layout.Dimensions {
	th := m.th
	_, bg, border := th.toneColors(m.Tone)
	fg := th.Foreground
	if m.Tone == ToneError {
		fg = white
	}
	gtx.Constraints.Min = image.Pt(gtx.Constraints.Max.X, 0)
	bev := th.Bevel(BevelFlat, Solid(bg))
	bev.Colors.Flat = border
	bev.Padding = layout.Inset{Top: 2, Bottom: 2, Left: 5, Right: 5}
	return bev.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				if m.HideIcon || m.Icon == NoIcon {
					return layout.Dimensions{}
				}
				return layout.Inset{Right: 6}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return m.Icon.LayoutSize(gtx, 14)
				})
			}),
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				l := Label(th, th.TextSize, m.Text)
				l.Color = fg
				return l.Layout(gtx)
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				if m.Close == nil {
					return layout.Dimensions{}
				}
				return layout.Inset{Left: 6}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return closeCross(gtx, th, m.Close, fg, FontSizeMD)
				})
			}),
		)
	})
}

// FormatBadge formats a badge count: counts above max show as "max+".
func FormatBadge(count, max int) string {
	if max > 0 && count > max {
		return strconv.Itoa(max) + "+"
	}
	return strconv.Itoa(count)
}

// BadgeStyle overlays a red count bubble on the top-right corner of a
// widget.
type BadgeStyle struct {
	Count int
	// Max is the largest count shown as a number (99 by default).
	Max int
	// ShowZero shows the bubble for a zero count.
	ShowZero bool
	// Text replaces the formatted count.
	Text string

	th *Theme
}

// Badge returns a count badge.
func Badge(th *Theme, count int) BadgeStyle {
	return BadgeStyle{Count: count, Max: 99, th: th}
}

// Visible reports whether the bubble is shown.
func (b BadgeStyle) Visible() bool {
	return b.Text != "" || b.Count > 0 || (b.Count == 0 && b.ShowZero)
}

// Layout draws w with the bubble over its top-right corner. The bubble
// overhangs the widget by 5dp and does not take part in the layout.
func (b BadgeStyle) Layout(gtx layout.Context, w layout.Widget) layout.Dimensions {
	th := b.th
	dims := w(gtx)
	if !b.Visible() {
		return dims
	}
	txt := b.Text
	if txt == "" {
		txt = FormatBadge(b.Count, b.Max)
	}
	bgtx := gtx
	bgtx.Constraints = layout.Constraints{Max: image.Pt(1<<16, 1<<16)}
	m := op.Record(gtx.Ops)
	l := Label(th, 9, txt)
	l.Font.Weight = font.Bold
	l.Color = white
	l.MaxLines = 1
	td := l.Layout(bgtx)
	label := m.Stop()

	h := gtx.Dp(14)
	inner := image.Pt(max(h, td.Size.X+2*gtx.Dp(3)), h)
	pad := gtx.Dp(1)
	outer := inner.Add(image.Pt(2*pad, 2*pad))
	over := gtx.Dp(5)
	st := op.Offset(image.Pt(dims.Size.X-outer.X+over, -over)).Push(gtx.Ops)
	pill(gtx.Ops, white, image.Rectangle{Max: outer})
	pill(gtx.Ops, th.StatusError, image.Rectangle{Min: image.Pt(pad, pad), Max: image.Pt(pad+inner.X, pad+inner.Y)})
	lst := op.Offset(image.Pt(pad+(inner.X-td.Size.X)/2, pad+(inner.Y-td.Size.Y)/2)).Push(gtx.Ops)
	label.Add(gtx.Ops)
	lst.Pop()
	st.Pop()
	return dims
}

// pill fills r with fully rounded ends.
func pill(ops *op.Ops, c color.NRGBA, r image.Rectangle) {
	rr := min(r.Dx(), r.Dy()) / 2
	st := clip.UniformRRect(r, rr).Push(ops)
	paint.ColorOp{Color: c}.Add(ops)
	paint.PaintOp{}.Add(ops)
	st.Pop()
}

// AvatarStyle is the round avatar: initials or an image inside a dark
// outline and a white ring.
type AvatarStyle struct {
	Initials string
	// Size is the diameter without the outline (32 by default).
	Size unit.Dp
	// Background fills the circle behind the initials.
	Background Brush
	// Color of the initials.
	Color color.NRGBA
	// Image, when set, replaces the initials. It is scaled to cover the
	// circle.
	Image *paint.ImageOp

	th *Theme
}

// Avatar returns an avatar showing initials on the blue avatar gradient.
func Avatar(th *Theme, initials string) AvatarStyle {
	return AvatarStyle{
		Initials:   initials,
		Size:       32,
		Background: th.Gradients.Avatar,
		Color:      th.ForegroundOnHeader,
		th:         th,
	}
}

// Layout draws the avatar.
func (a AvatarStyle) Layout(gtx layout.Context) layout.Dimensions {
	th := a.th
	t := px(gtx, 1)
	size := gtx.Dp(a.Size) + 2*t
	full := image.Rectangle{Max: image.Pt(size, size)}
	disc := func(r image.Rectangle, c color.NRGBA) {
		st := clip.Ellipse(r).Push(gtx.Ops)
		paint.ColorOp{Color: c}.Add(gtx.Ops)
		paint.PaintOp{}.Add(gtx.Ops)
		st.Pop()
	}
	disc(full, th.BorderDark)
	disc(full.Inset(t), white)
	fill := full.Inset(t + px(gtx, 2))
	st := clip.Ellipse(fill).Push(gtx.Ops)
	switch {
	case a.Image != nil:
		is := a.Image.Size()
		if is.X > 0 && is.Y > 0 {
			scale := max(float32(fill.Dx())/float32(is.X), float32(fill.Dy())/float32(is.Y))
			off := image.Pt(fill.Min.X+(fill.Dx()-int(float32(is.X)*scale))/2, fill.Min.Y+(fill.Dy()-int(float32(is.Y)*scale))/2)
			ost := op.Offset(off).Push(gtx.Ops)
			ast := op.Affine(scaleAffine(scale)).Push(gtx.Ops)
			a.Image.Add(gtx.Ops)
			paint.PaintOp{}.Add(gtx.Ops)
			ast.Pop()
			ost.Pop()
		}
	default:
		if a.Background != nil {
			a.Background.Paint(gtx.Ops, fill)
		}
	}
	st.Pop()
	if a.Image == nil && a.Initials != "" {
		l := Label(th, FontSizeSM, a.Initials)
		l.Font.Weight = font.Bold
		l.Color = a.Color
		l.MaxLines = 1
		lgtx := gtx
		lgtx.Constraints = layout.Constraints{Max: image.Pt(1<<16, 1<<16)}
		m := op.Record(gtx.Ops)
		td := l.Layout(lgtx)
		call := m.Stop()
		ost := op.Offset(image.Pt((size-td.Size.X)/2, (size-td.Size.Y)/2)).Push(gtx.Ops)
		call.Add(gtx.Ops)
		ost.Pop()
	}
	return layout.Dimensions{Size: full.Max}
}

// Breadcrumb holds the state of a breadcrumb trail.
type Breadcrumb struct {
	clicks  []widget.Clickable
	clicked int // index + 1
}

// Clicked returns the index of the item the user clicked since the last
// call.
func (b *Breadcrumb) Clicked() (index int, ok bool) {
	if b.clicked == 0 {
		return 0, false
	}
	index = b.clicked - 1
	b.clicked = 0
	return index, true
}

// BreadcrumbStyle is the navigation trail: underlined links separated by
// "›", ending in the bold current item.
type BreadcrumbStyle struct {
	Items    []string
	TextSize unit.Sp

	state *Breadcrumb
	th    *Theme
}

// BreadcrumbOf returns a breadcrumb trail; the last item is the current
// location.
func BreadcrumbOf(th *Theme, state *Breadcrumb, items ...string) BreadcrumbStyle {
	return BreadcrumbStyle{Items: items, TextSize: th.TextSize, state: state, th: th}
}

// Layout draws the trail.
func (b BreadcrumbStyle) Layout(gtx layout.Context) layout.Dimensions {
	th, s := b.th, b.state
	if len(s.clicks) < len(b.Items) {
		s.clicks = append(s.clicks, make([]widget.Clickable, len(b.Items)-len(s.clicks))...)
	}
	for i := range b.Items {
		if s.clicks[i].Clicked(gtx) {
			s.clicked = i + 1
		}
	}
	children := make([]layout.FlexChild, 0, 2*len(b.Items))
	for i, item := range b.Items {
		if i > 0 {
			children = append(children, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				l := Label(th, b.TextSize, "›")
				l.Color = th.ForegroundMuted
				return layout.Inset{Left: 4, Right: 4}.Layout(gtx, l.Layout)
			}))
		}
		if i == len(b.Items)-1 {
			children = append(children, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				l := Label(th, b.TextSize, item)
				l.Font.Weight = font.Bold
				l.MaxLines = 1
				return l.Layout(gtx)
			}))
			continue
		}
		children = append(children, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			l := Link(th, &s.clicks[i], item)
			l.Label.Size = b.TextSize
			l.Label.MaxLines = 1
			return l.Layout(gtx)
		}))
	}
	gtx.Constraints.Min = image.Point{}
	return layout.Flex{Alignment: layout.Baseline}.Layout(gtx, children...)
}

// PageKind is the kind of a pagination button.
type PageKind uint8

const (
	PageNumber PageKind = iota
	PagePrevious
	PageNext
	PageEllipsis
)

// PageItem is one button of a pagination bar.
type PageItem struct {
	Kind PageKind
	// Page is the 1-based page the button navigates to (zero for an
	// ellipsis).
	Page int
	// Enabled is false for the ellipsis and for Previous/Next at the ends.
	Enabled bool
	// Current marks the button of the current page.
	Current bool
}

// BuildPages returns the buttons of a pagination bar: Previous, up to
// maxVisible page slots (at least 5) with "…" for skipped ranges, and Next.
func BuildPages(current, pageCount, maxVisible int) []PageItem {
	pageCount = max(pageCount, 1)
	current = min(max(current, 1), pageCount)
	maxVisible = max(maxVisible, 5)

	items := []PageItem{{Kind: PagePrevious, Page: current - 1, Enabled: current > 1}}
	number := func(from, to int) {
		for p := from; p <= to; p++ {
			items = append(items, PageItem{Kind: PageNumber, Page: p, Enabled: true, Current: p == current})
		}
	}
	ellipsis := func() { items = append(items, PageItem{Kind: PageEllipsis}) }
	switch {
	case pageCount <= maxVisible:
		number(1, pageCount)
	case current <= maxVisible-3:
		number(1, maxVisible-2)
		ellipsis()
		number(pageCount, pageCount)
	case current >= pageCount-(maxVisible-4):
		number(1, 1)
		ellipsis()
		number(pageCount-(maxVisible-3), pageCount)
	default:
		window := maxVisible - 4
		start := current - (window-1)/2
		number(1, 1)
		ellipsis()
		number(start, start+window-1)
		ellipsis()
		number(pageCount, pageCount)
	}
	return append(items, PageItem{Kind: PageNext, Page: current + 1, Enabled: current < pageCount})
}

// Pager holds the state of a pagination bar.
type Pager struct {
	// Page is the current 1-based page.
	Page int

	items   []PageItem
	clicks  []widget.Clickable
	changed bool
}

// Changed reports whether the user navigated to another page since the
// last call.
func (p *Pager) Changed() bool {
	c := p.changed
	p.changed = false
	return c
}

// PaginationStyle is the page navigator: small raised buttons with the
// current page solid amber.
type PaginationStyle struct {
	PageCount int
	// MaxVisible is the number of page slots (7 by default, at least 5).
	MaxVisible int
	TextSize   unit.Sp

	state *Pager
	th    *Theme
}

// Pagination returns a page navigator for pageCount pages.
func Pagination(th *Theme, state *Pager, pageCount int) PaginationStyle {
	return PaginationStyle{PageCount: pageCount, MaxVisible: 7, TextSize: th.TextSize, state: state, th: th}
}

// Layout draws the navigator.
func (p PaginationStyle) Layout(gtx layout.Context) layout.Dimensions {
	s := p.state
	// Clicks refer to the buttons of the previous frame.
	for i := range s.items {
		if i < len(s.clicks) && s.clicks[i].Clicked(gtx) {
			if it := s.items[i]; it.Enabled && it.Page != s.Page {
				s.Page = it.Page
				s.changed = true
			}
		}
	}
	pageCount := max(p.PageCount, 1)
	s.Page = min(max(s.Page, 1), pageCount)
	s.items = BuildPages(s.Page, pageCount, p.MaxVisible)
	if len(s.clicks) < len(s.items) {
		s.clicks = append(s.clicks, make([]widget.Clickable, len(s.items)-len(s.clicks))...)
	}

	children := make([]layout.FlexChild, 0, len(s.items))
	for i, it := range s.items {
		children = append(children, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Right: 1}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return p.layoutButton(gtx, &s.clicks[i], it)
			})
		}))
	}
	gtx.Constraints.Min = image.Point{}
	return layout.Flex{Alignment: layout.Middle}.Layout(gtx, children...)
}

func (p PaginationStyle) layoutButton(gtx layout.Context, click *widget.Clickable, it PageItem) layout.Dimensions {
	th := p.th
	label := ""
	switch it.Kind {
	case PagePrevious:
		label = "‹"
	case PageNext:
		label = "›"
	case PageEllipsis:
		label = "…"
	default:
		label = strconv.Itoa(it.Page)
	}
	if !it.Enabled {
		gtx = gtx.Disabled()
	}
	return click.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		semantic.Button.Add(gtx.Ops)
		bev := th.Bevel(BevelRaised, th.Gradients.Button)
		bev.Padding = layout.Inset{Left: 5, Right: 5}
		l := Label(th, p.TextSize, label)
		l.Alignment = text.Middle
		l.MaxLines = 1
		off := image.Point{}
		switch {
		case it.Current:
			bev.Background = Solid(th.Accent)
			l.Font.Weight = font.Bold
		case !gtx.Enabled():
			bev.Background = Solid(th.Surface2)
			l.Color = th.ForegroundDisabled
		case click.Pressed():
			bev.Kind = BevelSunken
			bev.Background = th.Gradients.ButtonPressed
			off = image.Pt(px(gtx, 1), px(gtx, 1))
		case click.Hovered():
			bev.Background = th.Gradients.ButtonHover
		}
		gtx.Constraints.Min = image.Pt(gtx.Dp(22), gtx.Dp(22))
		return bev.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				defer op.Offset(off).Push(gtx.Ops).Pop()
				gtx.Constraints.Min = image.Point{}
				return l.Layout(gtx)
			})
		})
	})
}

// FormFieldStyle is one row of a form: a right-aligned "Label:" column, the
// input and an optional help or error line below it.
type FormFieldStyle struct {
	Label string
	// LabelWidth is the width of the label column (80 by default).
	LabelWidth unit.Dp
	// Required adds a red asterisk to the label.
	Required bool
	// HideColon omits the colon after the label.
	HideColon bool
	// HelpText is the muted 10px line below the input.
	HelpText string
	// ErrorText replaces the help text in red and turns the label red.
	ErrorText string
	TextSize  unit.Sp

	th *Theme
}

// FormField returns a labeled form row.
func FormField(th *Theme, label string) FormFieldStyle {
	return FormFieldStyle{Label: label, LabelWidth: 80, TextSize: th.TextSize, th: th}
}

// Layout draws the row around the input w.
func (f FormFieldStyle) Layout(gtx layout.Context, w layout.Widget) layout.Dimensions {
	th := f.th
	fg := th.Foreground
	switch {
	case !gtx.Enabled():
		fg = th.ForegroundDisabled
	case f.ErrorText != "":
		fg = th.StatusError
	}
	gtx.Constraints.Min.Y = 0
	return layout.Inset{Bottom: 3}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				lw := gtx.Dp(f.LabelWidth)
				gtx.Constraints.Min.X, gtx.Constraints.Max.X = lw, lw
				return layout.Inset{Top: 4, Right: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return layout.E.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						gtx.Constraints.Min = image.Point{}
						return layout.Flex{Alignment: layout.Baseline}.Layout(gtx,
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								l := Label(th, f.TextSize, f.Label)
								l.Color = fg
								l.MaxLines = 1
								return l.Layout(gtx)
							}),
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								if !f.Required {
									return layout.Dimensions{}
								}
								l := Label(th, f.TextSize, " *")
								l.Color = th.StatusError
								return l.Layout(gtx)
							}),
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								if f.HideColon {
									return layout.Dimensions{}
								}
								l := Label(th, f.TextSize, ":")
								l.Color = fg
								return l.Layout(gtx)
							}),
						)
					})
				})
			}),
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
					layout.Rigid(w),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						txt, c := f.HelpText, th.ForegroundMuted
						if f.ErrorText != "" {
							txt, c = f.ErrorText, th.StatusError
						}
						if txt == "" {
							return layout.Dimensions{}
						}
						l := Label(th, FontSizeXS, txt)
						l.Color = c
						return layout.Inset{Top: 1}.Layout(gtx, l.Layout)
					}),
				)
			}),
		)
	})
}

// TimelineItem is one event of a timeline.
type TimelineItem struct {
	Title string
	// Text is the muted 10px line below the title.
	Text string
	// Highlighted draws the marker in the accent color.
	Highlighted bool
}

// TimelineStyle is the vertical event list with square markers.
type TimelineStyle struct {
	Items []TimelineItem

	th *Theme
}

// Timeline returns an event list.
func Timeline(th *Theme, items ...TimelineItem) TimelineStyle {
	return TimelineStyle{Items: items, th: th}
}

// Layout draws the timeline.
func (t TimelineStyle) Layout(gtx layout.Context) layout.Dimensions {
	th := t.th
	children := make([]layout.FlexChild, 0, len(t.Items))
	for _, it := range t.Items {
		children = append(children, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Bottom: 4}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						s := px(gtx, 11)
						r := image.Rect(0, 0, s, s).Add(image.Pt(gtx.Dp(1), gtx.Dp(3)))
						fillRect(gtx.Ops, th.BorderBlack, r)
						c := th.HeaderBlue2
						if it.Highlighted {
							c = th.Accent
						}
						fillRect(gtx.Ops, c, r.Inset(px(gtx, 1)))
						return layout.Dimensions{Size: image.Pt(gtx.Dp(20), r.Max.Y)}
					}),
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
							layout.Rigid(Bold(th, it.Title).Layout),
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								if it.Text == "" {
									return layout.Dimensions{}
								}
								return Help(th, it.Text).Layout(gtx)
							}),
						)
					}),
				)
			})
		}))
	}
	gtx.Constraints.Min.Y = 0
	return layout.Inset{Top: 4, Bottom: 4}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx, children...)
	})
}

// EmptyStateStyle is the placeholder of an empty view: a sunken white well
// with a large icon, a title, a description and an optional action.
type EmptyStateStyle struct {
	Icon        Icon
	Title       string
	Description string
	// Action is drawn below the description, usually a button.
	Action layout.Widget
	// MinHeight of the well (200 by default).
	MinHeight unit.Dp

	th *Theme
}

// EmptyState returns an empty view placeholder.
func EmptyState(th *Theme, icon Icon, title, description string) EmptyStateStyle {
	return EmptyStateStyle{Icon: icon, Title: title, Description: description, MinHeight: 200, th: th}
}

// Layout draws the placeholder, filling the available width.
func (e EmptyStateStyle) Layout(gtx layout.Context) layout.Dimensions {
	th := e.th
	gtx.Constraints.Min.X = gtx.Constraints.Max.X
	gtx.Constraints.Min.Y = max(gtx.Constraints.Min.Y, min(gtx.Dp(e.MinHeight), gtx.Constraints.Max.Y))
	bev := th.Well()
	bev.Padding = layout.UniformInset(18)
	return bev.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min = image.Point{}
			return layout.Flex{Axis: layout.Vertical, Alignment: layout.Middle}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					if e.Icon == NoIcon {
						return layout.Dimensions{}
					}
					well := th.Bevel(BevelSunken, Solid(th.Surface2))
					gtx.Constraints = layout.Exact(image.Pt(gtx.Dp(48), gtx.Dp(48)))
					return well.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
							return e.Icon.LayoutSize(gtx, 32)
						})
					})
				}),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					if e.Title == "" {
						return layout.Dimensions{}
					}
					l := Bold(th, e.Title)
					l.Color = th.ForegroundMuted
					l.Alignment = text.Middle
					return layout.Inset{Top: 6}.Layout(gtx, l.Layout)
				}),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					if e.Description == "" {
						return layout.Dimensions{}
					}
					gtx.Constraints.Max.X = min(gtx.Constraints.Max.X, gtx.Dp(360))
					l := Help(th, e.Description)
					l.Alignment = text.Middle
					return layout.Inset{Top: 6}.Layout(gtx, l.Layout)
				}),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					if e.Action == nil {
						return layout.Dimensions{}
					}
					return layout.Inset{Top: 12}.Layout(gtx, e.Action)
				}),
			)
		})
	})
}
