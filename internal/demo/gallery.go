package demo

import (
	"fmt"
	"image"
	"image/color"
	"time"

	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget"

	retro "github.com/owen800q/Retro-Go"
)

type sampleRow struct {
	doc, carrier, status string
	tone                 retro.Tone
	amount               string
}

var sampleRows = []sampleRow{
	{"6000068250", "DHL Freight", "Open", retro.ToneInfo, "14,553.21"},
	{"6000068251", "UPS Ground", "Hold", retro.ToneWarning, "2,841.00"},
	{"6000068252", "FedEx Express", "Error", retro.ToneError, "9,120.45"},
	{"6000068253", "Schenker", "Open", retro.ToneInfo, "655.10"},
	{"6000068254", "Kuehne+Nagel", "Open", retro.ToneInfo, "23,990.00"},
}

type gallery struct {
	app  *App
	list retro.ListState
	back widget.Clickable

	// Buttons.
	execute, off, print, b1, b2, b3 widget.Clickable
	active                          widget.Bool
	printTip                        retro.Tip

	// Inputs.
	normal, hint, offEd, errEd, number, password widget.Editor
	sel                                          retro.Combo
	date                                         retro.DatePicker

	// Selection.
	check [4]widget.Bool
	radio widget.Enum
	rOff  widget.Enum
	rOn   widget.Enum
	sw    [3]widget.Bool
	float widget.Float

	// Tabs and tags.
	tabs      retro.Tabs
	tagClose  [3]widget.Clickable
	tagHidden [3]bool

	// Lists.
	table    retro.Table
	tree     retro.Tree
	roots    []*retro.TreeNode
	listBox  retro.ListBox
	expander widget.Bool

	// Chrome.
	win        retro.Window
	menu       retro.MenuBar
	chromeBtns [9]widget.Clickable
	panel      retro.MenuState
	ok, cancel widget.Clickable

	// Dialogs.
	confirm, message, question widget.Clickable
	stripClose                 [4]widget.Clickable
	stripHidden                [4]bool

	// Form.
	payment           retro.Combo
	reqEd, helpEd     widget.Editor
	crumb             retro.Breadcrumb
	pager             retro.Pager
	l1, l2, l3        widget.Clickable
	calendar          retro.Calendar
	empty             widget.Clickable
	context           retro.ContextMenu
	lastCrumb, status string
}

func (g *gallery) init(a *App) {
	g.app = a
	g.status = "Ready"
	single := func(e *widget.Editor, txt string) {
		e.SingleLine = true
		e.SetText(txt)
	}
	single(&g.normal, "")
	single(&g.hint, "")
	single(&g.offEd, "")
	single(&g.errEd, "6E22")
	single(&g.number, "3,250")
	g.number.Alignment = text.End
	single(&g.password, "secret")
	single(&g.reqEd, "")
	single(&g.helpEd, "")
	g.active.Value = true
	g.sel.Value = "Carrier — DHL"
	g.date.SetDate(time.Date(2026, 3, 17, 0, 0, 0, 0, time.Local))
	g.check[1].Value = true
	g.radio.Value = "selected"
	g.rOn.Value = "on"
	g.sw[0].Value = true
	g.float.Value = 0.6
	g.table.Select(2)
	g.listBox.Selected = 1
	g.expander.Value = true
	g.payment.Value = "Visa •••• 4242"
	g.pager.Page = 2
	g.calendar.Selected = time.Date(2026, 3, 17, 0, 0, 0, 0, time.Local)

	change := &retro.TreeNode{Text: "VL02N — Change"}
	g.roots = []*retro.TreeNode{{
		Text: "Logistics", Expanded: true,
		Children: []*retro.TreeNode{
			{Text: "Shipment", Expanded: true, Children: []*retro.TreeNode{
				{Text: "VL01N — Create"}, change, {Text: "VL03N — Display"},
			}},
			{Text: "Tracking", Children: []*retro.TreeNode{{Text: "Track Shipment"}}},
		},
	}}
	g.tree.Selected = change
}

