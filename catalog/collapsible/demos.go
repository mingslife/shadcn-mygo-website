package collapsible

import (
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
func start(c *ui.Context, content func()) {
	ui.Column(c).Fill().AlignItems(ui.Center).Justify(ui.Start).PaddingTop(24).Children(content)
}

// infoRow is the bordered row of the order card.
func infoRow(c *ui.Context, content func()) {
	tk := theme.TokensOf(c)
	ui.Column(c).FillWidth().Gap(2).Padding(8, 16).Radius(tk.Radius-2).
		Border(1, tk.Border).Children(content)
}

func pairRow(c *ui.Context, left, right string) {
	tk := theme.TokensOf(c)
	ui.Row(c).FillWidth().Children(func() {
		ui.Text(c, left).FontSize(14).TextColor(tk.MutedForeground).Grow(1)
		ui.Text(c, right).FontSize(14).FontWeight(500).TextColor(tk.Foreground)
	})
}

// orderCard is the hero layout, shared with the RTL demo.
func orderCard(c *ui.Context, open *bool, order, status, shipped, addr, addrLine, items, itemsLine, toggle string) {
	tk := theme.TokensOf(c)
	ui.Column(c).Width(350).Gap(8).Children(func() {
		var p components.CollapsibleParts
		ui.Row(c).FillWidth().AlignItems(ui.Center).PaddingX(16).Children(func() {
			ui.Text(c, order).FontSize(14).FontWeight(600).
				Grow(1).TextColor(tk.Foreground)
			p = components.CollapsibleNew(c, open)
			components.StyleButton(c, p.Trigger(), "", components.ButtonProps{
				Variant: components.ButtonGhost, Size: components.ButtonSizeIcon,
				Icon: chevronsUpDown, Title: toggle,
			})
		})
		infoRow(c, func() { pairRow(c, status, shipped) })
		p.Content(func() {
			ui.Column(c).FillWidth().Gap(8).Children(func() {
				infoRow(c, func() {
					ui.Text(c, addr).FontSize(14).FontWeight(500).TextColor(tk.Foreground)
					ui.Text(c, addrLine).FontSize(14).TextColor(tk.MutedForeground)
				})
				infoRow(c, func() {
					ui.Text(c, items).FontSize(14).FontWeight(500).TextColor(tk.Foreground)
					ui.Text(c, itemsLine).FontSize(14).TextColor(tk.MutedForeground)
				})
			})
		})
	})
}

var demoOpen bool

// Demo is the docs' order card: a ghost icon trigger flips the details.
func Demo(c *ui.Context) {
	start(c, func() {
		orderCard(c, &demoOpen, "Order #4189", "Status", "Shipped",
			"Shipping address", "100 Market St, San Francisco",
			"Items", "2x Studio Headphones", "Toggle details")
	})
}

var basicOpen bool

// Basic is the card with a full-width ghost trigger; the box washes muted
// while open and the chevron turns.
func Basic(c *ui.Context) {
	tk := theme.TokensOf(c)
	ui.Column(c).Width(384).Children(func() {
		components.Card(c, func() {
			components.CardContent(c, func() {
				box := ui.Column(c).FillWidth().Radius(tk.Radius - 2)
				if basicOpen {
					box.Background(tk.Muted)
				}
				box.Children(func() {
					p := components.CollapsibleNew(c, &basicOpen)
					components.StyleButton(c, p.Trigger(), "", components.ButtonProps{
						Variant: components.ButtonGhost, Title: "Product details",
					})
					p.Trigger().FillWidth().Justify(ui.Start)
					p.Trigger().Children(func() {
						ui.Text(c, "Product details").SingleLine().Grow(1).
							TextAlign(ui.Start).FontSize(14).FontWeight(500)
						ui.Icon(c, chevronDown).FontSize(16).Rotate(180 * p.Progress())
					})
					panel := p.Content(func() {
						ui.Text(c, "This panel can be expanded or collapsed to reveal additional content.").
							FontSize(14).TextColor(tk.Foreground)
						components.Button(c, "Learn More", components.ButtonProps{Size: components.ButtonSizeXS})
					})
					if panel.Valid() {
						panel.AlignItems(ui.Start).Gap(8).Padding(10).PaddingTop(0)
					}
				})
			})
		})
	})
}

var (
	settingsOpen bool
	radiusVals   = [4]string{"0", "0", "0", "0"}
)

func inputPair(c *ui.Context, base int) {
	ui.Row(c).FillWidth().Gap(8).Children(func() {
		for i := 0; i < 2; i++ {
			i := i
			components.Input(c, &radiusVals[base+i], components.InputProps{Placeholder: "0"}).Grow(1)
		}
	})
}

// Settings reveals two more radius inputs behind an outline icon trigger.
func Settings(c *ui.Context) {
	ui.Column(c).Width(320).Children(func() {
		components.CardWith(c, components.CardProps{Small: true}, func() {
			components.CardHeader(c, "Radius", "Set the corner radius of the element.")
			components.CardContent(c, func() {
				ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Start).Children(func() {
					// The trigger floats at the row's end so the panel can
					// build below the inputs, as col-span-full does.
					p := components.CollapsibleNew(c, &settingsOpen)
					icon := maximizeIcon
					if settingsOpen {
						icon = minimizeIcon
					}
					components.StyleButton(c, p.Trigger(), "", components.ButtonProps{
						Variant: components.ButtonOutline, Size: components.ButtonSizeIcon,
						Icon: icon, Title: "Toggle more fields",
					})
					p.Trigger().Absolute().End(0).Top(0)
					ui.Column(c).Grow(1).Gap(8).PaddingEnd(40).Children(func() {
						inputPair(c, 0)
						p.Content(func() { inputPair(c, 2) })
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
	treeOpen   = map[string]*bool{}
	treeTabSel int
)

func renderTreeItem(c *ui.Context, it treeItem) {
	tk := theme.TokensOf(c)
	if len(it.items) > 0 {
		if _, ok := treeOpen[it.name]; !ok {
			open := false
			treeOpen[it.name] = &open
		}
		ptr := treeOpen[it.name]
		ui.Column(c).FillWidth().Children(func() {
			p := components.CollapsibleNew(c, ptr)
			components.StyleButton(c, p.Trigger(), "", components.ButtonProps{
				Variant: components.ButtonGhost, Size: components.ButtonSizeSM,
				Title: it.name,
			})
			p.Trigger().FillWidth().Justify(ui.Start)
			p.Trigger().Children(func() {
				ui.Icon(c, chevronRight).FontSize(14).Rotate(90 * p.Progress())
				ui.Icon(c, folderIcon).FontSize(14)
				ui.Text(c, it.name).SingleLine().FontSize(12.8).FontWeight(500)
			})
			panel := p.Content(func() {
				ui.Column(c).FillWidth().Gap(4).MarginStart(20).Children(func() {
					for _, child := range it.items {
						renderTreeItem(c, child)
					}
				})
			})
			if panel.Valid() {
				panel.MarginTop(4)
			}
		})
		return
	}
	b := components.Button(c, it.name, components.ButtonProps{
		Variant: components.ButtonLink, Size: components.ButtonSizeSM,
		Icon: fileIcon, Title: it.name,
	})
	b.FillWidth().Justify(ui.Start).TextColor(tk.Foreground)
}

// FileTree nests collapsibles into an explorer, as the AI file tree.
func FileTree(c *ui.Context) {
	ui.Column(c).Width(256).Children(func() {
		components.CardWith(c, components.CardProps{Small: true}, func() {
			ui.Column(c).PaddingX(12).Children(func() {
				components.Tabs(c, &treeTabSel, []string{"Explorer", "Outline"})
			})
			components.CardContent(c, func() {
				ui.Column(c).FillWidth().Gap(4).Children(func() {
					for _, it := range fileTree {
						renderTreeItem(c, it)
					}
				})
			})
		})
	})
}

var rtlOpen bool

// RTL lays the order card out right to left with Arabic labels.
func RTL(c *ui.Context) {
	components.DirectionProvider(c, components.DirectionRightToLeft, func() {
		start(c, func() {
			orderCard(c, &rtlOpen, "الطلب #4189", "الحالة", "تم الشحن",
				"عنوان الشحن", "100 Market St, San Francisco",
				"العناصر", "2x سماعات الاستوديو", "تبديل التفاصيل")
		})
	})
}
