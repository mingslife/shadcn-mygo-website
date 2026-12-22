package sidebar

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/theme"
)

var (
	collapsed   bool
	playground  = true
	models      bool
	docs        bool
	settings    bool
	page        string
	team        int
	teamOpen    bool
	userOpen    bool
	projectOpen [3]bool
)

var (
	gallery   = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M7 2h10"/><path d="M5 6h14"/><rect width="18" height="12" x="3" y="10" rx="2"/></svg>`))
	terminal  = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m7 11 2-2-2-2"/><path d="M11 13h4"/><rect width="18" height="18" x="3" y="3" rx="2" ry="2"/></svg>`))
	bot       = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 8V4H8"/><rect width="16" height="12" x="4" y="8" rx="2"/><path d="M2 14h2"/><path d="M20 14h2"/><path d="M15 13v2"/><path d="M9 13v2"/></svg>`))
	book      = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 7v14"/><path d="M3 18a1 1 0 0 1-1-1V4a1 1 0 0 1 1-1h5a4 4 0 0 1 4 4 4 4 0 0 1 4-4h5a1 1 0 0 1 1 1v13a1 1 0 0 1-1 1h-6a3 3 0 0 0-3 3 3 3 0 0 0-3-3z"/></svg>`))
	sliders   = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M20 7h-9"/><path d="M14 17H5"/><circle cx="17" cy="17" r="3"/><circle cx="7" cy="7" r="3"/></svg>`))
	upDown    = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m7 15 5 5 5-5"/><path d="m7 9 5-5 5 5"/></svg>`))
	frameIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M22 6H2M22 18H2M6 2v20M18 2v20"/></svg>`))
	pie       = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M21 12a9 9 0 1 1-9-9v9z"/><path d="M15 3.5a9 9 0 0 1 5.5 5.5H15z"/></svg>`))
	mapIcon   = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m3 6 6-3 6 3 6-3v15l-6 3-6-3-6 3zM9 3v15M15 6v15"/></svg>`))
	moreIcon  = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="5" cy="12" r="1"/><circle cx="12" cy="12" r="1"/><circle cx="19" cy="12" r="1"/></svg>`))
)

// Demo is shadcn's sidebar: the app switcher, collapsible menu groups, the
// account button, and a content header whose trigger folds the column.
func Demo(c *ui.Context) {
	tk := theme.TokensOf(c)
	props := components.SidebarProps{Collapsed: &collapsed}
	components.SidebarShortcut(c, props)
	teams := []struct{ name, plan string }{{"Acme Inc", "Enterprise"}, {"Acme Corp.", "Startup"}, {"Evil Corp.", "Free"}}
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
	ui.Column(c).Fill().Children(func() {
		frame := ui.Row(c).FillWidth().Grow(1).Clip().Background(tk.Background)
		frame.Children(func() {
			components.Sidebar(c, props, func() {
				components.SidebarHeader(c, func() {
					row := ui.Row(c).AlignItems(ui.Center).Gap(8).FillWidth().
						Radius(tk.Radius).Cursor(ui.CursorPointer).Role(ui.RoleButton).
						Focusable().Label("Switch team")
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
							ui.Text(c, teams[team].name).SingleLine().FontSize(14).
								FontWeight(600).TextColor(tk.Foreground)
							ui.Text(c, teams[team].plan).SingleLine().FontSize(12).
								TextColor(tk.MutedForeground)
						})
						ui.Icon(c, upDown).FontSize(16).TextColor(tk.Foreground)
					})
					components.DropdownMenu(c, row, &teamOpen, components.DropdownMenuProps{Width: 224}, func() {
						components.DropdownMenuLabel(c, "Teams")
						for i, t := range teams {
							if _, chosen := components.DropdownMenuItem(c, t.name, components.DropdownMenuItemProps{}); chosen {
								team, teamOpen = i, false
								c.Invalidate()
							}
						}
						components.DropdownMenuSeparator(c)
						if _, chosen := components.DropdownMenuItem(c, "Add team", components.DropdownMenuItemProps{}); chosen {
							teamOpen = false
						}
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
					if !collapsed {
						components.SidebarGroup(c, "Projects", func() {
							projects := []struct {
								name string
								icon *ui.SVG
							}{
								{"Design Engineering", frameIcon}, {"Sales & Marketing", pie}, {"Travel", mapIcon},
							}
							for i, project := range projects {
								i, project := i, project
								ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
									item, chosen := components.SidebarItem(c, project.name, components.SidebarItemProps{Icon: project.icon, Active: page == project.name})
									item.Grow(1).MinWidth(0)
									if chosen {
										page = project.name
									}
									action := ui.Row(c).Size(28, 28).Center().Shrink(0).Cursor(ui.CursorPointer).
										Role(ui.RoleButton).Focusable().Label("More " + project.name)
									if action.Hovered() {
										action.Background(tk.Accent).Radius(tk.Radius - 4)
									}
									action.Children(func() { ui.Icon(c, moreIcon).FontSize(16).TextColor(tk.Foreground) })
									components.DropdownMenu(c, action, &projectOpen[i], components.DropdownMenuProps{Width: 192}, func() {
										for _, label := range []string{"View Project", "Share Project", "Delete Project"} {
											if _, chosen := components.DropdownMenuItem(c, label, components.DropdownMenuItemProps{}); chosen {
												page, projectOpen[i] = project.name, false
											}
										}
									})
								})
							}
							components.SidebarItem(c, "More", components.SidebarItemProps{Icon: moreIcon})
						})
					}
				})
				components.SidebarFooter(c, func() {
					row := ui.Row(c).AlignItems(ui.Center).Gap(8).FillWidth().
						Radius(tk.Radius).Cursor(ui.CursorPointer).Role(ui.RoleButton).
						Focusable().Label("Open account menu")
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
							ui.Text(c, "CN").FontSize(11).FontWeight(600).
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
					components.DropdownMenu(c, row, &userOpen, components.DropdownMenuProps{Width: 224, AlignEnd: true}, func() {
						components.DropdownMenuLabel(c, "shadcn  ·  m@example.com")
						components.DropdownMenuSeparator(c)
						for _, label := range []string{"Upgrade to Pro", "Account", "Billing", "Notifications", "Log out"} {
							if _, chosen := components.DropdownMenuItem(c, label, components.DropdownMenuItemProps{}); chosen {
								page, userOpen = label, false
							}
						}
					})
				})
			})
			// The official preview leaves the inset empty except for its trigger.
			ui.Column(c).Grow(1).FillHeight().Children(func() {
				head := ui.Row(c).AlignItems(ui.Center).Gap(8).Height(64).
					PaddingX(16).FillWidth().Shrink(0)
				head.Children(func() {
					components.SidebarTrigger(c, props)
				})
			})
		})
	})
}
