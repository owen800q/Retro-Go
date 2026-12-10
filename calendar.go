package retro

import (
	"image"
	"image/color"
	"strconv"
	"time"

	"gioui.org/font"
	"gioui.org/io/semantic"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget"
)

// DateLayout is the default layout of the date picker text (ISO 8601).
const DateLayout = "2006-01-02"

// Calendar holds the state of a month calendar.
type Calendar struct {
	// Selected is the selected day, or the zero time for none.
	Selected time.Time
	// FirstDay is the first day of the week (Sunday by default).
	FirstDay time.Weekday

	month      time.Time // first day of the displayed month; zero follows Selected or today
	prev, next widget.Clickable
	days       [42]widget.Clickable
	changed    bool
}

// Changed reports whether the user picked a day since the last call.
func (c *Calendar) Changed() bool {
	ch := c.changed
	c.changed = false
	return ch
}

// Month returns the first day of the displayed month. It is the zero time
// until the calendar is first laid out or Show is called.
func (c *Calendar) Month() time.Time { return c.month }

// Show displays the month containing t.
func (c *Calendar) Show(t time.Time) {
	c.month = time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, t.Location())
}

// gridStart returns the first day of the 6×7 grid: the first day of the
// week before the 1st of the month. Like the classic month calendar, a
// month that starts on the first day of the week is preceded by a full
// week of the previous month.
func (c *Calendar) gridStart() time.Time {
	lead := (int(c.month.Weekday()) - int(c.FirstDay) + 7) % 7
	if lead == 0 {
		lead = 7
	}
	return c.month.AddDate(0, 0, -lead)
}

func sameDay(a, b time.Time) bool {
	if a.IsZero() || b.IsZero() {
		return false
	}
	ay, am, ad := a.Date()
	by, bm, bd := b.Date()
	return ay == by && am == bm && ad == bd
}

// CalendarStyle is the month calendar: a raised panel with a title bar
// gradient header, a bold weekday row and a 6×7 grid of days. Today has a
// blue outline and the selected day is solid amber.
type CalendarStyle struct {
	TextSize unit.Sp
	// Today overrides the day outlined as today (gtx.Now by default).
	Today time.Time
	// HideToday omits the outline of today.
	HideToday bool

	state *Calendar
	th    *Theme
}

// CalendarOf returns a month calendar for state.
func CalendarOf(th *Theme, state *Calendar) CalendarStyle {
	return CalendarStyle{TextSize: th.TextSize, state: state, th: th}
}

// Layout draws the calendar at its natural size.
func (c CalendarStyle) Layout(gtx layout.Context) layout.Dimensions {
	th, s := c.th, c.state
	today := c.Today
	if today.IsZero() {
		today = gtx.Now
	}
	if s.month.IsZero() {
		if !s.Selected.IsZero() {
			s.Show(s.Selected)
		} else {
			s.Show(today)
		}
	}
	if s.prev.Clicked(gtx) {
		s.month = s.month.AddDate(0, -1, 0)
	}
	if s.next.Clicked(gtx) {
		s.month = s.month.AddDate(0, 1, 0)
	}
	first := s.gridStart()
	for i := range s.days {
		if s.days[i].Clicked(gtx) {
			day := first.AddDate(0, 0, i)
			if !sameDay(day, s.Selected) {
				s.Selected = day
				s.changed = true
			}
			if day.Month() != s.month.Month() {
				s.Show(day)
				first = s.gridStart()
			}
		}
	}

	bev := th.Bevel(BevelRaised, Solid(th.Surface2))
	bev.Padding = layout.UniformInset(3)
	gtx.Constraints.Min = image.Point{}
	return bev.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		cellW := gtx.Dp(26)
		width := 7 * cellW
		gtx.Constraints = layout.Constraints{Min: image.Pt(width, 0), Max: image.Pt(width, gtx.Constraints.Max.Y)}
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(c.layoutHeader),
			layout.Rigid(layout.Spacer{Height: 2}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return c.layoutWeekdays(gtx, cellW)
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return c.layoutDays(gtx, cellW, first, today)
			}),
		)
	})
}