func (g *gallery) update(gtx C) {
	a := g.app
	if g.back.Clicked(gtx) {
		a.Screen = ScreenShipment
	}
	if g.confirm.Clicked(gtx) {
		a.Msg.Show("Confirm Delete", "Delete document 6000068252? This action cannot be undone.",
			retro.ButtonsOKCancel, retro.MessageWarning)
		a.Msg.OnResult = nil
	}
	if g.message.Clicked(gtx) {
		a.Msg.Show("Message Box", "Field \"Carrier\" is required. Enter a value before saving.",
			retro.ButtonsOK, retro.MessageError)
		a.Msg.OnResult = nil
	}
	if g.question.Clicked(gtx) {
		a.Msg.Show("Exit Transaction", "Save changes to shipment 0000080014 before leaving?",
			retro.ButtonsYesNoCancel, retro.MessageQuestion)
		a.Msg.OnResult = nil
	}
	for i := range g.tagClose {
		if g.tagClose[i].Clicked(gtx) {
			g.tagHidden[i] = true
		}
	}
	for i := range g.stripClose {
		if g.stripClose[i].Clicked(gtx) {
			g.stripHidden[i] = true
		}
	}
}

func (g *gallery) layout(gtx C) D {
	th := g.app.Theme
	g.update(gtx)
	win := retro.WindowFrame(th, &g.app.Window, "Retro-Go Component Gallery")
	win.Icon = retro.IconTable
	win.HideFrame = g.app.Window.Maximized
	sections := []W{
		g.brand,
		columns(12,
			col(12, g.buttons, g.inputs, g.selection, g.ranges, g.tabsAndTags, g.tableBox, g.lists),
			col(12, g.chrome, g.dialogs, g.cards, g.navigation, g.calendarBox, g.emptyBox),
		),
		g.bevels, g.colors, g.typography, g.icons,
	}
	return win.Layout(gtx, func(gtx C) D {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx C) D {
				return retro.Toolbar(th).Layout(gtx,
					retro.ToolbarButton(th, &g.back, retro.IconBack, "Back to Shipment").Layout)
			}),
			layout.Flexed(1, func(gtx C) D {
				gtx.Constraints.Min = gtx.Constraints.Max
				return retro.List(th, &g.list).Layout(gtx, len(sections), func(gtx C, i int) D {
					in := layout.Inset{Left: 12, Right: 12, Bottom: 12}
					if i == 0 {
						in.Top = 12
					}
					gtx.Constraints.Min.X = gtx.Constraints.Max.X
					return in.Layout(gtx, sections[i])
				})
			}),
		)
	})
}

// box draws a titled fieldset across the available width.
func (g *gallery) box(gtx C, title string, w W) D {
	gtx.Constraints.Min.X = gtx.Constraints.Max.X
	gtx.Constraints.Min.Y = 0
	return retro.GroupBox(g.app.Theme, title).Layout(gtx, w)
}

func (g *gallery) caption(txt string) W {
	th := g.app.Theme
	return func(gtx C) D {
		l := retro.Help(th, txt)
		l.Alignment = text.Middle
		return layout.Inset{Top: 4}.Layout(gtx, l.Layout)
	}
}

func (g *gallery) brand(gtx C) D {
	th := g.app.Theme
	bev := th.Bevel(retro.BevelRaisedStrong, retro.Solid(th.Surface))
	bev.Padding = layout.Inset{Top: 10, Bottom: 10, Left: 12, Right: 12}
	gtx.Constraints.Min = image.Point{}
	return bev.Layout(gtx, row(layout.Middle, 8,
		func(gtx C) D {
			logo := th.Bevel(retro.BevelFlat, th.Gradients.Avatar)
			logo.Colors.Flat = th.TitleBarBorder
			logo.Padding = layout.Inset{Top: 3, Bottom: 3, Left: 10, Right: 10}
			return logo.Layout(gtx, func(gtx C) D {
				l := retro.H1(th, "RETRO")
				l.Color = th.ForegroundOnHeader
				return l.Layout(gtx)
			})
		},
		col(0,
			func(gtx C) D {
				l := retro.H3(th, "RETRO-GO GUI")
				l.Color = th.HeaderBlue1
				return l.Layout(gtx)
			},
			func(gtx C) D {
				l := retro.Help(th, "DESIGN SYSTEM v1.0 FOR GIO")
				l.Size = 9
				return l.Layout(gtx)
			},
		),
	))
}

