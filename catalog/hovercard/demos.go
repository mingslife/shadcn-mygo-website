package hovercard

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/theme"
)

func Demo(c *ui.Context) {
	anchor := components.Button(c, "Hover Here", components.ButtonProps{Variant: components.ButtonLink})
	open := ui.Local(anchor, "open", func() bool { return false })
	components.HoverCard(c, anchor, open, components.HoverCardProps{
		Delay: 10 * time.Millisecond, CloseDelay: 100 * time.Millisecond,
	}, func() {
		tk := theme.TokensOf(c)
		ui.Column(c).FillWidth().Gap(2).Children(func() {
			ui.Text(c, "@nextjs").FontWeight(600).FontSize(14)
			ui.Text(c, "The React Framework – created and maintained by @vercel.").FontSize(14).FillWidth()
			ui.Text(c, "Joined December 2021").FontSize(12).TextColor(tk.MutedForeground).Margin(4, 0, 0, 0)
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

func Sides(c *ui.Context) {
	ui.Row(c).Wrap().Center().Gap(8).Children(func() {
		for _, item := range sides {
			item := item
			anchor := components.Button(c, item.label, components.ButtonProps{Variant: components.ButtonOutline})
			open := ui.Local(anchor, "open", func() bool { return false })
			components.HoverCard(c, anchor, open, components.HoverCardProps{
				Side: item.side, Delay: 100 * time.Millisecond, CloseDelay: 100 * time.Millisecond,
			}, func() {
				ui.Column(c).FillWidth().Gap(4).Children(func() {
					ui.Text(c, "Hover Card").FontSize(14).FontWeight(500)
					ui.Text(c, "This hover card appears on the "+lowerSide(item.side)+" side of the trigger.").FontSize(14).FillWidth()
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

func RTL(c *ui.Context) {
	languages := []string{"English", "Arabic (العربية)", "Hebrew (עברית)"}
	page := ui.Column(c).Fill()
	selected := ui.Local(page, "language", func() string { return languages[1] })
	page.Children(func() {
		tk := theme.TokensOf(c)
		ui.Row(c).Direction(ui.LeftToRight).Height(64).Shrink(0).FillWidth().
			PaddingX(16).AlignItems(ui.Center).BorderWidth(0, 0, 1, 0).BorderColor(tk.Border).
			Children(func() {
				components.Select(c, selected, components.SelectProps{Options: languages, Width: 144, Title: "Language"})
			})
		index := 0
		for i, lang := range languages {
			if lang == *selected {
				index = i
			}
		}
		dir := components.DirectionLeftToRight
		if index != 0 {
			dir = components.DirectionRightToLeft
		}
		components.DirectionProvider(c, dir, func() {
			ui.Column(c).Fill().Center().Gap(16).Children(func() {
				for _, row := range [][]components.HoverCardSide{
					{components.HoverCardSideLeft, components.HoverCardSideTop, components.HoverCardSideBottom, components.HoverCardSideRight},
					{components.HoverCardSideInlineStart, components.HoverCardSideInlineEnd},
				} {
					ui.Row(c).Wrap().Center().Gap(8).Children(func() {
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
							anchor := components.Button(c, locales[index].labels[pos], components.ButtonProps{Variant: components.ButtonOutline})
							open := ui.Local(anchor, "open", func() bool { return false })
							components.HoverCard(c, anchor, open, components.HoverCardProps{
								Side: side, Delay: 10 * time.Millisecond, CloseDelay: 100 * time.Millisecond,
							}, func() {
								ui.Column(c).FillWidth().Gap(4).Children(func() {
									ui.Text(c, locales[index].name).FontWeight(600).FontSize(14)
									ui.Text(c, locales[index].price).FontSize(14).TextColor(tk.MutedForeground)
								})
							})
						}
					})
				}
			})
		}).FillWidth().Grow(1)
	})
}
