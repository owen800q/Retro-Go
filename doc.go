// Package retro is a retro SAP GUI / Windows 9x style widget set for Gio
// (gioui.org): the Go port of the Retro.NET design system.
//
// It is a style package in the manner of Gio's own material package. The
// state of a control lives in a small struct that the program keeps between
// frames (a widget.Clickable, a retro.Combo, a retro.Table, …); a
// constructor returns a style value whose exported fields can be adjusted
// before Layout draws it:
//
//	th := retro.NewTheme()
//	var save widget.Clickable
//	...
//	if save.Clicked(gtx) {
//		// handle the click
//	}
//	btn := retro.Button(th, &save, "Save")
//	btn.Icon = retro.IconSave
//	btn.Layout(gtx)
//
// # Design rules
//
// Everything is drawn from the design tokens of the Theme: a cool blue-gray
// surface, a navy gradient title bar and a single amber accent. Depth is
// expressed with hard 1px bevels (see Bevel and BevelKind) rather than
// shadows or rounded corners: raised for things that can be pressed, sunken
// for wells that hold data. Bevel lines and pixel glyphs are measured in
// whole device pixels so they stay crisp at every scale, and gradients are
// interpolated in sRGB so they match the CSS and WPF originals.
//
// # Popups
//
// Drop-down lists, menus, tooltips, the date picker calendar and message
// boxes are drawn inside the window in a deferred layer above everything
// else. Lay out MessageBoxOf from the root of the window, with the origin
// at the top-left corner.
//
// # Window chrome
//
// WindowFrame draws the retro title bar and frame for a window created
// with app.Decorated(false); see Window.
package retro
