package sidebar

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo-website/catalog/internal/chattheme"
	"github.com/mingslife/shadcn-mygo/components"
	sheetui "github.com/mingslife/shadcn-mygo/components/sheet"
	"github.com/mingslife/shadcn-mygo/theme"
)

type rtlTranslations struct {
	teamName, teamPlan, platform, projects                        string
	playground, history, starred, settings                        string
	models, genesis, explorer, quantum                            string
	documentation, introduction, getStarted, tutorials, changelog string
	general, team, billing, limits                                string
	design, sales, travel, more, view, share, delete              string
	upgrade, account, notifications, logout                       string
}

var rtlLanguages = []string{"English", "Arabic (العربية)", "Hebrew (עברית)"}

var rtlCopy = []rtlTranslations{
	{
		"Acme Inc", "Enterprise", "Platform", "Projects",
		"Playground", "History", "Starred", "Settings",
		"Models", "Genesis", "Explorer", "Quantum",
		"Documentation", "Introduction", "Get Started", "Tutorials", "Changelog",
		"General", "Team", "Billing", "Limits",
		"Design Engineering", "Sales & Marketing", "Travel", "More", "View Project", "Share Project", "Delete Project",
		"Upgrade to Pro", "Account", "Notifications", "Log out",
	},
	{
		"شركة أكمي", "المؤسسة", "المنصة", "المشاريع",
		"ملعب", "السجل", "المميز", "الإعدادات",
		"النماذج", "جينيسيس", "إكسبلورر", "كوانتوم",
		"التوثيق", "مقدمة", "ابدأ", "الدروس", "سجل التغييرات",
		"عام", "الفريق", "الفوترة", "الحدود",
		"هندسة التصميم", "المبيعات والتسويق", "السفر", "المزيد", "عرض المشروع", "مشاركة المشروع", "حذف المشروع",
		"ترقية إلى Pro", "الحساب", "الإشعارات", "تسجيل الخروج",
	},
	{
		"אקמי בע״מ", "ארגוני", "פלטפורמה", "פרויקטים",
		"מגרש משחקים", "היסטוריה", "מועדפים", "הגדרות",
		"מודלים", "ג'נסיס", "אקספלורר", "קוונטום",
		"תיעוד", "מבוא", "התחל", "מדריכים", "יומן שינויים",
		"כללי", "צוות", "חיוב", "מגבלות",
		"הנדסת עיצוב", "מכירות ושיווק", "נסיעות", "עוד", "הצג פרויקט", "שתף פרויקט", "מחק פרויקט",
		"שדרג ל-Pro", "חשבון", "התראות", "התנתק",
	},
}

type rtlState struct {
	language    *ui.Signal[string]
	collapsed   *ui.Signal[bool]
	mobileOpen  *ui.Signal[bool]
	mobileFold  *ui.Signal[bool]
	expanded    [4]*ui.Signal[bool]
	projectOpen [3]*ui.Signal[bool]
	userOpen    *ui.Signal[bool]
	selected    *ui.Signal[string]
}

func newRTLState() *rtlState {
	return &rtlState{
		language:    ui.NewSignal(rtlLanguages[1]),
		collapsed:   ui.NewSignal(false),
		mobileOpen:  ui.NewSignal(false),
		mobileFold:  ui.NewSignal(false),
		expanded:    [4]*ui.Signal[bool]{ui.NewSignal(true), ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)},
		projectOpen: [3]*ui.Signal[bool]{ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)},
		userOpen:    ui.NewSignal(false),
		selected:    ui.NewSignal(""),
	}
}

