# Retro-Go

**A pixel-faithful retro enterprise widget set for Go**: the beveled, 3D look of classic SAP GUI / Windows 9x workstations, built on [Gio](https://gioui.org). It is the Go port of the [Retro.NET](https://github.com/owen800q/Retro.NET) design system and WPF control library.

![Shipment Maintenance demo](docs/screenshots/shipment.png)

- **A style package for Gio**, used like Gio's own `material`: `retro.Button`, `retro.Editor`, `retro.ComboBox`, `retro.DataGrid`, `retro.WindowFrame` and friends, drawn pixel by pixel so the 1px bevels match the original.
- **Every control of the design system**: buttons, inputs, check boxes, radio buttons, switches, tabs, group boxes, expanders, lists, trees, tables, progress bars, sliders, scroll bars, menus, context menus, toolbars, status bars, tooltips, calendars, date pickers, links, window chrome, message boxes, tags, message strips, badges, avatars, breadcrumbs, pagination, form fields, timelines and empty states.
- **44 pixel-style icons** (`retro.IconSave`, `retro.IconExecute`, …), generated from the design system's SVG sprite.
- **Design tokens** on the `Theme`: colors, gradients, type scale and spacing.
- Pure Go, no cgo on Windows. Runs wherever Gio runs: Windows, macOS, Linux.

## Install

```
go get github.com/owen800q/Retro-Go
```

Requires Go 1.24 or newer. On Linux, install Gio's [build dependencies](https://gioui.org/doc/install/linux) first.

## Quick start

State lives in small structs you keep between frames; a constructor returns a style value you can adjust before `Layout` draws it.

```go
package main

import (
	"log"
	"os"

	"gioui.org/app"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
	"gioui.org/widget"

	retro "github.com/owen800q/Retro-Go"
)

func main() {
	go func() {
		w := new(app.Window)
		// The retro chrome replaces the system title bar.
		w.Option(app.Title("Shipment"), app.Size(unit.Dp(480), unit.Dp(260)), app.Decorated(false))

		th := retro.NewTheme()
		var (
			ops     op.Ops
			win     retro.Window
			save    widget.Clickable
			carrier retro.Combo
			status  = "Ready."
		)
		carriers := []string{"DHL Freight", "UPS Ground", "FedEx Express"}

		for {
			switch e := w.Event().(type) {
			case app.DestroyEvent:
				if e.Err != nil {
					log.Fatal(e.Err)
				}
				os.Exit(0)
			case app.ConfigEvent:
				win.Maximized = e.Config.Mode == app.Maximized
			case app.FrameEvent:
				gtx := app.NewContext(&ops, e)
				w.Perform(win.Update(gtx)) // minimize, maximize, close
				if save.Clicked(gtx) {
					status = "Saved with " + carrier.Value + "."
				}

				frame := retro.WindowFrame(th, &win, "Shipment: Display 0000080014")
				frame.Icon = retro.IconDocument
				frame.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return retro.Toolbar(th).Layout(gtx,
								retro.ToolbarButton(th, &save, retro.IconSave, "Save").Layout)
						}),
						layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
							return layout.UniformInset(8).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
								field := retro.FormField(th, "Carrier")
								field.Required = true
								return field.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
									combo := retro.ComboBox(th, &carrier, carriers)
									combo.Width = 200
									return combo.Layout(gtx)
								})
							})
						}),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return retro.StatusBar(th).Layout(gtx, retro.Bold(th, status).Layout, nil)
						}),
					)
				})
				e.Frame(gtx.Ops)
			}
		}
	}()
	app.Main()
}
```

## Controls

| Control | Constructor | State |
| --- | --- | --- |
| Push, icon and toolbar buttons | `Button`, `IconButton`, `ToolbarButton` | `widget.Clickable` |
| Toggle buttons | `ToggleButton`, `ToolbarToggle` | `widget.Bool` |
| Check box (with indeterminate), radio button, switch | `CheckBox`, `RadioButton`, `ToggleSwitch` | `widget.Bool`, `widget.Enum` |
| Text field, password box | `Editor`, `PasswordBox` | `widget.Editor` |
| Select field | `ComboBox` | `Combo` |
| Date field with drop-down calendar | `DatePickerOf` | `DatePicker` |
| Month calendar | `CalendarOf` | `Calendar` |
| List box | `ListBoxOf` | `ListBox` |
| Tree view | `TreeView` | `Tree`, `TreeNode` |
| Table with selection and sortable headers | `DataGrid` | `Table` |
| Scrollable list with the classic scroll bar | `List` | `ListState` |
| Tabs | `TabControl` | `Tabs` |
| Fieldset, collapsible panel | `GroupBox`, `Expander` | `widget.Bool` |
| Toolbar, status bar, separators | `Toolbar`, `StatusBar`, `ToolbarSeparator`, `Separator` | |
| Menu bar, menu panel, context menu | `MenuBarOf`, `MenuPanel`, `ContextMenuOf` | `MenuBar`, `MenuState`, `ContextMenu` |
| Tooltip | `Tooltip`, `TooltipLabel` | `Tip` |
| Progress bar (with indeterminate stripes), slider | `ProgressBar`, `Slider` | `widget.Float` |
| Text styles and links | `H1`, `H2`, `H3`, `Body`, `Bold`, `Help`, `Mono`, `Label`, `Link` | `widget.Clickable` |
| Window chrome | `WindowFrame` | `Window` |
| Modal message box | `MessageBoxOf` | `MessageBox` |
| Status tag, inline message | `Tag`, `MessageStrip` | |
| Count badge, avatar | `Badge`, `Avatar` | |
| Breadcrumb, pagination | `BreadcrumbOf`, `Pagination` | `Breadcrumb`, `Pager` |
| Form row with label, help and error text | `FormField` | |
| Timeline, empty view placeholder | `Timeline`, `EmptyState` | |
| Bevels and panels | `Theme.Bevel`, `Panel`, `InsetPanel`, `Banner`, `Popover`, `Well` | |
| Icons and pixel glyphs | `Icon` (`IconSave`, …), `Glyph` (`GlyphCheck`, …) | |

Interactive state follows Gio's conventions: `Clicked`, `Changed`, `Selected` and similar methods report what the user did since the last frame.

```go
if table.Changed() {
	rows := table.Selection()
	// ...
}

box.Show("Confirm Delete", "Delete document 6000068252?", retro.ButtonsOKCancel, retro.MessageWarning)
// later, every frame:
if result, ok := box.Result(); ok && result == retro.ResultOK {
	// ...
}
```

## Design system

The look is defined by a few rules, carried over unchanged from Retro.NET:

- **Three surfaces, one accent.** A cool blue-gray desktop (`Surface`), lighter panels (`Surface2`), white wells (`SurfaceInset`), a navy gradient title bar and a single amber `Accent` for selection.
- **Depth is a 1px bevel.** Raised for things you can press, sunken for wells that hold data. No rounded corners, no blurred shadows.
- **Dense and square.** 11px body text, 22px inputs, 24px buttons, 4px spacing rhythm.

`BevelKind` draws the six bevels: `BevelRaised`, `BevelRaisedStrong`, `BevelSunken`, `BevelSunkenStrong`, `BevelFlat` and `BevelFieldset`.

```go
th.Bevel(retro.BevelSunkenStrong, retro.Solid(th.SurfaceInset)).Layout(gtx, content)
```

All tokens are fields of the `Theme` (`Palette`, `Gradients`, `Face`, `MonoFace`, `TextSize`), so a theme can be adjusted before the first frame:

```go
th := retro.NewTheme()
th.Accent = color.NRGBA{R: 0x2E, G: 0x8B, B: 0x3E, A: 0xFF}
th.Gradients = retro.DefaultGradients(th.Palette)
```

The original design files (tokens, CSS components, icon sprite and HTML previews) are in [`design/`](design/).

![Component gallery](docs/screenshots/gallery.png)

### Fonts

The theme asks for Microsoft Sans Serif, then Tahoma, then DejaVu Sans, and falls back to the Go fonts that are embedded in the binary. No Microsoft font is distributed with this module. Use `retro.NewThemeWithShaper` to supply your own font collection.

## Demo

```
go run github.com/owen800q/Retro-Go/cmd/retro-demo@latest
```

The demo is the Shipment Maintenance transaction from the design system. **Goto > Component Gallery** (or `-gallery` on the command line) shows every control. A prebuilt Windows executable is attached to each [release](https://github.com/owen800q/Retro-Go/releases).

| | |
| --- | --- |
| ![Items](docs/screenshots/shipment-items.png) | ![Menu](docs/screenshots/shipment-menu.png) |
| ![Message box](docs/screenshots/shipment-dialog.png) | ![Empty state](docs/screenshots/shipment-documents.png) |

## Differences from Retro.NET

Gio is an immediate-mode toolkit, so the port is a set of widgets and not a theme applied to existing controls.

- Popups (drop-downs, menus, tooltips, the date picker and message boxes) are drawn inside the window, not in separate OS windows. They are not flipped when they would leave the window.
- `MessageBox` is modal within its window and reports its result through `Result` or `OnResult`; `Show` does not block.
- Not ported: the editable combo box, the rich text box, in-cell editing and column resizing in the table, horizontal scroll bars and arrow-key navigation inside lists and menus.
- Text is rendered by Gio's shaper with antialiasing, so glyph shapes differ slightly from WPF's GDI-style text.

## Development

```
go build ./...
go test ./...
```

The tests cover the layout logic, drive the controls with synthetic mouse and keyboard input, and compare rendered pixels against the design tokens. Rendering uses Gio's headless GPU backend; on Linux without a display the tests select Mesa's surfaceless EGL platform (`EGL_PLATFORM=surfaceless`) and are skipped when no GPU context can be created. Set `RETRO_SNAPSHOT_DIR` to keep the rendered PNGs:

```
RETRO_SNAPSHOT_DIR=docs/screenshots go test -run TestDemo .
```

The icons are generated from the SVG sprite:

```
go generate ./...
```

To build the Windows demo from any platform:

```
GOOS=windows GOARCH=amd64 go build -ldflags "-H windowsgui" -o retro-demo.exe ./cmd/retro-demo
```

CI builds this executable for every pull request (the `retro-demo-windows-amd64` artifact of the build workflow). Publishing a GitHub release with a `v*` tag, or running the build workflow manually with a tag, attaches it to that release.

## License

[Apache License 2.0](LICENSE).
