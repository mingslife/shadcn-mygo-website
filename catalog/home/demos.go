// Package home draws the website home page's component showcase: the same
// card wall as ui.shadcn.com (UI elements, sidebar nav, savings, finance and
// chat cards), built entirely from shadcn-mygo components in one canvas.
package home

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/theme"
)

// gridLayout is one breakpoint of the site's CardsDemo: the surface padding,
// the gap between cards and the optional cap on the card grid itself.
type gridLayout struct {
	pad, gap, maxWidth float32
}

// Showcase is the card wall from ui.shadcn.com's home page on the muted
// surface. It follows the site's responsive grid: every column's cards stay
// native size, columns are added at the site's breakpoints, and the canvas
// reports its height so the page never scales it down to fit.
func Showcase() {
	tk := theme.TokensOf()
	// Light fades from the page background into the muted surface within the
	// first ~130 DIP, as the home page gradient does on the site; dark sits
	// on the page background.
	surface := theme.Adaptive(func(t *theme.Tokens) s.Color {
		if t.Dark {
			return t.Background
		}
		return t.Muted
	})
	width := ui.Current().Size().Get().Width
	l := layoutFor(width)
	root := ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(l.pad))
	root.Style(ui.GradientFill(ui.LinearGradient{
		From: tk.Background, To: surface, Angle: 180, End: 0.095, Oklab: true,
	}))
	var wall ui.Element
	root.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.Center), s.NoShrink(true)).Children(func() {
			wall = ui.Column().Style(s.Grow(1), s.NoShrink(true))
			if l.maxWidth > 0 {
				wall.Style(s.MaxWidth(l.maxWidth))
			}
			wall.Children(func() {
				row := ui.Row().Style(s.Width(s.Fill), s.Gap(l.gap), s.Align(s.Start))
				row.Children(func() {
					column(l.gap, func() { uiElements(); sidebarNav(); savingsTargets() })
					if width >= 1024 {
						column(l.gap, func() { contributionHistory(); claimableBalance(); dividendIncome() })
					}
					if width >= 1400 {
						column(l.gap, func() { newMilestone(); payoutThreshold(); accountAccess() })
					}
					if width >= 768 {
						column(l.gap, func() { qrConnect(); newChat(); payments() })
					}
				})
			})
		})
	})
	// LayoutBounds is the previous frame's, so report only once the wall has
	// been laid out at the current width; until then keep frames coming.
	showcaseWidth = width
	ui.OnFrame(func(ui.Frame) bool {
		b := wall.LayoutBounds()
		if b.H <= 0 {
			wall.Repaint()
			return true
		}
		h := float32(math.Ceil(float64(2*l.pad + b.H)))
		if h != showcaseHeight {
			showcaseHeight = h
			reportHeight(width, h)
		}
		return false
	})
}

// layoutFor mirrors the site's CardsDemo grid classes: one column below md,
// two from md (adding the last column), three from lg, and all four from 1400.
func layoutFor(width float32) gridLayout {
	switch {
	case width >= 1400:
		// Four 320 DIP cards with three 24 gaps are 1352 wide; the site caps
		// the grid at xl and centers it.
		return gridLayout{pad: 24, gap: 24, maxWidth: 1352}
	case width >= 1024:
		return gridLayout{pad: 24, gap: 24}
	case width >= 768:
		// md:max-w-3xl, with p-12 and gap-8 below lg.
		return gridLayout{pad: 48, gap: 32, maxWidth: 768}
	default:
		return gridLayout{pad: 16, gap: 16, maxWidth: 480}
	}
}

// The last frame's width and the height reported to the embedding page.
var (
	showcaseWidth  float32
	showcaseHeight float32
)

func column(gap float32, content func()) {
	ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.NoShrink(true), s.Gap(gap)).Children(content)
}

// ---- shared state: package level so edits survive rebuilds ----

var (
	name, message   = ui.NewSignal(""), ui.NewSignal("")
	goalName        = ui.NewSignal("")
	targetAmount    = ui.NewSignal("$15,000")
	targetDate      = ui.NewSignal("Dec 2025")
	currency        = ui.NewSignal("USD — United States Dollar")
	notes           = ui.NewSignal("")
	email, password = ui.NewSignal(""), ui.NewSignal("")
	fruit           = ui.NewSignal("apple")
	emailAlerts     = ui.NewSignal(true)
	compact         = ui.NewSignal(true)
	alertOpen       = ui.NewSignal(false)
	quickOpen       = ui.NewSignal(false)
	crumbOpen       = ui.NewSignal(false)
	navActive       = map[string]*ui.Signal[string]{"Overview": ui.NewSignal("Analytics"), "Account": ui.NewSignal("Billing")}
)