func (g *gallery) buttons(gtx C) D {
	th := g.app.Theme
	icon := func(click *widget.Clickable, ic retro.Icon, txt string) W {
		return func(gtx C) D {
			b := retro.Button(th, click, txt)
			b.Icon = ic
			return b.Layout(gtx)
		}
	}
	return g.box(gtx, "Buttons", col(6,
		wrap(8, 6,
			retro.Button(th, &g.execute, "Execute").Layout,
			retro.ToggleButton(th, &g.active, "Active").Layout,
			disabled(retro.Button(th, &g.off, "Disabled").Layout),
			func(gtx C) D {
				return retro.Tooltip(th, &g.printTip, "Print").Layout(gtx, retro.IconButton(th, &g.print, retro.IconPrint).Layout)
			},
		),
		wrap(6, 6,
			icon(&g.b1, retro.IconDocument, "Shipment"),
			icon(&g.b2, retro.IconExport, "Track Shipment"),
			icon(&g.b3, retro.IconTable, "Table Settings"),
		),
	))
}

func (g *gallery) field(label string, w W) W {
	th := g.app.Theme
	return func(gtx C) D { return retro.FormField(th, label).Layout(gtx, loose(w)) }
}

func (g *gallery) editor(e *widget.Editor, hint string, width unit.Dp, isErr bool) W {
	th := g.app.Theme
	return func(gtx C) D {
		ed := retro.Editor(th, e, hint)
		ed.Width = width
		ed.Error = isErr
		return ed.Layout(gtx)
	}
}

func (g *gallery) inputs(gtx C) D {
	th := g.app.Theme
	return g.box(gtx, "Inputs", col(0,
		g.field("Normal", g.editor(&g.normal, "", 200, false)),
		g.field("Hint", g.editor(&g.hint, "Enter carrier…", 200, false)),
		g.field("Disabled", disabled(g.editor(&g.offEd, "", 200, false))),
		g.field("Error", g.editor(&g.errEd, "", 200, true)),
		g.field("Number", g.editor(&g.number, "", 80, false)),
		g.field("Password", func(gtx C) D {
			p := retro.PasswordBox(th, &g.password)
			p.Width = 200
			return p.Layout(gtx)
		}),
		g.field("Select", func(gtx C) D {
			c := retro.ComboBox(th, &g.sel, []string{"Carrier — DHL", "Carrier — UPS", "Carrier — FedEx"})
			c.Width = 200
			return c.Layout(gtx)
		}),
		g.field("Date", func(gtx C) D {
			d := retro.DatePickerOf(th, &g.date)
			d.Width = 200
			return d.Layout(gtx)
		}),
	))
}

func (g *gallery) selection(gtx C) D {
	th := g.app.Theme
	ind := retro.CheckBox(th, &g.check[2], "Indeterminate")
	ind.Indeterminate = !g.check[2].Value
	return g.box(gtx, "Checkbox & Radio", columns(0,
		col(6,
			retro.CheckBox(th, &g.check[0], "Normal").Layout,
			retro.CheckBox(th, &g.check[1], "Checked").Layout,
			ind.Layout,
			disabled(retro.CheckBox(th, &g.check[3], "Disabled").Layout),
		),
		col(6,
			retro.RadioButton(th, &g.radio, "normal", "Normal").Layout,
			retro.RadioButton(th, &g.radio, "selected", "Selected").Layout,
			disabled(retro.RadioButton(th, &g.rOff, "on", "Disabled").Layout),
			disabled(retro.RadioButton(th, &g.rOn, "on", "Disabled + selected").Layout),
		),
	))
}

func (g *gallery) ranges(gtx C) D {
	th := g.app.Theme
	onOff := func(b *widget.Bool) string {
		if b.Value {
			return "On"
		}
		return "Off"
	}
	loading := retro.ProgressBar(th, 0)
	loading.Indeterminate = true
	return g.box(gtx, "Switch, Progress, Slider", col(10,
		row(layout.Middle, 16,
			retro.ToggleSwitch(th, &g.sw[0], onOff(&g.sw[0])).Layout,
			retro.ToggleSwitch(th, &g.sw[1], onOff(&g.sw[1])).Layout,
			disabled(retro.ToggleSwitch(th, &g.sw[2], "Disabled").Layout),
		),
		row(layout.Start, 16,
			sized(200, 0, col(0, retro.ProgressBar(th, g.float.Value).Layout,
				g.caption(fmt.Sprintf("Progress %d%%", int(g.float.Value*100+0.5))))),
			sized(120, 0, col(0, loading.Layout, g.caption("Loading…"))),
			sized(160, 0, col(0, retro.Slider(th, &g.float).Layout, g.caption("Slider"))),
		),
	))
}

