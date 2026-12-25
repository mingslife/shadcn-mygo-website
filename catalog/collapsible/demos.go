package collapsible

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/theme"
)

var (
	chevronsUpDown = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m7 15 5 5 5-5"/><path d="m7 9 5-5 5 5"/></svg>`))
	chevronDown    = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m6 9 6 6 6-6"/></svg>`))
	chevronRight   = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m9 18 6-6-6-6"/></svg>`))
	folderIcon     = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M20 20a2 2 0 0 0 2-2V8a2 2 0 0 0-2-2h-7.9a2 2 0 0 1-1.69-.9L9.6 3.9A2 2 0 0 0 7.93 3H4a2 2 0 0 0-2 2v13a2 2 0 0 0 2 2Z"/></svg>`))
	fileIcon       = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M15 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V7Z"/><path d="M14 2v4a2 2 0 0 0 2 2h4"/></svg>`))
	maximizeIcon   = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M8 3H5a2 2 0 0 0-2 2v3"/><path d="M21 8V5a2 2 0 0 0-2-2h-3"/><path d="M3 16v3a2 2 0 0 0 2 2h3"/><path d="M16 21h3a2 2 0 0 0 2-2v-3"/></svg>`))
	minimizeIcon   = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M8 3v3a2 2 0 0 1-2 2H3"/><path d="M21 8h-3a2 2 0 0 1-2-2V3"/><path d="M3 16h3a2 2 0 0 1 2 2v3"/><path d="M16 21v-3a2 2 0 0 1 2-2h3"/></svg>`))
)

// start pins the demo to the top so the growing panel doesn't recenter.
func start(content func()) {
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Start), s.Padding(24, 0, 0, 0)).Children(content)
}

// infoRow is the bordered row of the order card.
func infoRow(content func()) {
	tk := theme.TokensOf()
	ui.Column().Style(s.Width(s.Fill), s.Gap(2), s.Padding(8, 16), s.Radius(tk.Radius-2), s.BorderWidth(1), s.BorderColor(tk.Border)).Children(content)
}

func pairRow(left, right string) {
	tk := theme.TokensOf()
	ui.Row().Style(s.Width(s.Fill)).Children(func() {
		ui.Text(left).Style(s.FontSize(14), s.TextColor(tk.MutedForeground), s.Grow(1))
		ui.Text(right).Style(s.FontSize(14), s.FontWeight(500), s.TextColor(tk.Foreground))
	})
}

// orderCard is the hero layout, shared with the RTL demo.
func orderCard(open *ui.Signal[bool], order, status, shipped, addr, addrLine, items, itemsLine, toggle string) {
	tk := theme.TokensOf()
	ui.Column().Style(s.Width(350), s.Gap(8)).Children(func() {
		var p components.CollapsibleParts
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Padding(0, 16, 0, 16)).Children(func() {
			ui.Text(order).Style(s.FontSize(14), s.FontWeight(600), s.Grow(1), s.TextColor(tk.Foreground))
			p = components.CollapsibleNew(open)
			components.StyleButton(p.Trigger(), "", components.ButtonProps{
				Variant: components.ButtonGhost, Size: components.ButtonSizeIcon,
				Icon: chevronsUpDown, Title: toggle,
			})
		})
		infoRow(func() { pairRow(status, shipped) })
		p.Content(func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
				infoRow(func() {
					ui.Text(addr).Style(s.FontSize(14), s.FontWeight(500), s.TextColor(tk.Foreground))
					ui.Text(addrLine).Style(s.FontSize(14), s.TextColor(tk.MutedForeground))
				})
				infoRow(func() {
					ui.Text(items).Style(s.FontSize(14), s.FontWeight(500), s.TextColor(tk.Foreground))
					ui.Text(itemsLine).Style(s.FontSize(14), s.TextColor(tk.MutedForeground))
				})
			})
		})
	})
}

var demoOpen = ui.NewSignal(false)

// Demo is the docs' order card: a ghost icon trigger flips the details.
func Demo() {
	start(func() {
		orderCard(demoOpen, "Order #4189", "Status", "Shipped",
			"Shipping address", "100 Market St, San Francisco",
			"Items", "2x Studio Headphones", "Toggle details")
	})
}

