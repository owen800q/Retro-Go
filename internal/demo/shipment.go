package demo

import (
	"fmt"
	"image"

	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget"

	retro "github.com/owen800q/Retro-Go"
)

type item struct {
	doc, material string
	qty           int
	uom           string
	price         float64
	status        string
	tone          retro.Tone
}

var items = []item{
	{"10000234", "Steel beam I-200", 12, "EA", 348.50, "Open", retro.ToneInfo},
	{"10000235", "Pallet hardwood", 24, "EA", 85.00, "Open", retro.ToneInfo},
	{"10000236", "Hydraulic fluid 20L", 8, "EA", 142.75, "Hold", retro.ToneWarning},
	{"10000237", "Bolt M12×50 (box 100)", 50, "BX", 18.40, "Open", retro.ToneInfo},
	{"10000238", "Insulation foam roll", 6, "EA", 92.00, "Error", retro.ToneError},
	{"10000239", "Cable harness 12m", 4, "EA", 230.10, "Open", retro.ToneInfo},
}

var (
	carriers   = []string{"DHL Freight", "UPS Ground", "FedEx Express", "Schenker", "Kuehne+Nagel"}
	services   = []string{"Standard", "Express", "Economy"}
	priorities = []string{"Low", "Normal", "High", "Critical"}
	payments   = []string{"Net 14", "Net 30", "Net 60", "Prepaid"}
)

type toolButton struct {
	icon  retro.Icon
	text  string
	tip   string
	click widget.Clickable
	hint  retro.Tip
}

type shipment struct {
	app *App

	menu   retro.MenuBar
	tools  []*toolButton
	change widget.Clickable
	crumb  retro.Breadcrumb
	tabs   retro.Tabs

	id, route, pickup, delivery, custNo, taxID, name widget.Editor
	carrier, service, priority, payment              retro.Combo
	express                                          widget.Bool

	table  retro.Table
	checks [6]widget.Bool
	attach widget.Clickable

	save, back, cancel widget.Clickable
	status             string
}

func (s *shipment) init(a *App) {
	s.app = a
	s.status = "Ready."
	for _, t := range []struct {
		icon retro.Icon
		text string
		tip  string
	}{
		{retro.IconNew, "", "New (Ctrl+N)"},
		{retro.IconOpen, "", "Open (Ctrl+O)"},
		{retro.IconSave, "", "Save (Ctrl+S)"},
		{},
		{retro.IconPrint, "", "Print (Ctrl+P)"},
		{retro.IconFind, "", "Find"},
		{},
		{retro.IconBack, "", "Back"},
		{retro.IconForward, "", "Forward"},
		{retro.IconUp, "", "Up"},
		{},
		{retro.IconExecute, "Execute", "Execute (F8)"},
		{retro.IconRefresh, "", "Refresh"},
		{retro.IconDelete, "", "Delete"},
		{},
		{retro.IconTable, "", "Table Settings"},
		{retro.IconFilter, "", "Filter"},
		{retro.IconSort, "", "Sort"},
		{retro.IconExport, "", "Export"},
		{},
		{retro.IconHelp, "", "Help"},
	} {
		if t.icon == retro.NoIcon {
			s.tools = append(s.tools, nil)
			continue
		}
		s.tools = append(s.tools, &toolButton{icon: t.icon, text: t.text, tip: t.tip})
	}
	single := func(e *widget.Editor, txt string) {
		e.SingleLine = true
		e.SetText(txt)
	}
	single(&s.id, "0000080014")
	single(&s.route, "DE-HAM → FR-LYO")
	single(&s.pickup, "2026-03-17")
	single(&s.delivery, "2026-03-21")
	single(&s.custNo, "6000068250")
	single(&s.taxID, "DE123456789")
	single(&s.name, "ACME Industrial Logistics GmbH")
	s.carrier.Value = carriers[0]
	s.service.Value = services[0]
	s.priority.Value = priorities[1]
	s.payment.Value = payments[1]
	s.table.Multi = true
	s.table.Select(2)
	s.checks[2].Value = true
}

func (s *shipment) say(format string, args ...any) { s.status = fmt.Sprintf(format, args...) }

