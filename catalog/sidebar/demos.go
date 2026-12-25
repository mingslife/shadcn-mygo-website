package sidebar

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo-website/catalog/internal/chattheme"
	"github.com/mingslife/shadcn-mygo/components"
	sheetui "github.com/mingslife/shadcn-mygo/components/sheet"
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
	mobileOpen  = ui.NewSignal(false)
	mobileFold  = ui.NewSignal(false)
)

var (
	gallery     = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M7 2h10"/><path d="M5 6h14"/><rect width="18" height="12" x="3" y="10" rx="2"/></svg>`))
	terminal    = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m7 11 2-2-2-2"/><path d="M11 13h4"/><rect width="18" height="18" x="3" y="3" rx="2" ry="2"/></svg>`))
	bot         = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 8V4H8"/><rect width="16" height="12" x="4" y="8" rx="2"/><path d="M2 14h2"/><path d="M20 14h2"/><path d="M15 13v2"/><path d="M9 13v2"/></svg>`))
	book        = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 7v14"/><path d="M3 18a1 1 0 0 1-1-1V4a1 1 0 0 1 1-1h5a4 4 0 0 1 4 4 4 4 0 0 1 4-4h5a1 1 0 0 1 1 1v13a1 1 0 0 1-1 1h-6a3 3 0 0 0-3 3 3 3 0 0 0-3-3z"/></svg>`))
	sliders     = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M20 7h-9"/><path d="M14 17H5"/><circle cx="17" cy="17" r="3"/><circle cx="7" cy="7" r="3"/></svg>`))
	upDown      = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m7 15 5 5 5-5"/><path d="m7 9 5-5 5 5"/></svg>`))
	frameIcon   = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M22 6H2M22 18H2M6 2v20M18 2v20"/></svg>`))
	pie         = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M21 12a9 9 0 1 1-9-9v9z"/><path d="M15 3.5a9 9 0 0 1 5.5 5.5H15z"/></svg>`))
	mapIcon     = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m3 6 6-3 6 3 6-3v15l-6 3-6-3-6 3zM9 3v15M15 6v15"/></svg>`))
	moreIcon    = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="5" cy="12" r="1"/><circle cx="12" cy="12" r="1"/><circle cx="19" cy="12" r="1"/></svg>`))
	audioIcon   = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M2 10v4m4-8v12m4-16v20m4-14v8m4-12v16m4-10v4"/></svg>`))
	commandIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M18 8a3 3 0 1 0-3-3v14a3 3 0 1 0 3-3H5a3 3 0 1 0 3 3V5a3 3 0 1 0-3 3z"/></svg>`))
	folderIcon  = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M20 20H4a2 2 0 0 1-2-2V6a2 2 0 0 1 2-2h4l2 3h10a2 2 0 0 1 2 2v9a2 2 0 0 1-2 2z"/></svg>`))
	forwardIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m15 17 5-5-5-5"/><path d="M4 18v-2a4 4 0 0 1 4-4h12"/></svg>`))
	trashIcon   = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M3 6h18M8 6V4h8v2m3 0-1 14H6L5 6m5 4v6m4-6v6"/></svg>`))
	sparkIcon   = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m12 3 1.8 5.2L19 10l-5.2 1.8L12 17l-1.8-5.2L5 10l5.2-1.8L12 3zM5 17v4m-2-2h4m12-4v4m-2-2h4"/></svg>`))
	badgeIcon   = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m9 12 2 2 4-4"/><path d="m12 2 2.4 1.4 2.8.2 1.2 2.5 2 2-.4 2.8.4 2.8-2 2-1.2 2.5-2.8.2L12 20l-2.4-1.4-2.8-.2-1.2-2.5-2-2 .4-2.8-.4-2.8 2-2 1.2-2.5 2.8-.2L12 2z"/></svg>`))
	cardIcon    = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect x="2" y="5" width="20" height="14" rx="2"/><path d="M2 10h20"/></svg>`))
	bellIcon    = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M18 8a6 6 0 0 0-12 0c0 7-3 7-3 9h18c0-2-3-2-3-9M10 21h4"/></svg>`))
	logoutIcon  = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M10 17v2H4V5h6v2m5 10 5-5-5-5M8 12h12"/></svg>`))
	plusIcon    = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 5v14M5 12h14"/></svg>`))
)