// RTL reproduces the separate sidebar RTL example. The language selector is
// outside the direction-scoped layout so its options remain legible.
func RTL() {
	root := ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill))
	st := newRTLState()
	size := ui.Current().Size()
	ui.Shortcut(ui.Cmd, ui.KeyB, func() {
		if size.Get().Width < 480 {
			st.mobileOpen.Set(!st.mobileOpen.Peek())
		} else {
			st.collapsed.Set(!st.collapsed.Peek())
		}
	})
	root.Children(func() {
		ui.Row().Direction(ui.LeftToRight).Style(style.Height(64), style.NoShrink(true), style.Width(style.Fill), style.Padding(0, 16, 0, 16),
			style.Align(style.Center), style.BorderColor(func() style.Color { return theme.TokensOf().Border }), style.BorderWidth(0, 0, 1, 0)).
			Children(func() {
				components.Select(st.language, components.SelectProps{
					Options: rtlLanguages, Width: 180, Title: "Language",
				})
			})
		ui.Dynamic(func() {
			lang := st.language.Get()
			index := 0
			for i, l := range rtlLanguages {
				if l == lang {
					index = i
					break
				}
			}
			dir, side := ui.LeftToRight, "left"
			if index != 0 {
				dir, side = ui.RightToLeft, "right"
			}
			t := rtlCopy[index]
			mobile := size.Get().Width < 480
			fold := st.collapsed
			width := float32(240)
			if mobile {
				fold = st.mobileFold
				width = 288
			}
			props := components.SidebarProps{Collapsed: fold, Side: side, Width: width}
			tk := theme.TokensOf()
			ui.Row().Direction(dir).Style(style.Width(style.Fill), style.Grow(1), style.MinHeight(0), style.Background(tk.Background)).
				Children(func() {
					// A nested Dynamic keeps the direction read out of the language one.
					ui.Dynamic(func() {
						sidebarContent := func() {
							collapsed := fold.Get()
							sidebar := components.Sidebar(props, func() {
								components.SidebarHeader(func() {
									row := ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Gap(8), style.Hover(style.Background(tk.Muted)))
									if collapsed {
										row.Style(style.Justify(style.Center))
									} else {
										row.Style(style.Padding(4))
									}
									row.Children(func() {
										ui.Row().Style(style.Width(32), style.Height(32), style.Align(style.Center), style.Justify(style.Center), style.NoShrink(true), style.Radius(8), style.Background(tk.Foreground)).Role(ui.RoleImage).Label("Brand").
											Children(func() {
												ui.Icon(gallery).Style(style.FontSize(16), style.TextColor(tk.Sidebar))
											})
										if !collapsed {
											ui.Column().Style(style.Grow(1)).Children(func() {
												ui.Text(t.teamName).Style(style.FontSize(14), style.FontWeight(600), style.SingleLine(true), style.TextColor(tk.Foreground))
												ui.Text(t.teamPlan).Style(style.FontSize(12), style.SingleLine(true), style.TextColor(tk.MutedForeground))
											})
										}
									})
								})
								components.SidebarContent(func() { rtlNavigation(st, t, fold, mobile) })
								components.SidebarFooter(func() { rtlAccount(st, t, fold, mobile) })
							})
							if !mobile {
								sidebar.Style(style.Radius(tk.Radius)).Style(style.BorderWidth(1), style.BorderColor(tk.Border))
							}
						}
						if mobile {
							sheetSide := components.SheetLeft
							if index != 0 {
								sheetSide = components.SheetRight
							}
							sheetui.SlideUnpadded(st.mobileOpen, components.SheetProps{Side: sheetSide, Size: 288, Title: "Sidebar", HideClose: true}, func() {
								ui.Row().Direction(dir).Style(style.Width(style.Fill), style.Height(style.Fill)).Children(sidebarContent)
							})
						} else {
							ui.Column().Style(style.Padding(8), style.Height(style.Fill), style.NoShrink(true)).Children(sidebarContent)
						}
						ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Height(style.Fill)).Children(func() {
							ui.Row().Style(style.Height(64), style.Width(style.Fill), style.Align(style.Center), style.Padding(0, 16, 0, 16)).
								Children(func() {
									trigger := components.SidebarTrigger(props)
									if mobile {
										trigger.OnClick(func() { st.mobileOpen.Set(!st.mobileOpen.Peek()) })
									}
								})
						})
					})
				})
		})
	})
}

func rtlNavigation(st *rtlState, t rtlTranslations, fold *ui.Signal[bool], mobile bool) {
	tk := theme.TokensOf()
	collapsed := fold.Get()
	groups := []struct {
		title string
		icon  *ui.SVG
		subs  []string
	}{
		{t.playground, terminal, []string{t.history, t.starred, t.settings}},
		{t.models, bot, []string{t.genesis, t.explorer, t.quantum}},
		{t.documentation, book, []string{t.introduction, t.getStarted, t.tutorials, t.changelog}},
		{t.settings, sliders, []string{t.general, t.team, t.billing, t.limits}},
	}
	components.SidebarGroup(t.platform, func() {
		for i, group := range groups {
			components.SidebarItem(group.title, components.SidebarItemProps{
				Icon: group.icon, Collapsed: fold, Expanded: st.expanded[i],
			})
			if st.expanded[i].Get() && !collapsed {
				components.SidebarSub(func() {
					for _, label := range group.subs {
						label := label
						components.SidebarSubItem(label, st.selected.Get() == label).OnClick(func() {
							st.selected.Set(label)
						})
					}
				})
			}
		}
	}, fold)
	if collapsed {
		return
	}
	components.SidebarGroup(t.projects, func() {
		projects := []struct {
			name string
			icon *ui.SVG
		}{{t.design, frameIcon}, {t.sales, pie}, {t.travel, mapIcon}}
		for i, project := range projects {
			i, project := i, project
			ui.Row().Style(style.Width(style.Fill), style.Align(style.Center)).Group().Children(func() {
				components.SidebarItem(project.name, components.SidebarItemProps{Icon: project.icon, Active: st.selected.Get() == project.name}).OnClick(func() {
					st.selected.Set(project.name)
				}).Style(style.Grow(1)).Style(style.MinWidth(0))
				action := ui.Row().Style(style.Width(28), style.Height(28), style.Align(style.Center), style.Justify(style.Center),
					style.NoShrink(true), style.Cursor(style.CursorPointer), style.Hover(style.Background(tk.Accent)), style.Radius(tk.Radius-4)).
					Role(ui.RoleButton).Focusable().Label(t.more + " " + project.name)
				projectActionVisibility(action, st.projectOpen[i], mobile)
				action.Children(func() {
					ui.Icon(moreIcon).Style(style.FontSize(16), style.TextColor(tk.Foreground))
				})
				rtlInlineMenu(action, st.projectOpen[i], ui.Current().Direction() == ui.RightToLeft, mobile, func() {
					for itemIndex, label := range []string{t.view, t.share, t.delete} {
						if itemIndex == 2 {
							components.DropdownMenuSeparator()
						}
						label := label
						components.DropdownMenuItem(label, components.DropdownMenuItemProps{Icon: []*ui.SVG{folderIcon, forwardIcon, trashIcon}[itemIndex]}).OnClick(func() {
							st.projectOpen[i].Set(false)
						})
					}
				})
			})
		}
		components.SidebarItem(t.more, components.SidebarItemProps{Icon: moreIcon})
	})
}