// ---- card 1: UI elements ----

func uiElements() {
	card := components.Card(func() {
		components.CardContent(func() {
			ui.Column().Style(s.Gap(24), s.Width(s.Fill)).Children(func() {
				ui.Row().Style(s.Gap(8)).Children(func() {
					components.Button("Button", components.ButtonProps{Icon: arrowRight})
					components.Button("Secondary", components.ButtonProps{Variant: components.ButtonSecondary})
					components.Button("Outline", components.ButtonProps{Variant: components.ButtonOutline})
				})
				ui.Column().Style(s.Gap(12), s.Width(s.Fill)).Children(func() {
					components.InputGroup(name, components.InputGroupProps{
						Placeholder: "Name",
						End:         func() { components.InputGroupIcon(search) },
					})
					components.Textarea(message, components.TextareaProps{Placeholder: "Message", MinRows: 3, MaxRows: 3}).Style(s.Width(s.Fill))
				})
				ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
					ui.Row().Style(s.Gap(8)).Children(func() {
						components.Badge("Badge", components.BadgeProps{})
						components.Badge("Secondary", components.BadgeProps{Variant: components.BadgeSecondary})
					})
					ui.Row().Style(s.Grow(1), s.Justify(s.End), s.Gap(12), s.Align(s.Center)).Children(func() {
						ui.Row().Style(s.Gap(12)).Children(func() {
							components.RadioGroupItem(fruit, "apple", "", components.RadioGroupProps{})
							components.RadioGroupItem(fruit, "banana", "", components.RadioGroupProps{})
						})
						components.Checkbox(emailAlerts, components.CheckboxProps{Title: "Enable email alerts"})
						components.Switch(compact, components.SwitchProps{Title: "Enable compact notifications"})
					})
				})
				ui.Row().Style(s.Gap(16), s.Align(s.Center)).Children(func() {
					components.Button("Alert Dialog", components.ButtonProps{Variant: components.ButtonOutline}).OnClick(func() {
						alertOpen.Set(true)
					})
					ui.Row().Style(s.Grow(1), s.Justify(s.End)).Children(func() {
						items := []components.ButtonGroupItem{components.ButtonGroupButton(true), components.ButtonGroupButton(true)}
						components.ButtonGroup(components.ButtonGroupProps{Items: items}, func() {
							components.ButtonGroupStyleItem(components.Button("Button Group", components.ButtonProps{Variant: components.ButtonOutline}), 0, components.ButtonGroupHorizontal, items)
							trigger := components.ButtonGroupStyleItem(components.Button("", components.ButtonProps{
								Variant: components.ButtonOutline, Size: components.ButtonSizeIcon, Icon: arrowUp, Title: "Open quick actions",
							}), 1, components.ButtonGroupHorizontal, items)
							components.DropdownMenu(trigger, quickOpen, components.DropdownMenuProps{Width: 160}, func() {
								components.DropdownMenuLabel("Quick Actions")
								components.DropdownMenuItem("Mute Conversation", components.DropdownMenuItemProps{})
								components.DropdownMenuItem("Mark as Read", components.DropdownMenuItemProps{})
								components.DropdownMenuItem("Block User", components.DropdownMenuItemProps{})
								components.DropdownMenuSeparator()
								components.DropdownMenuItem("Delete Conversation", components.DropdownMenuItemProps{Destructive: true})
							})
						})
					})
				})
			})
		})
	})
	card.Style(s.Width(s.Fill))
	alertDialog()
}

// ---- card 2: sidebar nav sections ----

type navEntry struct {
	label string
	icon  *ui.SVG
}

var navSections = []struct {
	label string
	items []navEntry
}{
	{"Planning", []navEntry{
		{"Documents", fileIcon}, {"Budget", wallet}, {"Reports", barChart}, {"Goals", target}, {"Calendar", calendarIcon},
	}},
	{"Support", []navEntry{
		{"Help Center", helpCircle}, {"Docs", bookOpen}, {"Contact Us", messageCircle}, {"Status", activity}, {"Community", globe},
	}},
	{"Overview", []navEntry{
		{"Analytics", pieChart}, {"Transactions", arrowsLR}, {"Investments", trendingUp}, {"Accounts", landmark}, {"Spending", pieChart},
	}},
	{"Account", []navEntry{
		{"Profile", userIcon}, {"Billing", creditCard}, {"Notifications", bell}, {"Security", shieldIcon}, {"Appearance", palette},
	}},
}