// Demo is shadcn's sidebar: the app switcher, collapsible menu groups, the
// account button, and a content header whose trigger folds the column.
func Demo() {
	tk := theme.TokensOf()
	ui.Shortcut(ui.Cmd, ui.KeyB, func() {
		if ui.Current().Size().Get().Width < 480 {
			mobileOpen.Set(!mobileOpen.Peek())
		} else {
			collapsed.Set(!collapsed.Peek())
		}
	})
	ui.Dynamic(func() {
		// The canvas is narrower than the browser window in the docs layout.
		mobile := ui.Current().Size().Get().Width < 480
		fold := collapsed
		width := float32(256)
		if mobile {
			fold = mobileFold
			width = 288
		}
		props := components.SidebarProps{Collapsed: fold, Width: width}
		teams := []struct {
			name, plan string
			icon       *ui.SVG
		}{{"Acme Inc", "Enterprise", gallery}, {"Acme Corp.", "Startup", audioIcon}, {"Evil Corp.", "Free", commandIcon}}
		menu := func(label string, icon *ui.SVG, open *ui.Signal[bool], subs []string) {
			components.SidebarItem(label, components.SidebarItemProps{Icon: icon, Collapsed: fold, Expanded: open})
			ui.Show(func() bool { return open.Get() && !fold.Get() }, func() {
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
				sidebarContent := func() {
					components.Sidebar(props, func() {
						ui.Dynamic(func() {
							folded := fold.Get()
							components.SidebarHeader(func() {
								row := ui.Row().Style(style.Align(style.Center), style.Gap(8), style.Width(style.Fill), style.Radius(tk.Radius),
									style.Cursor(style.CursorPointer), style.Hover(style.Background(tk.Muted))).Role(ui.RoleButton).
									Focusable().Label("Switch team")
								if folded {
									row.Style(style.Height(32), style.Justify(style.Center))
								} else {
									row.Style(style.Height(48), style.Padding(8))
								}
								row.Children(func() {
									logo := ui.Row().Style(style.Width(32), style.Height(32), style.Align(style.Center), style.Justify(style.Center), style.Radius(8), style.Background(tk.Foreground), style.NoShrink(true))
									logo.Children(func() {
										ui.Icon(teams[team.Get()].icon).Style(style.FontSize(16), style.TextColor(tk.Sidebar))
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
								sidebarMenu(row, teamOpen, 224, mobile, false, func() {
									components.DropdownMenuLabel("Teams")
									for i, t := range teams {
										i := i
										components.DropdownMenuItem(t.name, components.DropdownMenuItemProps{Icon: t.icon, Shortcut: []string{"⌘1", "⌘2", "⌘3"}[i]}).OnClick(func() {
											team.Set(i)
											teamOpen.Set(false)
										})
									}
									components.DropdownMenuSeparator()
									components.DropdownMenuItem("Add team", components.DropdownMenuItemProps{Icon: plusIcon}).OnClick(func() {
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
								}, fold)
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
											ui.Row().Style(style.Width(style.Fill), style.Align(style.Center)).Group().Children(func() {
												components.SidebarItem(project.name, components.SidebarItemProps{Icon: project.icon, Active: page.Get() == project.name}).OnClick(func() {
													page.Set(project.name)
												}).Style(style.Grow(1)).Style(style.MinWidth(0))
												action := ui.Row().Style(style.Width(28), style.Height(28), style.Align(style.Center), style.Justify(style.Center),
													style.NoShrink(true), style.Cursor(style.CursorPointer), style.Hover(style.Background(tk.Accent)), style.Radius(tk.Radius-4)).
													Role(ui.RoleButton).Focusable().Label("More " + project.name)
												projectActionVisibility(action, projectOpen[i], mobile)
												action.Children(func() {
													ui.Icon(moreIcon).Style(style.FontSize(16), style.TextColor(tk.Foreground))
												})
												sidebarMenu(action, projectOpen[i], 192, mobile, true, func() {
													for itemIndex, label := range []string{"View Project", "Share Project", "Delete Project"} {
														if itemIndex == 2 {
															components.DropdownMenuSeparator()
														}
														components.DropdownMenuItem(label, components.DropdownMenuItemProps{Icon: []*ui.SVG{folderIcon, forwardIcon, trashIcon}[itemIndex]}).OnClick(func() {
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
									row.Style(style.Height(32), style.Justify(style.Center))
								} else {
									row.Style(style.Height(48), style.Padding(8))
								}
								row.Children(func() {
									ui.Box().Style(style.Width(32), style.Height(32), style.Radius(8), style.Overflow(style.Clip), style.NoShrink(true)).Children(func() {
										ui.Image(func() ui.ImageSource { return chattheme.ShadcnPortrait() }).Fit(ui.Cover).Style(style.Width(32), style.Height(32))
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
								sidebarMenu(row, userOpen, 224, mobile, true, func() {
									components.DropdownMenuLabel("shadcn  ·  m@example.com")
									components.DropdownMenuSeparator()
									for i, label := range []string{"Upgrade to Pro", "Account", "Billing", "Notifications", "Log out"} {
										if i == 1 || i == 4 {
											components.DropdownMenuSeparator()
										}
										label := label
										components.DropdownMenuItem(label, components.DropdownMenuItemProps{Icon: []*ui.SVG{sparkIcon, badgeIcon, cardIcon, bellIcon, logoutIcon}[i]}).OnClick(func() {
											page.Set(label)
											userOpen.Set(false)
										})
									}
								})
							})
						})
					})
				}
				if mobile {
					sheetui.SlideUnpadded(mobileOpen, components.SheetProps{Side: components.SheetLeft, Size: 288, Title: "Sidebar", HideClose: true}, sidebarContent)
				} else {
					sidebarContent()
				}
				// The official preview leaves the inset empty except for its trigger.
				ui.Column().Style(style.Grow(1), style.Height(style.Fill)).Children(func() {
					head := ui.Row().Style(style.Align(style.Center), style.Gap(8), style.Height(64), style.Padding(0, 16, 0, 16), style.Width(style.Fill), style.NoShrink(true))
					head.Children(func() {
						trigger := components.SidebarTrigger(props)
						if mobile {
							trigger.OnClick(func() { mobileOpen.Set(!mobileOpen.Peek()) })
						}
					})
				})
			})
		})
	})
}

func projectActionVisibility(action ui.Element, open *ui.Signal[bool], mobile bool) {
	if !mobile {
		action.Style(style.Opacity(func() float32 {
			if open.Get() {
				return 1
			}
			return 0
		}), style.GroupHover(style.Opacity(1)), style.FocusVisible(style.Opacity(1)))
	}
}

func sidebarMenu(trigger ui.Element, open *ui.Signal[bool], width float32, mobile, alignEnd bool, content func()) {
	tk := theme.TokensOf()
	trigger.OnClick(func() { open.Set(!open.Peek()) })
	placement := ui.Placement{Side: ui.SideRight, Align: style.Start, Offset: 4}
	if mobile {
		placement.Side = ui.SideBottom
	}
	if alignEnd {
		placement.Align = style.End
	}
	size := ui.Current().Size()
	ui.PopoverBase(trigger, open, func(panel ui.Element) {
		panel.Role(ui.RoleMenu).Style(
			style.Width(width), style.Padding(4), style.Radius(tk.Radius),
			style.Background(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Popover })),
			style.Shadow(style.BoxShadow{Spread: 1, Color: theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Foreground.Alpha(0.1) })},
				style.BoxShadow{Y: 4, Blur: 6, Color: style.RGBA(0, 0, 0, 0.1)}),
		).Children(func() {
			ui.ScrollView().Style(style.Width(style.Fill), style.MaxHeight(func() style.Length {
				return style.Px(max(24, size.Get().Height-16))
			})).Scrollbars(false).Children(content)
		})
	}, placement)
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
	mobileOpen.Set(false)
	mobileFold.Set(false)
	for _, p := range projectOpen {
		p.Set(false)
	}
}