func (g *gallery) tabsAndTags(gtx C) D {
	th := g.app.Theme
	tags := []W{
		retro.Tag(th, retro.ToneInfo, "Info").Layout,
		retro.Tag(th, retro.ToneWarning, "Warning").Layout,
		retro.Tag(th, retro.ToneError, "Error").Layout,
		retro.Tag(th, retro.ToneSuccess, "Success").Layout,
	}
	for i, t := range []struct {
		tone retro.Tone
		text string
	}{{retro.ToneInfo, "Normal"}, {retro.ToneWarning, "Warning"}, {retro.ToneError, "Error"}} {
		if g.tagHidden[i] {
			continue
		}
		tag := retro.Tag(th, t.tone, t.text)
		tag.Close = &g.tagClose[i]
		tags = append(tags, tag.Layout)
	}
	return g.box(gtx, "Tabs & Tags", col(10,
		sized(0, 70, func(gtx C) D {
			tabs := retro.TabControl(th, &g.tabs,
				retro.TabItem{Title: "Active"}, retro.TabItem{Title: "Inactive"},
				retro.TabItem{Title: "Other"}, retro.TabItem{Title: "Disabled", Disabled: true})
			return tabs.Layout(gtx, func(gtx C, index int) D {
				d := retro.Body(th, fmt.Sprintf("Tab page %d content.", index+1)).Layout(gtx)
				return D{Size: gtx.Constraints.Constrain(d.Size)}
			})
		}),
		wrap(6, 4, tags...),
	))
}

func (g *gallery) tableBox(gtx C) D {
	th := g.app.Theme
	return g.box(gtx, "Table", sized(0, 140, func(gtx C) D {
		grid := retro.DataGrid(th, &g.table,
			retro.Column{Title: "Doc", Width: 90, Sortable: true},
			retro.Column{Title: "Carrier", Sortable: true},
			retro.Column{Title: "Status", Width: 70},
			retro.Column{Title: "Amount", Width: 80, Alignment: text.End, Sortable: true},
		)
		return grid.Layout(gtx, len(sampleRows), func(gtx C, r, c int) D {
			it := sampleRows[r]
			switch c {
			case 0:
				return retro.Body(th, it.doc).Layout(gtx)
			case 1:
				return retro.Body(th, it.carrier).Layout(gtx)
			case 2:
				return retro.Tag(th, it.tone, it.status).Layout(gtx)
			}
			return retro.Body(th, it.amount).Layout(gtx)
		})
	}))
}

func (g *gallery) lists(gtx C) D {
	th := g.app.Theme
	return g.box(gtx, "Lists, Tree, Collapse", columns(8,
		sized(0, 120, retro.TreeView(th, &g.tree, g.roots).Layout),
		col(6,
			sized(0, 64, func(gtx C) D {
				lb := retro.ListBoxOf(th, &g.listBox, []string{"Basic list", "Selected item", "Disabled", "Item"})
				lb.Disabled = func(i int) bool { return i == 2 }
				return lb.Layout(gtx)
			}),
			func(gtx C) D {
				return retro.Expander(th, &g.expander, "Sections").Layout(gtx, retro.Body(th, "Collapsible content.").Layout)
			},
		),
	))
}

func (g *gallery) fileMenu() []retro.MenuItem {
	return []retro.MenuItem{
		{Text: "New", Icon: retro.IconNew, Shortcut: "Ctrl+N"},
		{Text: "Open…", Icon: retro.IconOpen, Shortcut: "Ctrl+O"},
		{Text: "Save", Icon: retro.IconSave, Shortcut: "Ctrl+S"},
		{Text: "Save As…", Icon: retro.IconSaveAs, Disabled: true},
		retro.MenuSeparator(),
		{Text: "Print…", Icon: retro.IconPrint, Shortcut: "Ctrl+P"},
		retro.MenuSeparator(),
		{Text: "Exit", Icon: retro.IconClose, Shortcut: "Alt+F4"},
	}
}

