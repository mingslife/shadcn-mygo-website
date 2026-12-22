package sidebar

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/theme"
)

var (
	collapsed   = ui.NewSignal(false)
	playground  = ui.NewSignal(true)
	models      = ui.NewSignal(false)
	docs        = ui.NewSignal(false)
	settings    = ui.NewSignal(false)
	page        = ui.NewSignal("")
	team        = ui.NewSignal(0)
	teamOpen    = ui.NewSignal(false)
	userOpen    = ui.NewSignal(false)
	projectOpen = [3]*ui.Signal[bool]{ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)}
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
func Demo() {
	tk := theme.TokensOf()
	props := components.SidebarProps{Collapsed: collapsed}
	components.SidebarShortcut(props)
	teams := []struct{ name, plan string }{{"Acme Inc", "Enterprise"}, {"Acme Corp.", "Startup"}, {"Evil Corp.", "Free"}}
	menu := func(label string, icon *ui.SVG, open *ui.Signal[bool], subs []string) {
		components.SidebarItem(label, components.SidebarItemProps{Icon: icon, Collapsed: collapsed, Expanded: open})
		ui.Show(func() bool { return open.Get() && !collapsed.Get() }, func() {
			components.SidebarSub(func() {
				for _, s := range subs {
					components.SidebarSubItem(s, page.Get() == s).OnClick(func() {
						page.Set(s)
					})
				}
			})
		})
	}
	ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
		frame := ui.Row().Style(style.Width(style.Fill), style.Grow(1), style.Overflow(style.Clip), style.Background(tk.Background))
		frame.Children(func() {
			components.Sidebar(props, func() {
				ui.Dynamic(func() {
					folded := collapsed.Get()
					components.SidebarHeader(func() {
						row := ui.Row().Style(style.Align(style.Center), style.Gap(8), style.Width(style.Fill), style.Radius(tk.Radius),
							style.Cursor(style.CursorPointer), style.Hover(style.Background(tk.Muted))).Role(ui.RoleButton).
							Focusable().Label("Switch team")
						if folded {
							row.Style(style.Justify(style.Center))
						} else {
							row.Style(style.Padding(4))
						}
						row.Children(func() {
							logo := ui.Row().Style(style.Width(32), style.Height(32), style.Align(style.Center), style.Justify(style.Center), style.Radius(8), style.Background(tk.Foreground), style.NoShrink(true))
							logo.Children(func() {
								ui.Icon(gallery).Style(style.FontSize(16), style.TextColor(tk.Sidebar))
							})
							if folded {
								return
							}
							ui.Column().Style(style.Gap(0), style.Grow(1)).Children(func() {
								ui.Text(teams[team.Get()].name).Style(style.SingleLine(true), style.FontSize(14), style.FontWeight(600), style.TextColor(tk.Foreground))
								ui.Text(teams[team.Get()].plan).Style(style.SingleLine(true), style.FontSize(12), style.TextColor(tk.MutedForeground))
							})
							ui.Icon(upDown).Style(style.FontSize(16), style.TextColor(tk.Foreground))
						})
						components.DropdownMenu(row, teamOpen, components.DropdownMenuProps{Width: 224}, func() {
							components.DropdownMenuLabel("Teams")
							for i, t := range teams {
								i := i
								components.DropdownMenuItem(t.name, components.DropdownMenuItemProps{}).OnClick(func() {
									team.Set(i)
									teamOpen.Set(false)
								})
							}
							components.DropdownMenuSeparator()
							components.DropdownMenuItem("Add team", components.DropdownMenuItemProps{}).OnClick(func() {
								teamOpen.Set(false)
							})
						})
					})
					components.SidebarContent(func() {
						components.SidebarGroup("Platform", func() {
							menu("Playground", terminal, playground,
								[]string{"History", "Starred", "Settings"})
							menu("Models", bot, models,
								[]string{"Genesis", "Explorer", "Quantum"})
							menu("Documentation", book, docs,
								[]string{"Introduction", "Get Started", "Tutorials", "Changelog"})
							menu("Settings", sliders, settings,
								[]string{"General", "Team", "Billing", "Limits"})
						}, collapsed)
						if !folded {
							components.SidebarGroup("Projects", func() {
								projects := []struct {
									name string
									icon *ui.SVG
								}{
									{"Design Engineering", frameIcon}, {"Sales & Marketing", pie}, {"Travel", mapIcon},
								}
								for i, project := range projects {
									i, project := i, project
									ui.Row().Style(style.Width(style.Fill), style.Align(style.Center)).Children(func() {
										components.SidebarItem(project.name, components.SidebarItemProps{Icon: project.icon, Active: page.Get() == project.name}).OnClick(func() {
											page.Set(project.name)
										}).Style(style.Grow(1)).Style(style.MinWidth(0))
										action := ui.Row().Style(style.Width(28), style.Height(28), style.Align(style.Center), style.Justify(style.Center),
											style.NoShrink(true), style.Cursor(style.CursorPointer), style.Hover(style.Background(tk.Accent)), style.Radius(tk.Radius-4)).
											Role(ui.RoleButton).Focusable().Label("More " + project.name)
										action.Children(func() {
											ui.Icon(moreIcon).Style(style.FontSize(16), style.TextColor(tk.Foreground))
										})
										components.DropdownMenu(action, projectOpen[i], components.DropdownMenuProps{Width: 192}, func() {
											for _, label := range []string{"View Project", "Share Project", "Delete Project"} {
												components.DropdownMenuItem(label, components.DropdownMenuItemProps{}).OnClick(func() {
													page.Set(project.name)
													projectOpen[i].Set(false)
												})
											}
										})
									})
								}
								components.SidebarItem("More", components.SidebarItemProps{Icon: moreIcon})
							})
						}
					})
					components.SidebarFooter(func() {
						row := ui.Row().Style(style.Align(style.Center), style.Gap(8), style.Width(style.Fill), style.Radius(tk.Radius),
							style.Cursor(style.CursorPointer), style.Hover(style.Background(tk.Muted))).Role(ui.RoleButton).
							Focusable().Label("Open account menu")
						if folded {
							row.Style(style.Justify(style.Center))
						} else {
							row.Style(style.Padding(4))
						}
						row.Children(func() {
							avatar := ui.Row().Style(style.Width(32), style.Height(32), style.Align(style.Center), style.Justify(style.Center), style.Radius(8), style.Background(tk.Muted), style.NoShrink(true))
							avatar.Children(func() {
								ui.Text("CN").Style(style.FontSize(11), style.FontWeight(600), style.TextColor(tk.MutedForeground))
							})
							if folded {
								return
							}
							ui.Column().Style(style.Gap(0), style.Grow(1)).Children(func() {
								ui.Text("shadcn").Style(style.SingleLine(true), style.FontSize(14), style.FontWeight(600), style.TextColor(tk.Foreground))
								ui.Text("m@example.com").Style(style.SingleLine(true), style.FontSize(12), style.TextColor(tk.MutedForeground))
							})
							ui.Icon(upDown).Style(style.FontSize(16), style.TextColor(tk.Foreground))
						})
						components.DropdownMenu(row, userOpen, components.DropdownMenuProps{Width: 224, AlignEnd: true}, func() {
							components.DropdownMenuLabel("shadcn  ·  m@example.com")
							components.DropdownMenuSeparator()
							for _, label := range []string{"Upgrade to Pro", "Account", "Billing", "Notifications", "Log out"} {
								label := label
								components.DropdownMenuItem(label, components.DropdownMenuItemProps{}).OnClick(func() {
									page.Set(label)
									userOpen.Set(false)
								})
							}
						})
					})
				})
			})
			// The official preview leaves the inset empty except for its trigger.
			ui.Column().Style(style.Grow(1), style.Height(style.Fill)).Children(func() {
				head := ui.Row().Style(style.Align(style.Center), style.Gap(8), style.Height(64), style.Padding(0, 16, 0, 16), style.Width(style.Fill), style.NoShrink(true))
				head.Children(func() {
					components.SidebarTrigger(props)
				})
			})
		})
	})
}

// resetDemo restores the sidebar demo's signals for a fresh test.
func resetDemo() {
	collapsed.Set(false)
	playground.Set(true)
	models.Set(false)
	docs.Set(false)
	settings.Set(false)
	page.Set("")
	team.Set(0)
	teamOpen.Set(false)
	userOpen.Set(false)
	for _, p := range projectOpen {
		p.Set(false)
	}
}