var basicOpen = ui.NewSignal(false)

// Basic is the card with a full-width ghost trigger; the box washes muted
// while open and the chevron turns.
func Basic() {
	tk := theme.TokensOf()
	ui.Column().Style(s.Width(384)).Children(func() {
		components.Card(func() {
			components.CardContent(func() {
				box := ui.Column().Style(s.Width(s.Fill), s.Radius(tk.Radius-2), s.Background(func() s.Color {
					if basicOpen.Get() {
						return tk.Muted
					}
					return s.Transparent
				}))
				box.Children(func() {
					p := components.CollapsibleNew(basicOpen)
					components.StyleButton(p.Trigger(), "", components.ButtonProps{
						Variant: components.ButtonGhost, Title: "Product details",
					})
					p.Trigger().Style(s.Width(s.Fill)).Style(s.Justify(s.Start))
					p.Trigger().Children(func() {
						ui.Text("Product details").Style(s.SingleLine(true), s.Grow(1), s.TextAlign(s.Start), s.FontSize(14), s.FontWeight(500))
						ui.Icon(chevronDown).Style(s.FontSize(16)).Style(s.Rotate(func() float32 { return 180 * p.Progress() }))
					})
					p.Content(func() {
						ui.Text("This panel can be expanded or collapsed to reveal additional content.").
							Style(s.FontSize(14), s.TextColor(tk.Foreground))
						components.Button("Learn More", components.ButtonProps{Size: components.ButtonSizeXS})
					}, s.Align(s.Start), s.Gap(8), s.Padding(10), s.PaddingTop(0))
				})
			})
		})
	})
}

var (
	settingsOpen = ui.NewSignal(false)
	radiusVals   = [4]*ui.Signal[string]{ui.NewSignal("0"), ui.NewSignal("0"), ui.NewSignal("0"), ui.NewSignal("0")}
)

func inputPair(base int) {
	ui.Row().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
		for i := 0; i < 2; i++ {
			i := i
			components.Input(radiusVals[base+i], components.InputProps{Placeholder: "0"}).Style(s.Grow(1))
		}
	})
}

// Settings reveals two more radius inputs behind an outline icon trigger.
func Settings() {
	tk := theme.TokensOf()
	ui.Column().Style(s.Width(320)).Children(func() {
		components.CardWith(components.CardProps{Small: true}, func() {
			components.CardHeader("Radius", "Set the corner radius of the element.")
			components.CardContent(func() {
				ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Start)).Children(func() {
					// The trigger floats at the row's end so the panel can
					// build below the inputs, as col-span-full does.
					p := components.CollapsibleNew(settingsOpen)
					components.StyleButton(p.Trigger(), "", components.ButtonProps{
						Variant: components.ButtonOutline, Size: components.ButtonSizeIcon,
						Title: "Toggle more fields",
					})
					p.Trigger().Children(func() {
						ui.Dynamic(func() {
							if settingsOpen.Get() {
								ui.Icon(minimizeIcon).Style(s.FontSize(16), s.TextColor(tk.Foreground))
							} else {
								ui.Icon(maximizeIcon).Style(s.FontSize(16), s.TextColor(tk.Foreground))
							}
						})
					})
					p.Trigger().Style(s.Position(s.Absolute)).Style(s.InsetEnd(0)).Style(s.Top(0))
					ui.Column().Style(s.Grow(1), s.Gap(8), s.PaddingEnd(40)).Children(func() {
						inputPair(0)
						p.Content(func() { inputPair(2) })
					})
				})
			})
		})
	})
}

type treeItem struct {
	name  string
	items []treeItem
}

var fileTree = []treeItem{
	{name: "components", items: []treeItem{
		{name: "ui", items: []treeItem{
			{name: "button.tsx"},
			{name: "card.tsx"},
			{name: "dialog.tsx"},
			{name: "input.tsx"},
			{name: "select.tsx"},
			{name: "table.tsx"},
		}},
		{name: "login-form.tsx"},
		{name: "register-form.tsx"},
	}},
	{name: "lib", items: []treeItem{{name: "utils.ts"}, {name: "cn.ts"}, {name: "api.ts"}}},
	{name: "hooks", items: []treeItem{
		{name: "use-media-query.ts"}, {name: "use-debounce.ts"}, {name: "use-local-storage.ts"},
	}},
	{name: "types", items: []treeItem{{name: "index.d.ts"}, {name: "api.d.ts"}}},
	{name: "public", items: []treeItem{{name: "favicon.ico"}, {name: "logo.svg"}, {name: "images"}}},
	{name: "app.tsx"},
	{name: "layout.tsx"},
	{name: "globals.css"},
	{name: "package.json"},
	{name: "tsconfig.json"},
	{name: "README.md"},
	{name: ".gitignore"},
}