func (g *gallery) chrome(gtx C) D {
	th := g.app.Theme
	window := func(gtx C) D {
		win := retro.WindowFrame(th, &g.win, "Shipment: Display 0000080014")
		win.Icon = retro.IconDocument
		win.Movable = false
		gtx.Constraints.Min = image.Pt(gtx.Constraints.Max.X, 0)
		return win.Layout(gtx, func(gtx C) D {
			gtx.Constraints.Min.X = gtx.Constraints.Max.X
			icons := []retro.Icon{retro.IconNew, retro.IconOpen, retro.IconSave, retro.NoIcon, retro.IconPrint, retro.IconFind,
				retro.NoIcon, retro.IconExecute, retro.IconRefresh, retro.IconDelete}
			tools := make([]W, 0, len(icons))
			n := 0
			for _, ic := range icons {
				if ic == retro.NoIcon {
					tools = append(tools, retro.ToolbarSeparator(th))
					continue
				}
				tools = append(tools, retro.ToolbarButton(th, &g.chromeBtns[n], ic, "").Layout)
				n++
			}
			return col(0,
				retro.MenuBarOf(th, &g.menu,
					retro.Menu{Title: "Shipment", Items: g.fileMenu()},
					retro.Menu{Title: "Edit", Items: []retro.MenuItem{{Text: "Cut", Icon: retro.IconCut}, {Text: "Copy", Icon: retro.IconCopy}, {Text: "Paste", Icon: retro.IconPaste}}},
					retro.Menu{Title: "Goto", Items: []retro.MenuItem{{Text: "Back", Icon: retro.IconBack}}},
					retro.Menu{Title: "System", Items: []retro.MenuItem{{Text: "User Profile", Icon: retro.IconUser}}},
					retro.Menu{Title: "Help", Items: []retro.MenuItem{{Text: "Application Help", Icon: retro.IconHelp, Shortcut: "F1"}}},
				).Layout,
				func(gtx C) D { return retro.Toolbar(th).Layout(gtx, tools...) },
				func(gtx C) D {
					return retro.StatusBar(th).Layout(gtx, retro.Body(th, g.status).Layout, func(gtx C) D {
						l := retro.Mono(th, "Statistic 14:55:1293")
						l.Size = retro.FontSizeXS
						return l.Layout(gtx)
					})
				},
			)(gtx)
		})
	}
	popover := func(gtx C) D {
		return sized(220, 0, func(gtx C) D {
			gtx.Constraints.Min.Y = 0
			return th.Popover().Layout(gtx, col(4,
				retro.Bold(th, "Popconfirm").Layout,
				retro.Body(th, "Post document 6000068250 now?").Layout,
				func(gtx C) D {
					gtx.Constraints.Min.X = gtx.Constraints.Max.X
					return layout.Inset{Top: 4}.Layout(gtx, func(gtx C) D {
						return layout.E.Layout(gtx, row(layout.Middle, 4,
							func(gtx C) D {
								b := retro.Button(th, &g.ok, "OK")
								b.MinWidth = 56
								return b.Layout(gtx)
							},
							func(gtx C) D {
								b := retro.Button(th, &g.cancel, "Cancel")
								b.MinWidth = 56
								return b.Layout(gtx)
							},
						))
					})
				},
			))
		})(gtx)
	}
	return g.box(gtx, "Window Chrome & Menus", col(10,
		window,
		row(layout.Start, 12,
			func(gtx C) D {
				gtx.Constraints.Min.X = gtx.Dp(200)
				return retro.MenuPanel(th, &g.panel, g.fileMenu()).Layout(gtx)
			},
			col(12,
				retro.TooltipLabel(th, "Tooltip: Save (Ctrl+S)"),
				popover,
			),
		),
	))
}

func (g *gallery) dialogs(gtx C) D {
	th := g.app.Theme
	icon := func(click *widget.Clickable, ic retro.Icon, txt string) W {
		return func(gtx C) D {
			b := retro.Button(th, click, txt)
			b.Icon = ic
			return b.Layout(gtx)
		}
	}
	rows := []W{wrap(6, 6,
		icon(&g.confirm, retro.IconWarning, "Confirm Delete…"),
		icon(&g.message, retro.IconError, "Message Box…"),
		icon(&g.question, retro.IconHelp, "Yes / No / Cancel…"),
	)}
	for i, s := range []struct {
		tone retro.Tone
		text string
	}{
		{retro.ToneInfo, "Document saved successfully."},
		{retro.ToneWarning, "Verify totals before posting."},
		{retro.ToneError, "Field \"Carrier\" is required."},
		{retro.ToneSuccess, "Posting complete — Document 6000068250 created."},
	} {
		if g.stripHidden[i] {
			continue
		}
		strip := retro.MessageStrip(th, s.tone, s.text)
		strip.Close = &g.stripClose[i]
		rows = append(rows, strip.Layout)
	}
	return g.box(gtx, "Dialogs & Messages", col(6, rows...))
}

