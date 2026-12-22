package hovercard

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/theme"
)

func Demo() {
	anchor := components.Button("Hover Here", components.ButtonProps{Variant: components.ButtonLink})
	open := ui.NewSignal(false)
	components.HoverCard(anchor, open, components.HoverCardProps{
		Delay: 10 * time.Millisecond, CloseDelay: 100 * time.Millisecond,
	}, func() {
		tk := theme.TokensOf()
		ui.Column().Style(s.Width(s.Fill), s.Gap(2)).Children(func() {
			ui.Text("@nextjs").Style(s.FontWeight(600), s.FontSize(14))
			ui.Text("The React Framework – created and maintained by @vercel.").Style(s.FontSize(14), s.Width(s.Fill))
			ui.Text("Joined December 2021").Style(s.FontSize(12), s.TextColor(tk.MutedForeground), s.Margin(4, 0, 0, 0))
		})
	})
}

type placement struct {
	label string
	side  components.HoverCardSide
}

var sides = []placement{
	{"Left", components.HoverCardSideLeft},
	{"Top", components.HoverCardSideTop},
	{"Bottom", components.HoverCardSideBottom},
	{"Right", components.HoverCardSideRight},
}

func Sides() {
	ui.Row().Style(s.Wrap(true), s.Align(s.Center), s.Justify(s.Center), s.Gap(8)).Children(func() {
		for _, item := range sides {
			item := item
			anchor := components.Button(item.label, components.ButtonProps{Variant: components.ButtonOutline})
			open := ui.NewSignal(false)
			components.HoverCard(anchor, open, components.HoverCardProps{
				Side: item.side, Delay: 100 * time.Millisecond, CloseDelay: 100 * time.Millisecond,
			}, func() {
				ui.Column().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
					ui.Text("Hover Card").Style(s.FontSize(14), s.FontWeight(500))
					ui.Text("This hover card appears on the "+lowerSide(item.side)+" side of the trigger.").Style(s.FontSize(14), s.Width(s.Fill))
				})
			})
		}
	})
}

func lowerSide(side components.HoverCardSide) string {
	switch side {
	case components.HoverCardSideLeft:
		return "left"
	case components.HoverCardSideTop:
		return "top"
	case components.HoverCardSideRight:
		return "right"
	default:
		return "bottom"
	}
}

type locale struct {
	labels      [6]string
	name, price string
}

var locales = []locale{
	{[6]string{"Left", "Top", "Bottom", "Right", "Inline Start", "Inline End"}, "Wireless Headphones", "$99.99"},
	{[6]string{"يسار", "أعلى", "أسفل", "يمين", "بداية السطر", "نهاية السطر"}, "سماعات لاسلكية", "٩٩.٩٩ $"},
	{[6]string{"שמאל", "למעלה", "למטה", "ימין", "תחילת השורה", "סוף השורה"}, "אוזניות אלחוטיות", "99.99 $"},
}

func RTL() {
	languages := []string{"English", "Arabic (العربية)", "Hebrew (עברית)"}
	page := ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill))
	selected := ui.NewSignal(languages[1])
	page.Children(func() {
		tk := theme.TokensOf()
		ui.Row().Direction(ui.LeftToRight).Style(s.Height(64), s.NoShrink(true), s.Width(s.Fill), s.Padding(0, 16, 0, 16), s.Align(s.Center), s.BorderColor(tk.Border), s.BorderWidth(0, 0, 1, 0)).
			Children(func() {
				components.Select(selected, components.SelectProps{Options: languages, Width: 144, Title: "Language"})
			})
		ui.Dynamic(func() {
			index := 0
			for i, lang := range languages {
				if lang == selected.Get() {
					index = i
				}
			}
			dir := components.DirectionLeftToRight
			if index != 0 {
				dir = components.DirectionRightToLeft
			}
			components.DirectionProvider(dir, func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(16)).Children(func() {
					for _, row := range [][]components.HoverCardSide{
						{components.HoverCardSideLeft, components.HoverCardSideTop, components.HoverCardSideBottom, components.HoverCardSideRight},
						{components.HoverCardSideInlineStart, components.HoverCardSideInlineEnd},
					} {
						ui.Row().Style(s.Wrap(true), s.Align(s.Center), s.Justify(s.Center), s.Gap(8)).Children(func() {
							for _, side := range row {
								side := side
								pos := 0
								switch side {
								case components.HoverCardSideTop:
									pos = 1
								case components.HoverCardSideBottom:
									pos = 2
								case components.HoverCardSideRight:
									pos = 3
								case components.HoverCardSideInlineStart:
									pos = 4
								case components.HoverCardSideInlineEnd:
									pos = 5
								}
								anchor := components.Button(locales[index].labels[pos], components.ButtonProps{Variant: components.ButtonOutline})
								open := ui.NewSignal(false)
								components.HoverCard(anchor, open, components.HoverCardProps{
									Side: side, Delay: 10 * time.Millisecond, CloseDelay: 100 * time.Millisecond,
								}, func() {
									ui.Column().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
										ui.Text(locales[index].name).Style(s.FontWeight(600), s.FontSize(14))
										ui.Text(locales[index].price).Style(s.FontSize(14), s.TextColor(tk.MutedForeground))
									})
								})
							}
						})
					}
				})
			}).Style(s.Width(s.Fill)).Style(s.Grow(1))
		})
	})
}
