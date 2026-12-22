package separator

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/theme"
)

// Demo is the docs hero: a title and subtitle, a rule, then a description.
func Demo(c *ui.Context) {
	tk := theme.TokensOf(c)
	ui.Column(c).Width(384).Gap(16).Children(func() {
		ui.Column(c).Gap(6).FillWidth().Children(func() {
			ui.Text(c, "shadcn/ui").FontSize(14).FontWeight(500).FixedLineHeight(14)
			ui.Text(c, "The Foundation for your Design System").FontSize(14).TextColor(tk.MutedForeground)
		})
		components.Separator(c, components.SeparatorHorizontal)
		ui.Text(c, "A set of beautifully designed components that you can customize, extend, and build on.").
			FontSize(14).FillWidth()
	})
}

// Vertical separates Blog, Docs and Source in a row.
func Vertical(c *ui.Context) {
	ui.Row(c).Height(20).AlignItems(ui.Center).Gap(16).Children(func() {
		ui.Text(c, "Blog").FontSize(14)
		components.Separator(c, components.SeparatorVertical)
		ui.Text(c, "Docs").FontSize(14)
		components.Separator(c, components.SeparatorVertical)
		ui.Text(c, "Source").FontSize(14)
	})
}

// menuColumn is a title over a muted description, as the docs' menu items.
func menuColumn(c *ui.Context, title, description string) {
	tk := theme.TokensOf(c)
	ui.Column(c).Gap(4).Children(func() {
		ui.Text(c, title).FontSize(14).FontWeight(500)
		ui.Text(c, description).FontSize(12).TextColor(tk.MutedForeground)
	})
}

// Menu separates Settings, Account and Help, each with a description.
func Menu(c *ui.Context) {
	ui.Row(c).AlignItems(ui.Center).Gap(16).Children(func() {
		menuColumn(c, "Settings", "Manage preferences")
		components.Separator(c, components.SeparatorVertical)
		menuColumn(c, "Account", "Profile & security")
		components.Separator(c, components.SeparatorVertical)
		menuColumn(c, "Help", "Support & docs")
	})
}

// listRow is a term and its muted value spread to the row's edges.
func listRow(c *ui.Context, term, value string) {
	tk := theme.TokensOf(c)
	ui.Row(c).FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
		ui.Text(c, term).FontSize(14)
		ui.Text(c, value).FontSize(14).TextColor(tk.MutedForeground)
	})
}

// List separates three term/value rows with horizontal rules.
func List(c *ui.Context) {
	ui.Column(c).Width(384).Gap(8).Children(func() {
		listRow(c, "Item 1", "Value 1")
		components.Separator(c, components.SeparatorHorizontal)
		listRow(c, "Item 2", "Value 2")
		components.Separator(c, components.SeparatorHorizontal)
		listRow(c, "Item 3", "Value 3")
	})
}

// RTL lays the hero right to left with Arabic subtitle and description.
func RTL(c *ui.Context) {
	tk := theme.TokensOf(c)
	components.DirectionProvider(c, components.DirectionRightToLeft, func() {
		ui.Column(c).Width(384).Gap(16).Children(func() {
			ui.Column(c).Gap(6).FillWidth().Children(func() {
				ui.Text(c, "shadcn/ui").FontSize(14).FontWeight(500).FixedLineHeight(14)
				ui.Text(c, "الأساس لنظام التصميم الخاص بك").FontSize(14).TextColor(tk.MutedForeground)
			})
			components.Separator(c, components.SeparatorHorizontal)
			ui.Text(c, "مجموعة من المكونات المصممة بشكل جميل يمكنك تخصيصها وتوسيعها والبناء عليها.").
				FontSize(14).FillWidth()
		})
	})
}