func (g *gallery) cards(gtx C) D {
	th := g.app.Theme
	return g.box(gtx, "Cards (Fieldset Form)", col(0,
		g.field("Payment", func(gtx C) D {
			c := retro.ComboBox(th, &g.payment, []string{"Visa •••• 4242", "Invoice", "Prepaid"})
			c.Width = 200
			return c.Layout(gtx)
		}),
		func(gtx C) D {
			f := retro.FormField(th, "Error")
			f.Required = true
			f.ErrorText = "Field is required."
			return f.Layout(gtx, loose(g.editor(&g.reqEd, "", 200, true)))
		},
		func(gtx C) D {
			f := retro.FormField(th, "Help text")
			f.HelpText = "Enter the customer's tax ID (10 digits)."
			return f.Layout(gtx, loose(g.editor(&g.helpEd, "", 200, false)))
		},
	))
}

func (g *gallery) navigation(gtx C) D {
	th := g.app.Theme
	sk := retro.Avatar(th, "SK")
	sk.Background = retro.Solid(th.Accent)
	sk.Color = th.Foreground
	visited := retro.Link(th, &g.l2, "Visited")
	visited.Visited = true
	hover := retro.Link(th, &g.l3, "Hover")
	hover.Label.Color = th.LinkHover
	badge := func(count int, ic retro.Icon) W {
		return func(gtx C) D {
			return retro.Badge(th, count).Layout(gtx, func(gtx C) D { return ic.LayoutSize(gtx, 22) })
		}
	}
	return g.box(gtx, "Breadcrumb, Pagination, Avatar, Badge, Links", col(10,
		wrap(24, 8,
			inset(layout.Inset{Top: 5}, retro.BreadcrumbOf(th, &g.crumb, "Home", "Shipment", "Create").Layout),
			retro.Pagination(th, &g.pager, 20).Layout,
		),
		row(layout.Middle, 0,
			inset(layout.Inset{Right: 10}, retro.Avatar(th, "JM").Layout),
			inset(layout.Inset{Right: 20}, sk.Layout),
			inset(layout.Inset{Right: 20}, badge(3, retro.IconMail)),
			inset(layout.Inset{Right: 24}, badge(120, retro.IconUser)),
			inset(layout.Inset{Right: 8}, retro.Link(th, &g.l1, "Normal").Layout),
			inset(layout.Inset{Right: 8}, visited.Layout),
			func(gtx C) D {
				// Always drawn in the hover color.
				l := hover.Label
				l.Underline = true
				return l.Layout(gtx)
			},
		),
	))
}

func (g *gallery) calendarBox(gtx C) D {
	th := g.app.Theme
	cal := retro.CalendarOf(th, &g.calendar)
	cal.HideToday = true
	return g.box(gtx, "Calendar & Timeline", row(layout.Start, 14,
		cal.Layout,
		retro.Timeline(th,
			retro.TimelineItem{Title: "Document created", Text: "2026-03-17 14:55 · J. Müller", Highlighted: true},
			retro.TimelineItem{Title: "Items added (3)", Text: "2026-03-17 14:58 · J. Müller"},
			retro.TimelineItem{Title: "Sent for approval", Text: "2026-03-17 15:02 · System"},
		).Layout,
	))
}

func (g *gallery) emptyBox(gtx C) D {
	th := g.app.Theme
	return g.box(gtx, "Empty", func(gtx C) D {
		e := retro.EmptyState(th, retro.IconDocument, "No Data Available", "Adjust the selection criteria and press Execute (F8).")
		e.MinHeight = 120
		return e.Layout(gtx)
	})
}