var (
	treeOpen   = map[string]*ui.Signal[bool]{}
	treeTabSel = ui.NewSignal(0)
)

func renderTreeItem(it treeItem) {
	tk := theme.TokensOf()
	if len(it.items) > 0 {
		if _, ok := treeOpen[it.name]; !ok {
			treeOpen[it.name] = ui.NewSignal(false)
		}
		ptr := treeOpen[it.name]
		ui.Column().Style(s.Width(s.Fill)).Children(func() {
			p := components.CollapsibleNew(ptr)
			components.StyleButton(p.Trigger(), "", components.ButtonProps{
				Variant: components.ButtonGhost, Size: components.ButtonSizeSM,
				Title: it.name,
			})
			p.Trigger().Style(s.Width(s.Fill)).Style(s.Justify(s.Start))
			p.Trigger().Children(func() {
				ui.Icon(chevronRight).Style(s.FontSize(14)).Style(s.Rotate(func() float32 { return 90 * p.Progress() }))
				ui.Icon(folderIcon).Style(s.FontSize(14))
				ui.Text(it.name).Style(s.SingleLine(true), s.FontSize(12.8), s.FontWeight(500))
			})
			p.Content(func() {
				ui.Column().Style(s.Width(s.Fill), s.Gap(4), s.MarginStart(20)).Children(func() {
					for _, child := range it.items {
						renderTreeItem(child)
					}
				})
			}, s.MarginTop(4))
		})
		return
	}
	// The docs' variant=link size=sm leaf with text-foreground: icon and
	// label both foreground, underlined on hover, no button padding.
	hovered := ui.NewSignal(false)
	b := ui.ButtonBase().Style(
		s.Width(s.Fill), s.Height(28), s.Gap(8),
		s.PaddingStart(6), s.PaddingEnd(10),
		s.Radius(tk.Radius-2), s.Align(s.Center), s.Justify(s.Start),
		s.Cursor(s.CursorPointer), s.Background(s.Transparent),
		s.FontSize(12.8), s.FontWeight(500), s.TextColor(tk.Foreground),
	).FocusRing(false).Label(it.name)
	b.Children(func() {
		ui.Icon(fileIcon).Style(s.FontSize(14), s.TextColor(tk.Foreground))
		ui.Text(it.name).Style(s.SingleLine(true), s.FontSize(12.8), s.TextColor(tk.Foreground), s.UnderlineOffset(4), s.Underline(hovered))
	})
	b.OnHover(hovered.Set)
}

// FileTree nests collapsibles into an explorer, as the AI file tree.
func FileTree() {
	ui.Column().Style(s.Width(256)).Children(func() {
		card := components.CardWith(components.CardProps{Small: true}, func() {
			ui.Column().Style(s.Padding(0, 12, 0, 12)).Children(func() {
				components.Tabs(treeTabSel, []string{"Explorer", "Outline"})
			})
			components.CardContent(func() {
				ui.Column().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
					for _, it := range fileTree {
						renderTreeItem(it)
					}
				})
			})
		})
		// Card className gap-2 (8), tighter than the sm card's default 12.
		card.Style(s.Gap(8))
	})
}

var rtlOpen = ui.NewSignal(false)

// RTL lays the order card out right to left with Arabic labels.
func RTL() {
	components.DirectionProvider(components.DirectionRightToLeft, func() {
		start(func() {
			orderCard(rtlOpen, "الطلب #4189", "الحالة", "تم الشحن",
				"عنوان الشحن", "100 Market St, San Francisco",
				"العناصر", "2x سماعات الاستوديو", "تبديل التفاصيل")
		})
	})
}