func (s *shipment) menus() []retro.Menu {
	a := s.app
	cmd := func(name string) func() { return func() { s.say("%s.", name) } }
	return []retro.Menu{
		{Title: "Shipment", Items: []retro.MenuItem{
			{Text: "New", Icon: retro.IconNew, Shortcut: "Ctrl+N", OnClick: cmd("New shipment")},
			{Text: "Open…", Icon: retro.IconOpen, Shortcut: "Ctrl+O", OnClick: cmd("Open")},
			{Text: "Save", Icon: retro.IconSave, Shortcut: "Ctrl+S", OnClick: s.onSave},
			{Text: "Save As…", Icon: retro.IconSaveAs, Disabled: true},
			retro.MenuSeparator(),
			{Text: "Print…", Icon: retro.IconPrint, Shortcut: "Ctrl+P", OnClick: cmd("Print")},
			retro.MenuSeparator(),
			{Text: "Exit", Icon: retro.IconClose, Shortcut: "Alt+F4", OnClick: func() { a.quit = true }},
		}},
		{Title: "Edit", Items: []retro.MenuItem{
			{Text: "Cut", Icon: retro.IconCut, Shortcut: "Ctrl+X", OnClick: cmd("Cut")},
			{Text: "Copy", Icon: retro.IconCopy, Shortcut: "Ctrl+C", OnClick: cmd("Copy")},
			{Text: "Paste", Icon: retro.IconPaste, Shortcut: "Ctrl+V", OnClick: cmd("Paste")},
			retro.MenuSeparator(),
			{Text: "Delete", Icon: retro.IconDelete, Shortcut: "Shift+F2", OnClick: s.onDelete},
		}},
		{Title: "Goto", Items: []retro.MenuItem{
			{Text: "Component Gallery…", Icon: retro.IconTable, OnClick: func() { a.Screen = ScreenGallery }},
			{Text: "Back", Icon: retro.IconBack, Shortcut: "F3", OnClick: cmd("Back")},
			{Text: "Settings", Icon: retro.IconSettings, Items: []retro.MenuItem{
				{Text: "Express Delivery", Checked: s.express.Value, OnClick: func() { s.express.Value = !s.express.Value }},
				{Text: "Table Settings…", Icon: retro.IconTable, OnClick: cmd("Table settings")},
			}},
		}},
		{Title: "System", Items: []retro.MenuItem{
			{Text: "User Profile", Icon: retro.IconUser, OnClick: cmd("User profile")},
			{Text: "Lock Screen", Icon: retro.IconLock, OnClick: cmd("Locked")},
		}},
		{Title: "Help", Items: []retro.MenuItem{
			{Text: "Application Help", Icon: retro.IconHelp, Shortcut: "F1", OnClick: s.onHelp},
		}},
	}
}

func (s *shipment) onSave() {
	s.say("Shipment %s saved.", s.id.Text())
}

func (s *shipment) onDelete() {
	s.app.Msg.Show("Confirm Delete", "Delete document 6000068252? This action cannot be undone.",
		retro.ButtonsOKCancel, retro.MessageWarning)
	s.app.Msg.OnResult = func(r retro.MessageBoxResult) {
		if r == retro.ResultOK {
			s.say("Document deleted.")
		} else {
			s.say("Delete cancelled.")
		}
	}
}

func (s *shipment) onHelp() {
	s.app.Msg.Show("Application Help", "Retro-Go demo: the Shipment Maintenance transaction.\nChoose Goto > Component Gallery to see every control.",
		retro.ButtonsOK, retro.MessageInformation)
	s.app.Msg.OnResult = nil
}

func (s *shipment) update(gtx C) {
	a := s.app
	for _, t := range s.tools {
		if t == nil || !t.click.Clicked(gtx) {
			continue
		}
		switch t.icon {
		case retro.IconSave:
			s.onSave()
		case retro.IconDelete:
			s.onDelete()
		case retro.IconHelp:
			s.onHelp()
		case retro.IconTable:
			a.Screen = ScreenGallery
		default:
			s.say("%s.", t.tip)
		}
	}
	if s.change.Clicked(gtx) {
		s.say("Switched to Change mode.")
	}
	if i, ok := s.crumb.Clicked(); ok {
		s.say("Navigate to %s.", []string{"Home", "Logistics", "Shipment"}[i])
	}
	if s.save.Clicked(gtx) {
		s.onSave()
	}
	if s.back.Clicked(gtx) {
		s.say("Back.")
	}
	if s.cancel.Clicked(gtx) {
		a.Msg.Show("Exit Transaction", "Save changes to shipment 0000080014 before leaving?",
			retro.ButtonsYesNoCancel, retro.MessageQuestion)
		a.Msg.OnResult = func(r retro.MessageBoxResult) { s.say("Exit transaction: %s.", r) }
	}
	if s.attach.Clicked(gtx) {
		s.say("Attach a document.")
	}
	if s.carrier.Changed() {
		s.say("Carrier changed to %s.", s.carrier.Value)
	}
	for i := range s.checks {
		if s.checks[i].Update(gtx) {
			s.table.SetSelected(i, s.checks[i].Value)
		}
	}
	if s.table.Changed() {
		for i := range s.checks {
			s.checks[i].Value = s.table.Selected(i)
		}
		s.say("%d of %d items selected.", len(s.table.Selection()), len(items))
	}
}

