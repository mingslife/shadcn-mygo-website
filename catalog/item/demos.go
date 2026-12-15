package item

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/theme"
)

var (
	shield = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M20 13c0 5-3.5 7.5-7.66 8.95a1 1 0 0 1-.67-.01C7.5 20.5 4 18 4 13V6a1 1 0 0 1 1-1c2 0 4.5-1.2 6.24-2.72a1.17 1.17 0 0 1 1.52 0C14.51 3.81 17 5 19 5a1 1 0 0 1 1 1z"/></svg>`))
	user   = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M19 21v-2a4 4 0 0 0-4-4H9a4 4 0 0 0-4 4v2"/><circle cx="12" cy="7" r="4"/></svg>`))
)

// Demo is a row item: media, text, and an action at the end.
func Demo(c *ui.Context) {
	tk := theme.TokensOf(c)
	ui.Column(c).Width(420).Children(func() {
		components.Item(c, components.ItemProps{Variant: components.ItemOutline, Group: components.ItemRow, Title: "Two-factor authentication"}, func() {
			components.ItemMedia(c, func() {
				box := ui.Row(c).Size(32, 32).Center().Radius(6).
					Background(theme.Over(tk.Background, tk.Muted.Alpha(0.6)))
				box.Children(func() {
					ui.Icon(c, shield).FontSize(16).TextColor(tk.Foreground)
				})
			})
			components.ItemContent(c, func() {
				components.ItemTitle(c, "Two-factor authentication")
				components.ItemDescription(c, "Add a second step to your sign-in.")
			})
			components.ItemActions(c, func() {
				components.Button(c, "Enable", components.ButtonProps{Size: components.ButtonSizeSM, Variant: components.ButtonOutline})
			})
		})
	})
}

// Column is a card-like item with a header, a rule and a footer.
func Column(c *ui.Context) {
	tk := theme.TokensOf(c)
	ui.Column(c).Width(320).Children(func() {
		components.Item(c, components.ItemProps{Variant: components.ItemOutline, Group: components.ItemColumn}, func() {
			components.ItemHeader(c, func() {
				components.ItemMedia(c, func() {
					avatar := ui.Row(c).Size(32, 32).Center().Radius(99).
						Background(tk.Muted)
					avatar.Children(func() {
						ui.Text(c, "PD").FontSize(12).FontWeight(500).
							TextColor(tk.MutedForeground)
					})
				})
				components.ItemContent(c, func() {
					components.ItemTitle(c, "Pedro Duarte")
					components.ItemDescription(c, "@peduarte")
				})
			})
			components.ItemSeparator(c)
			components.ItemFooter(c, func() {
				ui.Row(c).Gap(4).Children(func() {
					components.Button(c, "Follow", components.ButtonProps{Size: components.ButtonSizeSM})
					components.Button(c, "Message", components.ButtonProps{Size: components.ButtonSizeSM, Variant: components.ButtonOutline})
				})
			})
		})
	})
}

// Muted fills the box, for items on a card.
func Muted(c *ui.Context) {
	tk := theme.TokensOf(c)
	ui.Column(c).Width(400).Gap(8).Children(func() {
		for _, title := range []string{"Profile", "Notifications"} {
			title := title
			components.Item(c, components.ItemProps{Variant: components.ItemMuted, Group: components.ItemRow}, func() {
				components.ItemMedia(c, func() {
					ui.Icon(c, user).FontSize(16).TextColor(tk.MutedForeground)
				})
				components.ItemContent(c, func() { components.ItemTitle(c, title) })
				components.ItemActions(c, func() {
					components.Button(c, "Open", components.ButtonProps{
						Size: components.ButtonSizeXS, Variant: components.ButtonGhost,
					})
				})
			})
		}
	})
}
