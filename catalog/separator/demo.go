package separator

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/theme"
)

// Demo is the docs hero: a title and subtitle, a rule, then a description.
func Demo() {
	tk := theme.TokensOf()
	ui.Column().Style(s.Width(384), s.Gap(16)).Children(func() {
		ui.Column().Style(s.Gap(6), s.Width(s.Fill)).Children(func() {
			ui.Text("shadcn/ui").Style(s.FontSize(14), s.FontWeight(500), s.FixedLineHeight(14))
			ui.Text("The Foundation for your Design System").Style(s.FontSize(14), s.TextColor(tk.MutedForeground))
		})
		components.Separator(components.SeparatorHorizontal)
		ui.Text("A set of beautifully designed components that you can customize, extend, and build on.").
			Style(s.FontSize(14), s.Width(s.Fill))
	})
}

// Vertical separates Blog, Docs and Source in a row.
func Vertical() {
	ui.Row().Style(s.Height(20), s.Align(s.Center), s.Gap(16)).Children(func() {
		ui.Text("Blog").Style(s.FontSize(14))
		components.Separator(components.SeparatorVertical)
		ui.Text("Docs").Style(s.FontSize(14))
		components.Separator(components.SeparatorVertical)
		ui.Text("Source").Style(s.FontSize(14))
	})
}

// menuColumn is a title over a muted description, as the docs' menu items.
func menuColumn(title, description string) {
	tk := theme.TokensOf()
	ui.Column().Style(s.Gap(4)).Children(func() {
		ui.Text(title).Style(s.FontSize(14), s.FontWeight(500))
		ui.Text(description).Style(s.FontSize(12), s.TextColor(tk.MutedForeground))
	})
}

// Menu separates Settings, Account and Help, each with a description.
func Menu() {
	ui.Row().Style(s.Align(s.Center), s.Gap(16)).Children(func() {
		menuColumn("Settings", "Manage preferences")
		components.Separator(components.SeparatorVertical)
		menuColumn("Account", "Profile & security")
		components.Separator(components.SeparatorVertical)
		menuColumn("Help", "Support & docs")
	})
}

// listRow is a term and its muted value spread to the row's edges.
func listRow(term, value string) {
	tk := theme.TokensOf()
	ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween)).Children(func() {
		ui.Text(term).Style(s.FontSize(14))
		ui.Text(value).Style(s.FontSize(14), s.TextColor(tk.MutedForeground))
	})
}

// List separates three term/value rows with horizontal rules.
func List() {
	ui.Column().Style(s.Width(384), s.Gap(8)).Children(func() {
		listRow("Item 1", "Value 1")
		components.Separator(components.SeparatorHorizontal)
		listRow("Item 2", "Value 2")
		components.Separator(components.SeparatorHorizontal)
		listRow("Item 3", "Value 3")
	})
}

// RTL lays the hero right to left with Arabic subtitle and description.
func RTL() {
	tk := theme.TokensOf()
	components.DirectionProvider(components.DirectionRightToLeft, func() {
		ui.Column().Style(s.Width(384), s.Gap(16)).Children(func() {
			ui.Column().Style(s.Gap(6), s.Width(s.Fill)).Children(func() {
				ui.Text("shadcn/ui").Style(s.FontSize(14), s.FontWeight(500), s.FixedLineHeight(14))
				ui.Text("الأساس لنظام التصميم الخاص بك").Style(s.FontSize(14), s.TextColor(tk.MutedForeground))
			})
			components.Separator(components.SeparatorHorizontal)
			ui.Text("مجموعة من المكونات المصممة بشكل جميل يمكنك تخصيصها وتوسيعها والبناء عليها.").
				Style(s.FontSize(14), s.Width(s.Fill))
		})
	})
}