func (s *shipment) layout(gtx C) D {
	th := s.app.Theme
	s.update(gtx)
	win := retro.WindowFrame(th, &s.app.Window, "Shipment: Display 0000080014")
	win.Icon = retro.IconDocument
	win.HideFrame = s.app.Window.Maximized
	return win.Layout(gtx, func(gtx C) D {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(retro.MenuBarOf(th, &s.menu, s.menus()...).Layout),
			layout.Rigid(s.layoutToolbar),
			layout.Flexed(1, func(gtx C) D {
				return layout.UniformInset(6).Layout(gtx, s.layoutContent)
			}),
			layout.Rigid(func(gtx C) D {
				return retro.StatusBar(th).Layout(gtx,
					retro.Bold(th, s.status).Layout,
					func(gtx C) D {
						l := retro.Mono(th, "VL01N · MUC-PRD-01 · 14:55:1293")
						l.Size = retro.FontSizeXS
						return l.Layout(gtx)
					})
			}),
		)
	})
}

func (s *shipment) layoutToolbar(gtx C) D {
	th := s.app.Theme
	ws := make([]W, 0, len(s.tools))
	for _, t := range s.tools {
		if t == nil {
			ws = append(ws, retro.ToolbarSeparator(th))
			continue
		}
		ws = append(ws, func(gtx C) D {
			return retro.Tooltip(th, &t.hint, t.tip).Layout(gtx, retro.ToolbarButton(th, &t.click, t.icon, t.text).Layout)
		})
	}
	return retro.Toolbar(th).Layout(gtx, ws...)
}

func (s *shipment) layoutContent(gtx C) D {
	th := s.app.Theme
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx C) D {
			gtx.Constraints.Min.X = gtx.Constraints.Max.X
			return th.Banner().Layout(gtx, row(layout.Middle, 0,
				inset(layout.Inset{Right: 6}, func(gtx C) D { return retro.IconInfo.LayoutSize(gtx, 14) }),
				retro.Body(th, "You are viewing this document in ").Layout,
				retro.Bold(th, "Display").Layout,
				retro.Body(th, " mode. Switch to ").Layout,
				retro.Link(th, &s.change, "Change").Layout,
				retro.Body(th, " to edit.").Layout,
			))
		}),
		layout.Rigid(layout.Spacer{Height: 6}.Layout),
		layout.Rigid(func(gtx C) D {
			gtx.Constraints.Min.X = gtx.Constraints.Max.X
			return th.InsetPanel().Layout(gtx,
				retro.BreadcrumbOf(th, &s.crumb, "Home", "Logistics", "Shipment", "0000080014").Layout)
		}),
		layout.Rigid(layout.Spacer{Height: 6}.Layout),
		layout.Flexed(1, func(gtx C) D {
			gtx.Constraints.Min = gtx.Constraints.Max
			tabs := retro.TabControl(th, &s.tabs,
				retro.TabItem{Title: "Header"},
				retro.TabItem{Title: fmt.Sprintf("Items (%d)", len(items))},
				retro.TabItem{Title: "Documents"},
				retro.TabItem{Title: "Log", Disabled: true},
			)
			return tabs.Layout(gtx, func(gtx C, index int) D {
				switch index {
				case 1:
					return s.layoutItems(gtx)
				case 2:
					return s.layoutDocuments(gtx)
				}
				return s.layoutHeader(gtx)
			})
		}),
		layout.Rigid(layout.Spacer{Height: 6}.Layout),
		layout.Rigid(func(gtx C) D {
			gtx.Constraints.Min.X = gtx.Constraints.Max.X
			return layout.E.Layout(gtx, row(layout.Middle, 4,
				func(gtx C) D {
					b := retro.Button(th, &s.save, "Save")
					b.Icon = retro.IconSave
					return b.Layout(gtx)
				},
				func(gtx C) D {
					b := retro.Button(th, &s.back, "Back")
					b.Icon = retro.IconBack
					return b.Layout(gtx)
				},
				retro.Button(th, &s.cancel, "Cancel").Layout,
			))
		}),
	)
}

func (s *shipment) field(label string, required bool, w W) W {
	th := s.app.Theme
	return func(gtx C) D {
		f := retro.FormField(th, label)
		f.LabelWidth = 100
		f.Required = required
		return f.Layout(gtx, loose(w))
	}
}

func (s *shipment) editor(e *widget.Editor, width unit.Dp) W {
	th := s.app.Theme
	return func(gtx C) D {
		ed := retro.Editor(th, e, "")
		ed.Width = width
		return ed.Layout(gtx)
	}
}

func (s *shipment) combo(c *retro.Combo, options []string, width unit.Dp) W {
	th := s.app.Theme
	return func(gtx C) D {
		cb := retro.ComboBox(th, c, options)
		cb.Width = width
		return cb.Layout(gtx)
	}
}