func (c CalendarStyle) layoutHeader(gtx layout.Context) layout.Dimensions {
	th, s := c.th, c.state
	width := gtx.Constraints.Max.X
	title := Label(th, c.TextSize, s.month.Format("January 2006"))
	title.Font.Weight = font.Bold
	title.Color = th.ForegroundOnHeader
	title.Shadow = th.TextShadow
	title.ShadowOffset = image.Pt(0, 1)
	title.Alignment = text.Middle
	title.MaxLines = 1

	m := op.Record(gtx.Ops)
	tgtx := gtx
	tgtx.Constraints.Min.X = width
	td := layout.Inset{Top: 1, Bottom: 1}.Layout(tgtx, title.Layout)
	call := m.Stop()
	h := max(td.Size.Y, gtx.Dp(16))

	th.Gradients.TitleBar.Paint(gtx.Ops, image.Rect(0, 0, width, h))
	st := op.Offset(image.Pt(0, (h-td.Size.Y)/2)).Push(gtx.Ops)
	call.Add(gtx.Ops)
	st.Pop()

	nav := func(click *widget.Clickable, g Glyph, x int) {
		bw := gtx.Dp(16)
		st := op.Offset(image.Pt(x, 0)).Push(gtx.Ops)
		bgtx := gtx
		bgtx.Constraints = layout.Exact(image.Pt(bw, h))
		click.Layout(bgtx, func(gtx layout.Context) layout.Dimensions {
			semantic.Button.Add(gtx.Ops)
			r := image.Rectangle{Max: gtx.Constraints.Min}
			if click.Hovered() {
				fillRect(gtx.Ops, color.NRGBA{R: 0xFF, G: 0xFF, B: 0xFF, A: 0x33}, r)
			}
			g.paintCentered(gtx, th.ForegroundOnHeader, r, image.Point{})
			return layout.Dimensions{Size: r.Max}
		})
		st.Pop()
	}
	nav(&s.prev, GlyphArrowLeft, 0)
	nav(&s.next, GlyphArrowRight, width-gtx.Dp(16))
	return layout.Dimensions{Size: image.Pt(width, h)}
}

var weekdayInitials = [7]string{"S", "M", "T", "W", "T", "F", "S"}

func (c CalendarStyle) layoutWeekdays(gtx layout.Context, cellW int) layout.Dimensions {
	th, s := c.th, c.state
	h := 0
	m := op.Record(gtx.Ops)
	for i := 0; i < 7; i++ {
		l := Label(th, FontSizeXS, weekdayInitials[(int(s.FirstDay)+i)%7])
		l.Font.Weight = font.Bold
		l.Alignment = text.Middle
		st := op.Offset(image.Pt(i*cellW, gtx.Dp(1))).Push(gtx.Ops)
		lgtx := gtx
		lgtx.Constraints = layout.Constraints{Min: image.Pt(cellW, 0), Max: image.Pt(cellW, gtx.Constraints.Max.Y)}
		d := l.Layout(lgtx)
		st.Pop()
		h = max(h, d.Size.Y+gtx.Dp(2))
	}
	call := m.Stop()
	fillRect(gtx.Ops, th.Surface3, image.Rect(0, 0, 7*cellW, h))
	call.Add(gtx.Ops)
	return layout.Dimensions{Size: image.Pt(7*cellW, h)}
}

