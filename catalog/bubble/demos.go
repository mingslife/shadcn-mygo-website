package bubble

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/theme"
)

var (
	checkIcon   = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M20 6 9 17l-5-5"/></svg>`))
	chevronDown = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m6 9 6 6 6-6"/></svg>`))
	infoIcon    = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="10"/><path d="M12 16v-4"/><path d="M12 8h.01"/></svg>`))
)

// blueTokens recolors the neutral tokens with the docs' theme-blue primary,
// as the official bubble previews.
func blueTokens(c *ui.Context) theme.Tokens {
	t := theme.Light()
	if c.Theme().Dark {
		t = theme.Dark()
	}
	t.PrimaryForeground = theme.OKLCH(0.97, 0.014, 254.604)
	if t.Dark {
		t.Primary = theme.OKLCH(0.424, 0.199, 265.638)
		t.Secondary = theme.OKLCH(0.274, 0.006, 286.033)
	} else {
		t.Primary = theme.OKLCH(0.488, 0.243, 264.376)
		t.Secondary = theme.OKLCH(0.967, 0.001, 286.375)
		t.SecondaryForeground = theme.OKLCH(0.21, 0.006, 285.885)
	}
	return t
}

// thread is the docs' conversation column: max-w-sm with roomy gaps, under
// the blue theme.
func thread(c *ui.Context, gap float32, content func()) {
	e := theme.WithTokens(c, blueTokens(c), content)
	e.Width(384).Gap(gap)
}

// Demo is the docs hero conversation.
func Demo(c *ui.Context) {
	thread(c, 32, func() {
		components.Bubble(c, components.BubbleProps{Align: components.BubbleEnd}, "Hey there! what's up?")
		components.BubbleGroup(c, func() {
			components.Bubble(c, components.BubbleProps{Variant: components.BubbleMuted}, "Hey! Want to see chat bubbles?")
			components.Bubble(c, components.BubbleProps{Variant: components.BubbleMuted, Reactions: "👍"},
				"I can group messages, switch sides, and keep the whole thread easy to scan.")
		})
		components.Bubble(c, components.BubbleProps{Align: components.BubbleEnd}, "Sure. Hit me with your best demo.")
		components.Bubble(c, components.BubbleProps{Variant: components.BubbleMuted, Reactions: "👍 🔥 👀 +2"},
			"Yes. You are reading a demo that is demoing itself. Very meta. Very on-brand.")
	})
}

func Variants(c *ui.Context) {
	thread(c, 48, func() {
		components.Bubble(c, components.BubbleProps{}, "This is the default primary bubble.")
		components.Bubble(c, components.BubbleProps{Variant: components.BubbleSecondary, Align: components.BubbleEnd}, "This is the secondary variant.")
		components.Bubble(c, components.BubbleProps{Variant: components.BubbleMuted, Reactions: "👍"},
			"This one is muted. It uses a lower emphasis color for the chat bubble.")
		components.Bubble(c, components.BubbleProps{Variant: components.BubbleTinted, Align: components.BubbleEnd},
			"This one is tinted. The tint is a softer color derived from the primary color.")
		components.Bubble(c, components.BubbleProps{Variant: components.BubbleOutline}, "We can also use an outlined variant.")
		components.Bubble(c, components.BubbleProps{Variant: components.BubbleDestructive, Align: components.BubbleEnd, Reactions: "🔥"},
			"Or a destructive variant with a reaction.")
		components.Bubble(c, components.BubbleProps{Variant: components.BubbleGhost, Content: func() {
			tk := theme.TokensOf(c)
			ui.RichText(c,
				ui.Span{Text: "Ghost bubbles work for assistant text, "},
				ui.Span{Text: "markdown", Weight: 600},
				ui.Span{Text: ", and other content that should not be framed.\n\nThis is perfect for assistant messages that should not have a frame and can take the full width of the container. You can also render "},
				ui.Span{Text: "code", Font: "Geist Mono", Size: 12.5, Background: tk.Muted, Radius: 4, PaddingX: 4, PaddingY: 2},
				ui.Span{Text: " in it.\n\nGhost bubbles are full width and can take the full width of the container."},
			).FontSize(14).LineHeight(1.625).TextColor(tk.Foreground)
		}}, "")
	})
}

func Alignment(c *ui.Context) {
	thread(c, 32, func() {
		components.Bubble(c, components.BubbleProps{Variant: components.BubbleMuted},
			"This bubble is aligned to the start. This is the default alignment.")
		components.Bubble(c, components.BubbleProps{Align: components.BubbleEnd},
			"This bubble is aligned to the end. Use this for user messages.")
	})
}

func GroupDemo(c *ui.Context) {
	thread(c, 32, func() {
		components.Bubble(c, components.BubbleProps{Variant: components.BubbleMuted}, "Can you tell me what's the issue?")
		components.BubbleGroup(c, func() {
			components.Bubble(c, components.BubbleProps{Align: components.BubbleEnd}, "You tell me!")
			components.Bubble(c, components.BubbleProps{Align: components.BubbleEnd}, "It worked yesterday. You broke it!")
			components.Bubble(c, components.BubbleProps{Align: components.BubbleEnd, Reactions: "👀", ReactionsAlign: components.BubbleReactionsStart},
				"Find the bug and fix it.")
		})
		components.Bubble(c, components.BubbleProps{Variant: components.BubbleMuted},
			"Want me to diff yesterday's you against today's you? It's a bit embarrassing.")
	})
}

// LinkButton turns tinted bubbles into suggestion buttons, toasting on click.
func LinkButton(c *ui.Context) {
	components.ToastHost(c)
	thread(c, 32, func() {
		components.Bubble(c, components.BubbleProps{Variant: components.BubbleMuted}, "How can I help you today?")
		components.BubbleGroup(c, func() {
			for _, s := range []string{"I forgot my password", "I need help with my subscription", "Something else. Talk to a human."} {
				s := s
				if _, clicked := components.Bubble(c, components.BubbleProps{
					Variant: components.BubbleTinted, Align: components.BubbleEnd, Interactive: true,
				}, s); clicked {
					components.ToastShow(c, "You clicked "+s, "")
				}
			}
		})
	})
}

// quickAction is the ghost xs button of the reactions row.
func quickAction(c *ui.Context, label string, onClick func()) {
	tk := theme.TokensOf(c)
	b := ui.ButtonBase(c).Height(24).Padding(0, 8).Center().Radius(8).
		FocusRing(false).Cursor(ui.CursorPointer).Background(ui.Transparent).FontSize(12)
	if b.Hovered() {
		b.Background(tk.Muted)
	}
	b.Children(func() {
		ui.Text(c, label).SingleLine().FontSize(12).TextColor(tk.Foreground)
	})
	if b.Clicked() {
		onClick()
	}
}

func Reactions(c *ui.Context) {
	components.ToastHost(c)
	thread(c, 48, func() {
		components.Bubble(c, components.BubbleProps{Variant: components.BubbleMuted, Align: components.BubbleEnd,
			Reactions: "👍 😮", ReactionsAlign: components.BubbleReactionsStart},
			"I don't need tests, I know my code works.")
		components.Bubble(c, components.BubbleProps{Variant: components.BubbleMuted, Reactions: "👀 🚀 +2"},
			"Bold. Fine I'll add some tests. I'll let you know when they're done.")
		components.Bubble(c, components.BubbleProps{Align: components.BubbleEnd,
			Reactions: "🎉 👏", ReactionsSide: components.BubbleTop, ReactionsAlign: components.BubbleReactionsStart},
			"Tests passed on the first try. All 142 of them. Looking good!")
		components.Bubble(c, components.BubbleProps{Variant: components.BubbleDestructive,
			ReactionsContent: func() {
				quickAction(c, "Yes, run it", func() {
					components.ToastShow(c, "You clicked yes, running command...", "")
				})
			}},
			"Are you sure I can run this command?")
	})
}

const longText = `The accessibility review found two focus states that were visually too subtle in dark mode.

I checked the dialog, menu, and drawer paths because each one renders focusable controls inside a layered surface.

The dialog and drawer are fine. The menu needs the hover and focus tokens split so keyboard focus stays visible when the pointer is not involved.

I also recommend keeping the change in the style file instead of the primitive so the other themes can choose their own focus treatment later.`

var collapsedOpen bool

// Collapsible shows a long bubble with a show more / show less link.
func Collapsible(c *ui.Context) {
	thread(c, 32, func() {
		components.Bubble(c, components.BubbleProps{Variant: components.BubbleMuted}, "How can I help you today?")
		components.Bubble(c, components.BubbleProps{Variant: components.BubbleMuted, Align: components.BubbleEnd,
			Content: func() {
				tk := theme.TokensOf(c)
				ui.Column(c).Gap(4).Children(func() {
					shown := longText
					if !collapsedOpen && len(longText) > 180 {
						shown = longText[:180] + "..."
					}
					ui.Text(c, shown).FontSize(14).LineHeight(1.625).TextColor(tk.Foreground)
					trigger := ui.ButtonBase(c).Gap(4).Center().FocusRing(false).
						Cursor(ui.CursorPointer).Background(ui.Transparent).Padding(0)
					trigger.Children(func() {
						label := "Show more"
						if collapsedOpen {
							label = "Show less"
						}
						ui.Text(c, label).FontSize(14).TextColor(tk.MutedForeground)
						chev := ui.Icon(c, chevronDown).FontSize(14).TextColor(tk.MutedForeground)
						if collapsedOpen {
							chev.Rotate(180)
						}
					})
					if trigger.Clicked() {
						collapsedOpen = !collapsedOpen
					}
				})
			}}, "")
	})
}

// iconTrigger is the ghost icon-xs button of a reactions row.
func iconTrigger(c *ui.Context, icon *ui.SVG, label string) ui.Element {
	tk := theme.TokensOf(c)
	b := ui.ButtonBase(c).Size(24, 24).Center().Radius(8).FocusRing(false).
		Cursor(ui.CursorPointer).Background(ui.Transparent).Label(label)
	if b.Hovered() {
		b.Background(tk.Muted)
	}
	b.Children(func() {
		ui.Icon(c, icon).FontSize(12).TextColor(tk.MutedForeground)
	})
	return b
}

func Tooltip(c *ui.Context) {
	thread(c, 16, func() {
		components.Bubble(c, components.BubbleProps{Variant: components.BubbleSecondary}, "Did you remove the stale route?")
		components.Bubble(c, components.BubbleProps{Align: components.BubbleEnd,
			ReactionsContent: func() {
				trigger := iconTrigger(c, checkIcon, "Read receipt")
				components.Tooltip(c, trigger, "Read on Jan 5, 2026 at 4:32 PM")
			}},
			"Yes, removed it from the registry.")
	})
}

var popoverOpen bool

func Popover(c *ui.Context) {
	thread(c, 16, func() {
		components.Bubble(c, components.BubbleProps{Align: components.BubbleEnd}, "Run the build script.")
		components.Bubble(c, components.BubbleProps{Variant: components.BubbleDestructive,
			ReactionsContent: func() {
				tk := theme.TokensOf(c)
				trigger := iconTrigger(c, infoIcon, "Show error details")
				components.Popover(c, trigger, &popoverOpen, components.PopoverProps{}, func() {
					ui.Column(c).Gap(2).Children(func() {
						ui.Text(c, "Command failed with exit code 1").FontSize(14).FontWeight(500).TextColor(tk.Foreground)
						ui.Text(c, "ENOENT: no such file or directory, open pnpm-lock.yaml").FontSize(14).TextColor(tk.MutedForeground)
					})
				})
			}},
			"Failed to run the command.")
	})
}