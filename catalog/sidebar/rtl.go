package sidebar

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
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
	language    string
	collapsed   bool
	expanded    [4]bool
	projectOpen [3]bool
	userOpen    bool
	selected    string
}

// RTL reproduces the separate sidebar RTL example. The language selector is
// outside the direction-scoped layout so its options remain legible.
func RTL(c *ui.Context) {
	root := ui.Column(c).Fill()
	s := ui.Local(root, "sidebar-rtl", func() rtlState {
		return rtlState{language: rtlLanguages[1], expanded: [4]bool{true}}
	})
	tk := theme.TokensOf(c)
	root.Children(func() {
		ui.Row(c).Direction(ui.LeftToRight).Height(64).Shrink(0).FillWidth().
			PaddingX(16).AlignItems(ui.Center).BorderWidth(0, 0, 1, 0).BorderColor(tk.Border).
			Children(func() {
				components.Select(c, &s.language, components.SelectProps{
					Options: rtlLanguages, Width: 180, Title: "Language",
				})
			})
		index := 0
		for i, lang := range rtlLanguages {
			if lang == s.language {
				index = i
				break
			}
		}
		dir, side := ui.LeftToRight, "left"
		if index != 0 {
			dir, side = ui.RightToLeft, "right"
		}
		t := rtlCopy[index]
		props := components.SidebarProps{Collapsed: &s.collapsed, Side: side}
		components.SidebarShortcut(c, props)
		ui.Row(c).Direction(dir).FillWidth().Grow(1).MinHeight(0).Background(tk.Background).
			Children(func() {
				ui.Column(c).Padding(8).FillHeight().Shrink(0).Children(func() {
					sidebar := components.Sidebar(c, props, func() {
						components.SidebarHeader(c, func() {
							row := ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8)
							if s.collapsed {
								row.Justify(ui.Center)
							} else {
								row.Padding(4)
							}
							row.Children(func() {
								ui.Row(c).Size(32, 32).Center().Shrink(0).Radius(8).Background(tk.Foreground).Role(ui.RoleImage).Label("Brand").
									Children(func() { ui.Icon(c, gallery).FontSize(16).TextColor(tk.Sidebar) })
								if !s.collapsed {
									ui.Column(c).Grow(1).Children(func() {
										ui.Text(c, t.teamName).FontSize(14).FontWeight(600).SingleLine().TextColor(tk.Foreground)
										ui.Text(c, t.teamPlan).FontSize(12).SingleLine().TextColor(tk.MutedForeground)
									})
								}
							})
						})
						components.SidebarContent(c, func() { rtlNavigation(c, s, t) })
						components.SidebarFooter(c, func() { rtlAccount(c, s, t) })
					})
					sidebar.Radius(tk.Radius).Border(1, tk.Border)
				})
				ui.Column(c).Grow(1).MinWidth(0).FillHeight().Children(func() {
					ui.Row(c).Height(64).FillWidth().AlignItems(ui.Center).PaddingX(16).
						Children(func() { components.SidebarTrigger(c, props) })
				})
			})
	})
}

func rtlNavigation(c *ui.Context, s *rtlState, t rtlTranslations) {
	tk := theme.TokensOf(c)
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
	components.SidebarGroup(c, t.platform, func() {
		for i, group := range groups {
			components.SidebarItem(c, group.title, components.SidebarItemProps{
				Icon: group.icon, Collapsed: &s.collapsed, Expanded: &s.expanded[i],
			})
			if s.expanded[i] && !s.collapsed {
				components.SidebarSub(c, func() {
					for _, label := range group.subs {
						if _, chosen := components.SidebarSubItem(c, label, s.selected == label); chosen {
							s.selected = label
						}
					}
				})
			}
		}
	}, &s.collapsed)
	if s.collapsed {
		return
	}
	components.SidebarGroup(c, t.projects, func() {
		projects := []struct {
			name string
			icon *ui.SVG
		}{{t.design, frameIcon}, {t.sales, pie}, {t.travel, mapIcon}}
		for i, project := range projects {
			i, project := i, project
			ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
				item, chosen := components.SidebarItem(c, project.name, components.SidebarItemProps{Icon: project.icon, Active: s.selected == project.name})
				item.Grow(1).MinWidth(0)
				if chosen {
					s.selected = project.name
				}
				action := ui.Row(c).Size(28, 28).Center().Shrink(0).Cursor(ui.CursorPointer).
					Role(ui.RoleButton).Focusable().Label(t.more + " " + project.name)
				if action.Hovered() {
					action.Radius(tk.Radius - 4).Background(tk.Accent)
				}
				action.Children(func() { ui.Icon(c, moreIcon).FontSize(16).TextColor(tk.Foreground) })
				rtlInlineMenu(c, action, &s.projectOpen[i], func() {
					for _, label := range []string{t.view, t.share, t.delete} {
						if _, chosen := components.DropdownMenuItem(c, label, components.DropdownMenuItemProps{}); chosen {
							s.selected, s.projectOpen[i] = project.name, false
						}
					}
				})
			})
		}
		components.SidebarItem(c, t.more, components.SidebarItemProps{Icon: moreIcon})
	})
}

func rtlAccount(c *ui.Context, s *rtlState, t rtlTranslations) {
	tk := theme.TokensOf(c)
	row := ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).
		Radius(tk.Radius).Cursor(ui.CursorPointer).Role(ui.RoleButton).Focusable().Label("Open account menu")
	if s.collapsed {
		row.Justify(ui.Center)
	} else {
		row.Padding(4)
	}
	if row.Hovered() {
		row.Background(tk.Accent)
	}
	row.Children(func() {
		ui.Row(c).Size(32, 32).Center().Shrink(0).Radius(8).Background(tk.Muted).
			Children(func() { ui.Text(c, "CN").FontSize(11).FontWeight(600).TextColor(tk.MutedForeground) })
		if !s.collapsed {
			ui.Column(c).Grow(1).Children(func() {
				ui.Text(c, "shadcn").FontSize(14).FontWeight(600).SingleLine().TextColor(tk.Foreground)
				ui.Text(c, "m@example.com").FontSize(12).SingleLine().TextColor(tk.MutedForeground)
			})
			ui.Icon(c, upDown).FontSize(16).TextColor(tk.Foreground)
		}
	})
	rtlInlineMenu(c, row, &s.userOpen, func() {
		components.DropdownMenuLabel(c, "shadcn  ·  m@example.com")
		components.DropdownMenuSeparator(c)
		for _, label := range []string{t.upgrade, t.account, t.billing, t.notifications, t.logout} {
			if _, chosen := components.DropdownMenuItem(c, label, components.DropdownMenuItemProps{}); chosen {
				s.selected, s.userOpen = label, false
			}
		}
	})
}

// inline-end is physically left in RTL and right in LTR.
func rtlInlineMenu(c *ui.Context, trigger ui.Element, open *bool, content func()) {
	tk := theme.TokensOf(c)
	if trigger.Clicked() {
		*open = !*open
	}
	ui.PopoverBase(c, trigger, open, func(panel ui.Element) {
		if c.Direction() == ui.RightToLeft {
			panel.AttachTo(trigger, ui.AnchorLeft, ui.AnchorRight)
		} else {
			panel.AttachTo(trigger, ui.AnchorRight, ui.AnchorLeft)
		}
		panel.Role(ui.RoleMenu).Width(192).Padding(4).Radius(tk.Radius).
			Background(tk.Popover).Border(1, tk.Border).
			Shadow(0, 4, 12, 0, ui.RGBA(0, 0, 0, 0.12))
		panel.Children(content)
	})
}