func (c CalendarStyle) layoutDays(gtx layout.Context, cellW int, first, today time.Time) layout.Dimensions {
	th, s := c.th, c.state
	cellH := gtx.Dp(18)
	t := px(gtx, 1)
	for i := range s.days {
		day := first.AddDate(0, 0, i)
		click := &s.days[i]
		st := op.Offset(image.Pt((i%7)*cellW, (i/7)*cellH)).Push(gtx.Ops)
		cgtx := gtx
		cgtx.Constraints = layout.Exact(image.Pt(cellW, cellH))
		click.Layout(cgtx, func(gtx layout.Context) layout.Dimensions {
			semantic.Button.Add(gtx.Ops)
			r := image.Rectangle{Max: gtx.Constraints.Min}
			l := Label(th, c.TextSize, strconv.Itoa(day.Day()))
			l.Alignment = text.Middle
			l.MaxLines = 1
			selected := sameDay(day, s.Selected)
			switch {
			case selected:
				fillRect(gtx.Ops, th.Accent, r)
				ringRect(gtx.Ops, th.BorderBlack, r, t)
				l.Font.Weight = font.Bold
			case click.Hovered():
				fillRect(gtx.Ops, th.AccentSoft, r)
			}
			if !selected && !c.HideToday && sameDay(day, today) {
				ringRect(gtx.Ops, th.HeaderBlue2, r, t)
			}
			if day.Month() != s.month.Month() && !selected {
				l.Color = th.ForegroundDisabled
			}
			m := op.Record(gtx.Ops)
			d := l.Layout(gtx)
			call := m.Stop()
			ost := op.Offset(image.Pt(0, (r.Max.Y-d.Size.Y)/2)).Push(gtx.Ops)
			call.Add(gtx.Ops)
			ost.Pop()
			return layout.Dimensions{Size: r.Max}
		})
		st.Pop()
	}
	return layout.Dimensions{Size: image.Pt(7*cellW, 6*cellH)}
}

// DatePicker holds the state of a date field with a drop-down calendar.
type DatePicker struct {
	// Editor holds the date text.
	Editor widget.Editor
	// Calendar is the drop-down calendar.
	Calendar Calendar
	// DateLayout is the time layout of the text (DateLayout by default).
	DateLayout string

	open    bool
	button  widget.Clickable
	popup   popup
	changed bool
}

func (d *DatePicker) dateLayout() string {
	if d.DateLayout != "" {
		return d.DateLayout
	}
	return DateLayout
}

// Date parses the text of the field. ok is false when the field is empty
// or not a valid date.
func (d *DatePicker) Date() (t time.Time, ok bool) {
	t, err := time.ParseInLocation(d.dateLayout(), d.Editor.Text(), time.Local)
	return t, err == nil
}

// SetDate sets the text of the field to t.
func (d *DatePicker) SetDate(t time.Time) {
	d.Editor.SetText(t.Format(d.dateLayout()))
	d.Calendar.Selected = t
	d.Calendar.Show(t)
}

// Changed reports whether the user picked a date from the calendar since
// the last call.
func (d *DatePicker) Changed() bool {
	ch := d.changed
	d.changed = false
	return ch
}

// Open reports whether the drop-down calendar is showing.
func (d *DatePicker) Open() bool { return d.open }

// DatePickerStyle is the date field: a sunken text field with a raised
// calendar button at its right edge and a drop-down month calendar.
type DatePickerStyle struct {
	TextSize unit.Sp
	Hint     string
	// Error tints the field pink.
	Error bool
	// Width fixes the width of the field. Zero fills the available width.
	Width unit.Dp

	state *DatePicker
	th    *Theme
}

// DatePickerOf returns a date field for state.
func DatePickerOf(th *Theme, state *DatePicker) DatePickerStyle {
	return DatePickerStyle{TextSize: th.TextSize, state: state, th: th}
}