func (g *gallery) bevels(gtx C) D {
	th := g.app.Theme
	kinds := []struct {
		kind retro.BevelKind
		name string
	}{
		{retro.BevelRaised, "RAISED"}, {retro.BevelRaisedStrong, "RAISED+"}, {retro.BevelSunken, "SUNKEN"},
		{retro.BevelSunkenStrong, "SUNKEN+"}, {retro.BevelFlat, "FLAT"}, {retro.BevelFieldset, "FIELDSET"},
	}
	ws := make([]W, 0, len(kinds))
	for _, k := range kinds {
		ws = append(ws, sized(110, 50, func(gtx C) D {
			return th.Bevel(k.kind, retro.Solid(th.Surface2)).Layout(gtx, func(gtx C) D {
				return layout.Center.Layout(gtx, func(gtx C) D {
					gtx.Constraints.Min = image.Point{}
					l := retro.Bold(th, k.name)
					l.Color = th.ForegroundMuted
					return l.Layout(gtx)
				})
			})
		}))
	}
	return g.box(gtx, "Bevels", wrap(14, 8, ws...))
}

func (g *gallery) colors(gtx C) D {
	th := g.app.Theme
	swatches := []struct {
		name string
		c    color.NRGBA
	}{
		{"Surface", th.Surface}, {"Surface2", th.Surface2}, {"Surface3", th.Surface3},
		{"HeaderBlue1", th.HeaderBlue1}, {"HeaderBlue2", th.HeaderBlue2}, {"HeaderGloss", th.HeaderGloss},
		{"Accent", th.Accent}, {"AccentSoft", th.AccentSoft}, {"AccentPale", th.AccentPale},
		{"BorderMid", th.BorderMid}, {"BorderDark", th.BorderDark}, {"ForegroundMuted", th.ForegroundMuted},
		{"Link", th.Link}, {"StatusError", th.StatusError}, {"StatusWarning", th.StatusWarning},
		{"StatusInfo", th.StatusInfo}, {"StatusSuccess", th.StatusSuccess}, {"ForegroundDisabled", th.ForegroundDisabled},
	}
	ws := make([]W, 0, len(swatches))
	for _, s := range swatches {
		ws = append(ws, sized(74, 0, col(0,
			sized(64, 28, func(gtx C) D {
				b := th.Bevel(retro.BevelFlat, retro.Solid(s.c))
				b.Colors.Flat = th.BorderDark
				return b.Layout(gtx, nil)
			}),
			func(gtx C) D {
				l := retro.Label(th, retro.FontSizeXS, s.name)
				l.MaxLines = 1
				return layout.Inset{Top: 2}.Layout(gtx, l.Layout)
			},
			func(gtx C) D {
				l := retro.Mono(th, fmt.Sprintf("#%02X%02X%02X", s.c.R, s.c.G, s.c.B))
				l.Size = 9
				l.Color = th.ForegroundMuted
				return l.Layout(gtx)
			},
		)))
	}
	return g.box(gtx, "Colors", wrap(10, 8, ws...))
}

func (g *gallery) typography(gtx C) D {
	th := g.app.Theme
	return g.box(gtx, "Typography", col(0,
		retro.H1(th, "Shipment Maintenance — 20px").Layout,
		retro.H2(th, "General data — 16px").Layout,
		retro.H3(th, "Section title — 14px").Layout,
		retro.Body(th, "Body / fields — 11px. ABCDEFGHIJKLMNOPQRSTUVWXYZ 1234567890").Layout,
		retro.Bold(th, "Bold label — Customer Number 3250").Layout,
		retro.Help(th, "Help text — 10px, muted. Enter the customer's tax ID.").Layout,
		retro.Mono(th, "Mono — VL01N · MUC-PRD-01 · 14:55:1293").Layout,
	))
}

func (g *gallery) icons(gtx C) D {
	th := g.app.Theme
	all := retro.Icons()
	ws := make([]W, 0, len(all))
	for _, ic := range all {
		ws = append(ws, sized(74, 0, func(gtx C) D {
			b := th.Bevel(retro.BevelRaised, retro.Solid(th.Surface2))
			b.Padding = layout.UniformInset(4)
			return b.Layout(gtx, func(gtx C) D {
				return layout.Flex{Axis: layout.Vertical, Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(func(gtx C) D { return ic.LayoutSize(gtx, 32) }),
					layout.Rigid(func(gtx C) D {
						l := retro.Help(th, ic.String())
						l.Alignment = text.Middle
						l.MaxLines = 1
						l.Font.Weight = font.Normal
						return layout.Inset{Top: 3}.Layout(gtx, l.Layout)
					}),
				)
			})
		}))
	}
	return g.box(gtx, "Icons", wrap(6, 6, ws...))
}