func rtlAccount(st *rtlState, t rtlTranslations, fold *ui.Signal[bool], mobile bool) {
	tk := theme.TokensOf()
	collapsed := fold.Get()
	row := ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Gap(8), style.Radius(tk.Radius), style.Cursor(style.CursorPointer),
		style.Hover(style.Background(tk.Accent))).Role(ui.RoleButton).Focusable().Label("Open account menu")
	if collapsed {
		row.Style(style.Justify(style.Center))
	} else {
		row.Style(style.Padding(4))
	}
	row.Children(func() {
		ui.Row().Style(style.Width(32), style.Height(32), style.NoShrink(true), style.Radius(8), style.Overflow(style.Clip)).Role(ui.RoleImage).Label("Account avatar").
			Children(func() {
				ui.Image(func() ui.ImageSource { return chattheme.ShadcnPortrait() }).Fit(ui.Cover).Style(style.Width(32), style.Height(32))
			})
		if !collapsed {
			ui.Column().Style(style.Grow(1)).Children(func() {
				ui.Text("shadcn").Style(style.FontSize(14), style.FontWeight(600), style.SingleLine(true), style.TextColor(tk.Foreground))
				ui.Text("m@example.com").Style(style.FontSize(12), style.SingleLine(true), style.TextColor(tk.MutedForeground))
			})
			ui.Icon(upDown).Style(style.FontSize(16), style.TextColor(tk.Foreground))
		}
	})
	rtlInlineMenu(row, st.userOpen, ui.Current().Direction() == ui.RightToLeft, mobile, func() {
		components.DropdownMenuLabel("shadcn  ·  m@example.com")
		components.DropdownMenuSeparator()
		for i, label := range []string{t.upgrade, t.account, t.billing, t.notifications, t.logout} {
			if i == 1 || i == 4 {
				components.DropdownMenuSeparator()
			}
			label := label
			components.DropdownMenuItem(label, components.DropdownMenuItemProps{Icon: []*ui.SVG{sparkIcon, badgeIcon, cardIcon, bellIcon, logoutIcon}[i]}).OnClick(func() {
				st.userOpen.Set(false)
			})
		}
	})
}

// inline-end is physically left in RTL and right in LTR.
func rtlInlineMenu(trigger ui.Element, open *ui.Signal[bool], rtl, mobile bool, content func()) {
	if mobile {
		components.DropdownMenu(trigger, open, components.DropdownMenuProps{Width: 192, AlignEnd: true}, content)
		return
	}
	tk := theme.TokensOf()
	trigger.OnClick(func() {
		open.Set(!open.Peek())
	})
	side := ui.SideRight
	if rtl {
		side = ui.SideLeft
	}
	ui.PopoverBase(trigger, open, func(panel ui.Element) {
		panel.Role(ui.RoleMenu).Style(
			style.Width(192), style.Padding(4), style.Radius(tk.Radius),
			style.Background(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Popover })),
			style.BorderWidth(1), style.BorderColor(func() style.Color { return theme.TokensOf().Border }),
			style.Shadow(style.BoxShadow{Y: 4, Blur: 12, Color: style.RGBA(0, 0, 0, 0.12)}),
		).Children(content)
	}, ui.Placement{Side: side, Align: style.Start, Offset: 4})
}