// Layout draws the field and, while open, its calendar.
func (d DatePickerStyle) Layout(gtx layout.Context) layout.Dimensions {
	th, s := d.th, d.state
	s.Editor.SingleLine = true
	enabled := gtx.Enabled()

	if s.open {
		if s.popup.update(gtx) {
			s.open = false
		}
	}
	if s.button.Clicked(gtx) {
		s.open = !s.open
		if s.open {
			if t, ok := s.Date(); ok {
				s.Calendar.Selected = t
				s.Calendar.Show(t)
			}
		}
	}
	if !enabled {
		s.open = false
	}

	ed := Editor(th, &s.Editor, d.Hint)
	ed.TextSize = d.TextSize
	ed.Error = d.Error
	for {
		if _, ok := s.Editor.Update(gtx); !ok {
			break
		}
	}
	bg, fg := ed.background(enabled, gtx.Focused(&s.Editor) || s.open)

	if d.Width > 0 {
		w := gtx.Constraints.Constrain(image.Pt(gtx.Dp(d.Width), 0)).X
		gtx.Constraints.Min.X, gtx.Constraints.Max.X = w, w
	} else {
		gtx.Constraints.Min.X = gtx.Constraints.Max.X
	}
	gtx.Constraints.Min.Y = max(gtx.Constraints.Min.Y, min(gtx.Dp(22), gtx.Constraints.Max.Y))

	btnW := gtx.Dp(20)
	bev := th.Bevel(BevelSunkenStrong, Solid(bg))
	dims := bev.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		box := gtx.Constraints.Min
		egtx := gtx
		egtx.Constraints.Min = image.Point{}
		egtx.Constraints.Max.X = max(0, box.X-btnW-gtx.Dp(6))
		egtx.Constraints.Min.X = egtx.Constraints.Max.X
		m := op.Record(gtx.Ops)
		ed := s.Editor.Layout(egtx, th.Shaper, font.Font{Typeface: th.Face}, d.TextSize, colorCall(gtx.Ops, fg), colorCall(gtx.Ops, ed.SelectionColor))
		call := m.Stop()
		st := op.Offset(image.Pt(gtx.Dp(3), max(0, (box.Y-ed.Size.Y)/2))).Push(gtx.Ops)
		call.Add(gtx.Ops)
		st.Pop()
		if s.Editor.Len() == 0 && d.Hint != "" && !gtx.Focused(&s.Editor) {
			l := Label(th, d.TextSize, d.Hint)
			l.Font.Style = font.Italic
			l.Color = th.ForegroundMuted
			l.MaxLines = 1
			st := op.Offset(image.Pt(gtx.Dp(3), max(0, (box.Y-ed.Size.Y)/2))).Push(gtx.Ops)
			l.Layout(egtx)
			st.Pop()
		}
		return layout.Dimensions{Size: image.Pt(box.X, max(box.Y, ed.Size.Y))}
	})

	// The calendar button sits flush inside the 2px bevel.
	b := px(gtx, 2)
	r := image.Rect(dims.Size.X-b-btnW, b, dims.Size.X-b, dims.Size.Y-b)
	st := op.Offset(r.Min).Push(gtx.Ops)
	bgtx := gtx
	bgtx.Constraints = layout.Exact(r.Size())
	s.button.Layout(bgtx, func(gtx layout.Context) layout.Dimensions {
		semantic.Button.Add(gtx.Ops)
		size := gtx.Constraints.Min
		btn := th.Bevel(BevelRaised, th.Gradients.Button)
		off := image.Point{}
		switch {
		case !enabled:
			btn.Background = Solid(th.Surface2)
		case s.open || s.button.Pressed():
			btn.Kind = BevelSunken
			btn.Background = th.Gradients.ButtonPressed
			off = image.Pt(px(gtx, 1), px(gtx, 1))
		case s.button.Hovered():
			btn.Background = th.Gradients.ButtonHover
		}
		btn.Paint(gtx, size)
		is := gtx.Dp(14)
		ist := op.Offset(image.Pt((size.X-is)/2, (size.Y-is)/2).Add(off)).Push(gtx.Ops)
		if enabled {
			IconCalendar.LayoutSize(gtx, 14)
		} else {
			paintDisabled(gtx, 0.4, func(gtx layout.Context) layout.Dimensions { return IconCalendar.LayoutSize(gtx, 14) })
		}
		ist.Pop()
		return layout.Dimensions{Size: size}
	})
	st.Pop()

	if s.open {
		s.popup.layout(gtx, image.Pt(0, dims.Size.Y), false, func(gtx layout.Context) layout.Dimensions {
			cal := CalendarOf(th, &s.Calendar)
			cd := cal.Layout(gtx)
			return cd
		})
		if s.Calendar.Changed() {
			s.Editor.SetText(s.Calendar.Selected.Format(s.dateLayout()))
			s.changed = true
			s.open = false
			gtx.Execute(op.InvalidateCmd{})
		}
	}
	return dims
}