func (s *shipment) layoutHeader(gtx C) D {
	th := s.app.Theme
	general := func(gtx C) D {
		return retro.GroupBox(th, "General data").Layout(gtx, col(0,
			s.field("Shipment", true, row(layout.Middle, 6,
				disabled(s.editor(&s.id, 140)),
				retro.Help(th, "VL01N · 0000080014").Layout,
			)),
			s.field("Carrier", true, s.combo(&s.carrier, carriers, 200)),
			s.field("Service", false, s.combo(&s.service, services, 200)),
			s.field("Route", false, s.editor(&s.route, 200)),
		))
	}
	dates := func(gtx C) D {
		express := "Off"
		if s.express.Value {
			express = "On — surcharge applied"
		}
		return retro.GroupBox(th, "Dates & Status").Layout(gtx, col(0,
			s.field("Pickup", false, s.editor(&s.pickup, 120)),
			s.field("Delivery", false, s.editor(&s.delivery, 120)),
			s.field("Priority", false, s.combo(&s.priority, priorities, 120)),
			s.field("Express?", false, inset(layout.Inset{Top: 2}, retro.ToggleSwitch(th, &s.express, express).Layout)),
			s.field("Status", false, inset(layout.Inset{Top: 3}, retro.Tag(th, retro.ToneWarning, "Pending posting").Layout)),
		))
	}
	customer := func(gtx C) D {
		return retro.GroupBox(th, "Customer").Layout(gtx, row(layout.Start, 0,
			sized(240, 0, col(0,
				s.field("Customer No.", false, s.editor(&s.custNo, 120)),
				s.field("Tax ID", false, s.editor(&s.taxID, 120)),
			)),
			sized(400, 0, col(0,
				s.field("Name", false, s.editor(&s.name, 260)),
				s.field("Payment", false, s.combo(&s.payment, payments, 140)),
			)),
		))
	}
	gtx.Constraints.Min.Y = 0
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx C) D {
			// Both boxes of the first row are as tall as the taller one.
			m := gtx
			m.Constraints.Min = image.Point{}
			m.Constraints.Max.X = (gtx.Constraints.Max.X - gtx.Dp(10)) / 2
			rec := discard(gtx)
			h := max(general(m).Size.Y, dates(m).Size.Y)
			rec()
			gtx.Constraints.Min.Y = h
			return columns(10, general, dates)(gtx)
		}),
		layout.Rigid(layout.Spacer{Height: 10}.Layout),
		layout.Rigid(func(gtx C) D {
			gtx.Constraints.Min.X = gtx.Constraints.Max.X
			return customer(gtx)
		}),
	)
}

func (s *shipment) layoutItems(gtx C) D {
	th := s.app.Theme
	gtx.Constraints.Min = gtx.Constraints.Max
	grid := retro.DataGrid(th, &s.table,
		retro.Column{Title: "", Width: 28},
		retro.Column{Title: "Document", Width: 110, Sortable: true},
		retro.Column{Title: "Material", Sortable: true},
		retro.Column{Title: "Qty", Width: 60, Alignment: text.End},
		retro.Column{Title: "UoM", Width: 50},
		retro.Column{Title: "Unit Price", Width: 100, Alignment: text.End},
		retro.Column{Title: "Amount", Width: 110, Alignment: text.End},
		retro.Column{Title: "Status", Width: 90},
	)
	return grid.Layout(gtx, len(items), func(gtx C, r, c int) D {
		it := items[r]
		label := func(txt string) D {
			l := retro.Body(th, txt)
			l.MaxLines = 1
			return l.Layout(gtx)
		}
		switch c {
		case 0:
			return retro.CheckBox(th, &s.checks[r], "").Layout(gtx)
		case 1:
			return label(it.doc)
		case 2:
			return label(it.material)
		case 3:
			return label(fmt.Sprint(it.qty))
		case 4:
			return label(it.uom)
		case 5:
			return label(fmt.Sprintf("%.2f", it.price))
		case 6:
			l := retro.Body(th, fmt.Sprintf("%.2f", float64(it.qty)*it.price))
			l.Font.Weight = font.Bold
			return l.Layout(gtx)
		default:
			return retro.Tag(th, it.tone, it.status).Layout(gtx)
		}
	})
}

func (s *shipment) layoutDocuments(gtx C) D {
	th := s.app.Theme
	gtx.Constraints.Min = gtx.Constraints.Max
	e := retro.EmptyState(th, retro.IconDocument, "No Documents", "Attach a delivery note, invoice, or photo to this shipment.")
	e.Action = retro.Button(th, &s.attach, "Attach…").Layout
	return e.Layout(gtx)
}