func navSignal(label string) *ui.Signal[string] {
	if sig, ok := navActive[label]; ok {
		return sig
	}
	sig := ui.NewSignal("")
	navActive[label] = sig
	return sig
}

func sidebarNav() {
	tk := theme.TokensOf()
	ui.Column().Style(s.Gap(16), s.Width(s.Fill)).Children(func() {
		ui.Dynamic(func() {
			for r := 0; r < 2; r++ {
				ui.Row().Style(s.Gap(16), s.Width(s.Fill)).Children(func() {
					for col := 0; col < 2; col++ {
						section := navSections[r*2+col]
						ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
							card := components.Card(func() {
								ui.Column().Style(s.Gap(4), s.Width(s.Fill)).Children(func() {
									ui.Row().Style(s.Height(32), s.Padding(0, 8, 0, 8), s.Align(s.Center)).Children(func() {
										ui.Text(section.label).Style(s.FontSize(12), s.FontWeight(500), s.TextColor(tk.MutedForeground))
									})
									for _, entry := range section.items {
										entry := entry
										components.SidebarItem(entry.label, components.SidebarItemProps{
											Icon: entry.icon, Active: navSignal(section.label).Get() == entry.label,
										}).OnClick(func() {
											navSignal(section.label).Set(entry.label)
										})
									}
								})
							})
							card.Style(s.Padding(8)).Style(s.Radius(tk.Radius + 8)).Style(s.Width(s.Fill))
						})
					}
				})
			}
		})
	})
}

// ---- card 3: savings targets ----

func savingsTargets() {
	card := components.Card(func() {
		components.CardHeader("Savings Targets",
			"Active milestones for 2024 across your portfolio. Monitor how close you are to each savings goal.")
		components.CardContent(func() {
			ui.Column().Style(s.Gap(12), s.Width(s.Fill)).Children(func() {
				savingsItem("Retirement", "$420,000", 65, "65% achieved", "$273,000")
				savingsItem("Real Estate", "$85,000", 32, "32% achieved", "$27,200")
			})
		})
		components.CardFooterCorners(components.CardFooter(func() {
			tk := theme.TokensOf()
			ui.Row().Style(s.Grow(1), s.Justify(s.Center)).Children(func() {
				ui.Text("You have not met your targets for this year.").
					Style(s.FontSize(14), s.TextColor(tk.MutedForeground), s.TextAlign(s.Center))
			})
		}))
	})
	components.CardWithFooter(card).Style(s.Width(s.Fill))
}

func savingsItem(label, amount string, pct float64, achieved, saved string) {
	tk := theme.TokensOf()
	components.Item(components.ItemProps{Variant: components.ItemMuted, Group: components.ItemColumn}, func() {
		components.ItemContent(func() {
			ui.Column().Style(s.Gap(12), s.Width(s.Fill)).Children(func() {
				ui.Text(label).Style(s.FontSize(12), s.FontWeight(500), s.LetterSpacing(0.6), s.TextColor(tk.MutedForeground))
				ui.Text(amount).Style(s.FontSize(30), s.FontWeight(600), s.TextColor(tk.Foreground))
				components.Progress(pct).Style(s.Width(s.Fill))
			})
		})
		components.ItemFooter(func() {
			ui.Text(achieved).Style(s.FontSize(14), s.TextColor(tk.MutedForeground))
			ui.Row().Style(s.Grow(1), s.Justify(s.End)).Children(func() {
				ui.Text(saved).Style(s.FontSize(14), s.FontWeight(500), s.TextColor(tk.Foreground))
			})
		})
	})
}

// ---- helpers ----

func mutedBox(content func()) ui.Element {
	e := components.Item(components.ItemProps{Variant: components.ItemMuted, Group: components.ItemColumn}, content)
	return e.Style(s.Width(s.Fill))
}

func label(text string) {
	tk := theme.TokensOf()
	ui.Text(text).Style(s.FontSize(14), s.FontWeight(500), s.TextColor(tk.Foreground))
}

