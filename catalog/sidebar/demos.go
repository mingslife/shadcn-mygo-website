package sidebar

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/theme"
)

var (
	collapsed  bool
	playground = true
	models     bool
	docs       bool
	settings   bool
	page       string
)

var (
	gallery  = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M7 2h10"/><path d="M5 6h14"/><rect width="18" height="12" x="3" y="10" rx="2"/></svg>`))
	terminal = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m7 11 2-2-2-2"/><path d="M11 13h4"/><rect width="18" height="18" x="3" y="3" rx="2" ry="2"/></svg>`))
	bot      = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 8V4H8"/><rect width="16" height="12" x="4" y="8" rx="2"/><path d="M2 14h2"/><path d="M20 14h2"/><path d="M15 13v2"/><path d="M9 13v2"/></svg>`))
	book     = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 7v14"/><path d="M3 18a1 1 0 0 1-1-1V4a1 1 0 0 1 1-1h5a4 4 0 0 1 4 4 4 4 0 0 1 4-4h5a1 1 0 0 1 1 1v13a1 1 0 0 1-1 1h-6a3 3 0 0 0-3 3 3 3 0 0 0-3-3z"/></svg>`))
	sliders  = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M20 7h-9"/><path d="M14 17H5"/><circle cx="17" cy="17" r="3"/><circle cx="7" cy="7" r="3"/></svg>`))
	upDown   = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m7 15 5 5 5-5"/><path d="m7 9 5-5 5 5"/></svg>`))
	crumbSep = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m9 18 6-6-6-6"/></svg>`))
)

// Demo is shadcn's sidebar: the app switcher, collapsible menu groups, the
// account button, and a content header whose trigger folds the column.
func Demo(c *ui.Context) {
	tk := theme.TokensOf(c)
	props := components.SidebarProps{Collapsed: &collapsed}
	menu := func(label string, icon *ui.SVG, open *bool, subs []string) {
		components.SidebarItem(c, label, components.SidebarItemProps{Icon: icon, Collapsed: &collapsed, Expanded: open})
		if *open && !collapsed {
			components.SidebarSub(c, func() {
				for _, s := range subs {
					s := s
					if _, chosen := components.SidebarSubItem(c, s, page == s); chosen {
						page = s
					}
				}
			})
		}
	}
	ui.Column(c).Fill().Padding(16).Children(func() {
		frame := ui.Row(c).FillWidth().Grow(1).Radius(tk.Radius+2).Clip().
			Border(1, tk.Border).Background(tk.Background)
		frame.Children(func() {
			components.Sidebar(c, props, func() {
				components.SidebarHeader(c, func() {
					row := ui.Row(c).AlignItems(ui.Center).Gap(8).FillWidth().
						Radius(tk.Radius).Cursor(ui.CursorPointer)
					if !collapsed {
						row.Padding(4)
						if row.Hovered() {
							row.Background(tk.Muted)
						}
					} else {
						row.Justify(ui.Center)
					}
					row.Children(func() {
						logo := ui.Row(c).Size(32, 32).Center().Radius(8).
							Background(tk.Foreground).Shrink(0)
						logo.Children(func() {
							ui.Icon(c, gallery).FontSize(16).TextColor(tk.Sidebar)
						})
						if collapsed {
							return
						}
						ui.Column(c).Gap(0).Grow(1).Children(func() {
							ui.Text(c, "Acme Inc").SingleLine().FontSize(14).
								FontWeight(600).TextColor(tk.Foreground)
							ui.Text(c, "Enterprise").SingleLine().FontSize(12).
								TextColor(tk.MutedForeground)
						})
						ui.Icon(c, upDown).FontSize(16).TextColor(tk.Foreground)
					})
				})
				components.SidebarContent(c, func() {
					components.SidebarGroup(c, "Platform", func() {
						menu("Playground", terminal, &playground,
							[]string{"History", "Starred", "Settings"})
						menu("Models", bot, &models,
							[]string{"Genesis", "Explorer", "Quantum"})
						menu("Documentation", book, &docs,
							[]string{"Introduction", "Get Started", "Tutorials", "Changelog"})
						menu("Settings", sliders, &settings,
							[]string{"General", "Team", "Billing", "Limits"})
					}, &collapsed)
				})
				components.SidebarFooter(c, func() {
					row := ui.Row(c).AlignItems(ui.Center).Gap(8).FillWidth().
						Radius(tk.Radius).Cursor(ui.CursorPointer)
					if !collapsed {
						row.Padding(4)
						if row.Hovered() {
							row.Background(tk.Muted)
						}
					} else {
						row.Justify(ui.Center)
					}
					row.Children(func() {
						avatar := ui.Row(c).Size(32, 32).Center().Radius(8).
							Background(tk.Muted).Shrink(0)
						avatar.Children(func() {
							ui.Text(c, "SH").FontSize(11).FontWeight(600).
								TextColor(tk.MutedForeground)
						})
						if collapsed {
							return
						}
						ui.Column(c).Gap(0).Grow(1).Children(func() {
							ui.Text(c, "shadcn").SingleLine().FontSize(14).
								FontWeight(600).TextColor(tk.Foreground)
							ui.Text(c, "m@example.com").SingleLine().FontSize(12).
								TextColor(tk.MutedForeground)
						})
						ui.Icon(c, upDown).FontSize(16).TextColor(tk.Foreground)
					})
				})
			})
			// The content beside the sidebar: a header with the fold trigger
			// and a breadcrumb, over placeholder blocks.
			ui.Column(c).Grow(1).FillHeight().Children(func() {
				head := ui.Row(c).AlignItems(ui.Center).Gap(8).Height(48).
					PaddingX(16).FillWidth().Shrink(0)
				head.Children(func() {
					components.SidebarTrigger(c, props)
					ui.Box(c).Width(1).Height(16).Background(tk.Border)
					ui.Row(c).AlignItems(ui.Center).Gap(8).Children(func() {
						ui.Text(c, "Building Your Application").SingleLine().
							FontSize(14).TextColor(tk.MutedForeground)
						ui.Icon(c, crumbSep).FontSize(14).TextColor(tk.MutedForeground)
						ui.Text(c, "Data Fetching").SingleLine().FontSize(14).
							TextColor(tk.Foreground)
					})
				})
				ui.Column(c).Grow(1).FillWidth().Padding(16).PaddingTop(0).Gap(16).
					Children(func() {
						ui.Box(c).FillWidth().Grow(1).Radius(tk.Radius + 2).
							Background(tk.Muted.Alpha(0.5))
						ui.Box(c).FillWidth().Grow(1).Radius(tk.Radius + 2).
							Background(tk.Muted.Alpha(0.5))
					})
			})
		})
	})
}