func muted(text string, size float32) {
	tk := theme.TokensOf()
	ui.Text(text).Style(s.FontSize(size), s.TextColor(tk.MutedForeground))
}

func metaRow(left, right string, strong bool) {
	tk := theme.TokensOf()
	ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
		ui.Text(left).Style(s.FontSize(14), s.TextColor(tk.MutedForeground))
		weight := 500
		if strong {
			weight = 600
		}
		ui.Row().Style(s.Grow(1), s.Justify(s.End)).Children(func() {
			ui.Text(right).Style(s.FontSize(14), s.FontWeight(s.Weight(weight)), s.TextColor(tk.Foreground))
		})
	})
}

func icon(path string) *ui.SVG {
	return ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">` + path + `</svg>`))
}

var (
	arrowRight    = icon(`<path d="M5 12h14"/><path d="m12 5 7 7-7 7"/>`)
	arrowUp       = icon(`<path d="m5 12 7-7 7 7"/><path d="M12 19V5"/>`)
	search        = icon(`<circle cx="11" cy="11" r="8"/><path d="m21 21-4.3-4.3"/>`)
	xIcon         = icon(`<path d="M18 6 6 18"/><path d="m6 6 12 12"/>`)
	plus          = icon(`<path d="M5 12h14"/><path d="M12 5v14"/>`)
	rotateCw      = icon(`<path d="M21 12a9 9 0 1 1-9-9c2.52 0 4.93 1 6.74 2.74L21 8"/><path d="M21 3v5h-5"/>`)
	lock          = icon(`<rect width="18" height="11" x="3" y="11" rx="2" ry="2"/><path d="M7 11V7a5 5 0 0 1 10 0v4"/>`)
	alertCircle   = icon(`<circle cx="12" cy="12" r="10"/><path d="M12 8v4"/><path d="M12 16h.01"/>`)
	settings      = icon(`<path d="M12.22 2h-.44a2 2 0 0 0-2 2v.18a2 2 0 0 1-1 1.73l-.43.25a2 2 0 0 1-2 0l-.15-.08a2 2 0 0 0-2.73.73l-.22.38a2 2 0 0 0 .73 2.73l.15.1a2 2 0 0 1 1 1.72v.51a2 2 0 0 1-1 1.74l-.15.09a2 2 0 0 0-.73 2.73l.22.38a2 2 0 0 0 2.73.73l.15-.08a2 2 0 0 1 2 0l.43.25a2 2 0 0 1 1 1.73V20a2 2 0 0 0 2 2h.44a2 2 0 0 0 2-2v-.18a2 2 0 0 1 1-1.73l.43-.25a2 2 0 0 1 2 0l.15.08a2 2 0 0 0 2.73-.73l.22-.39a2 2 0 0 0-.73-2.73l-.15-.08a2 2 0 0 1-1-1.74v-.5a2 2 0 0 1 1-1.74l.15-.09a2 2 0 0 0 .73-2.73l-.22-.38a2 2 0 0 0-2.73-.73l-.15.08a2 2 0 0 1-2 0l-.43-.25a2 2 0 0 1-1-1.73V4a2 2 0 0 0-2-2z"/><circle cx="12" cy="12" r="3"/>`)
	calendarIcon  = icon(`<path d="M8 2v4"/><path d="M16 2v4"/><rect width="18" height="18" x="3" y="4" rx="2"/><path d="M3 10h18"/>`)
	refreshCw     = icon(`<path d="M3 12a9 9 0 0 1 9-9 9.75 9.75 0 0 1 6.74 2.74L21 8"/><path d="M21 3v5h-5"/><path d="M21 12a9 9 0 0 1-9 9 9.75 9.75 0 0 1-6.74-2.74L3 16"/><path d="M8 16H3v5"/>`)
	chevronRight  = icon(`<path d="m9 18 6-6-6-6"/>`)
	ellipsis      = icon(`<circle cx="12" cy="12" r="1"/><circle cx="19" cy="12" r="1"/><circle cx="5" cy="12" r="1"/>`)
	fileIcon      = icon(`<path d="M15 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V7Z"/><path d="M14 2v4a2 2 0 0 0 2 2h4"/>`)
	wallet        = icon(`<path d="M19 7V4a1 1 0 0 0-1-1H5a2 2 0 0 0 0 4h15a1 1 0 0 1 1 1v4h-3a2 2 0 0 0 0 4h3a1 1 0 0 0 1-1v-2a1 1 0 0 0-1-1"/><path d="M3 5v14a2 2 0 0 0 2 2h15a1 1 0 0 0 1-1v-4"/>`)
	barChart      = icon(`<path d="M3 3v16a2 2 0 0 0 2 2h16"/><path d="M18 17V9"/><path d="M13 17V5"/><path d="M8 17v-3"/>`)
	target        = icon(`<circle cx="12" cy="12" r="10"/><circle cx="12" cy="12" r="6"/><circle cx="12" cy="12" r="2"/>`)
	helpCircle    = icon(`<circle cx="12" cy="12" r="10"/><path d="M9.09 9a3 3 0 0 1 5.83 1c0 2-3 3-3 3"/><path d="M12 17h.01"/>`)
	bookOpen      = icon(`<path d="M12 7v14"/><path d="M3 18a1 1 0 0 1-1-1V4a1 1 0 0 1 1-1h5a4 4 0 0 1 4 4 4 4 0 0 1 4-4h5a1 1 0 0 1 1 1v13a1 1 0 0 1-1 1h-6a3 3 0 0 0-3 3 3 3 0 0 0-3-3z"/>`)
	messageCircle = icon(`<path d="M7.9 20A9 9 0 1 0 4 16.1L2 22Z"/>`)
	activity      = icon(`<path d="M22 12h-2.48a2 2 0 0 0-1.93 1.46l-2.35 8.36a.25.25 0 0 1-.48 0L9.24 2.18a.25.25 0 0 0-.48 0l-2.35 8.36A2 2 0 0 1 4.49 12H2"/>`)
	globe         = icon(`<circle cx="12" cy="12" r="10"/><path d="M12 2a14.5 14.5 0 0 0 0 20 14.5 14.5 0 0 0 0-20"/><path d="M2 12h20"/>`)
	pieChart      = icon(`<path d="M21.21 15.89A10 10 0 1 1 8 2.83"/><path d="M22 12A10 10 0 0 0 12 2v10z"/>`)
	arrowsLR      = icon(`<path d="M8 3 4 7l4 4"/><path d="M4 7h16"/><path d="m16 21 4-4-4-4"/><path d="M20 17H4"/>`)
	trendingUp    = icon(`<polyline points="22 7 13.5 15.5 8.5 10.5 2 17"/><polyline points="16 7 22 7 22 13"/>`)
	landmark      = icon(`<line x1="3" x2="21" y1="22" y2="22"/><line x1="6" x2="6" y1="18" y2="11"/><line x1="10" x2="10" y1="18" y2="11"/><line x1="14" x2="14" y1="18" y2="11"/><line x1="18" x2="18" y1="18" y2="11"/><polygon points="12 2 20 7 4 7"/>`)
	userIcon      = icon(`<path d="M19 21v-2a4 4 0 0 0-4-4H9a4 4 0 0 0-4 4v2"/><circle cx="12" cy="7" r="4"/>`)
	creditCard    = icon(`<rect width="20" height="14" x="2" y="5" rx="2"/><line x1="2" x2="22" y1="10" y2="10"/>`)
	bell          = icon(`<path d="M6 8a6 6 0 0 1 12 0c0 7 3 9 3 9H3s3-2 3-9"/><path d="M10.3 21a1.94 1.94 0 0 0 3.4 0"/>`)
	shieldIcon    = icon(`<path d="M20 13c0 5-3.5 7.5-7.66 8.95a1 1 0 0 1-.67-.01C7.5 20.5 4 18 4 13V6a1 1 0 0 1 1-1c2 0 4.5-1.2 6.24-2.72a1.17 1.17 0 0 1 1.52 0C14.51 3.81 17 5 19 5a1 1 0 0 1 1 1z"/>`)
	palette       = icon(`<circle cx="13.5" cy="6.5" r=".5"/><circle cx="17.5" cy="10.5" r=".5"/><circle cx="8.5" cy="7.5" r=".5"/><circle cx="6.5" cy="12.5" r=".5"/><path d="M12 2C6.5 2 2 6.5 2 12s4.5 10 10 10c.926 0 1.648-.746 1.648-1.688 0-.437-.18-.835-.437-1.125-.29-.289-.438-.652-.438-1.125a1.64 1.64 0 0 1 1.668-1.668h1.996c3.051 0 5.555-2.503 5.555-5.554C21.965 6.012 17.461 2 12 2z"/>`)
)
