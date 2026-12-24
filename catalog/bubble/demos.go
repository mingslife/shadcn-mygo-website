package bubble

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo-website/catalog/internal/chattheme"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/theme"
)

var (
	checkIcon   = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M20 6 9 17l-5-5"/></svg>`))
	chevronDown = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m6 9 6 6 6-6"/></svg>`))
	infoIcon    = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="10"/><path d="M12 16v-4"/><path d="M12 8h.01"/></svg>`))
)

// thread is the docs' conversation column: max-w-sm with roomy gaps, under
// the blue theme.
func thread(gap float32, content func()) {
	e := chattheme.With(content)
	e.Style(style.Width(384)).Style(style.Gap(gap))
}

// Demo is the docs hero conversation.
func Demo() {
	thread(32, func() {
		components.Bubble(components.BubbleProps{Align: components.BubbleEnd}, "Hey there! what's up?")
		components.BubbleGroup(func() {
			components.Bubble(components.BubbleProps{Variant: components.BubbleMuted}, "Hey! Want to see chat bubbles?")
			components.Bubble(components.BubbleProps{Variant: components.BubbleMuted, Reactions: "👍"},
				"I can group messages, switch sides, and keep the whole thread easy to scan.")
		})
		components.Bubble(components.BubbleProps{Align: components.BubbleEnd}, "Sure. Hit me with your best demo.")
		components.Bubble(components.BubbleProps{Variant: components.BubbleMuted, Reactions: "👍 🔥 👀 +2"},
			"Yes. You are reading a demo that is demoing itself. Very meta. Very on-brand.")
	})
}

func Variants() {
	thread(48, func() {
		components.Bubble(components.BubbleProps{}, "This is the default primary bubble.")
		components.Bubble(components.BubbleProps{Variant: components.BubbleSecondary, Align: components.BubbleEnd}, "This is the secondary variant.")
		components.Bubble(components.BubbleProps{Variant: components.BubbleMuted, Reactions: "👍"},
			"This one is muted. It uses a lower emphasis color for the chat bubble.")
		components.Bubble(components.BubbleProps{Variant: components.BubbleTinted, Align: components.BubbleEnd},
			"This one is tinted. The tint is a softer color derived from the primary color.")
		components.Bubble(components.BubbleProps{Variant: components.BubbleOutline}, "We can also use an outlined variant.")
		components.Bubble(components.BubbleProps{Variant: components.BubbleDestructive, Align: components.BubbleEnd, Reactions: "🔥"},
			"Or a destructive variant with a reaction.")
		components.Bubble(components.BubbleProps{Variant: components.BubbleGhost, Content: func() {
			tk := theme.TokensOf()
			ui.RichText(func() {
				ui.Text("Ghost bubbles work for assistant text, ")
				ui.Text("markdown").Style(style.FontWeight(600))
				ui.Text(", and other content that should not be framed.\n\nThis is perfect for assistant messages that should not have a frame and can take the full width of the container. You can also render ")
				ui.Text("code").Style(style.Font("Geist Mono"), style.FontSize(12.6), style.Background(tk.Muted), style.Radius(6), style.Padding(2, 4))
				ui.Text(" in it.\n\nGhost bubbles are full width and can take the full width of the container.")
			}).Style(style.FontSize(14), style.LineHeight(1.625), style.TextColor(tk.Foreground))
		}}, "")
	})
}

func Alignment() {
	thread(32, func() {
		components.Bubble(components.BubbleProps{Variant: components.BubbleMuted},
			"This bubble is aligned to the start. This is the default alignment.")
		components.Bubble(components.BubbleProps{Align: components.BubbleEnd},
			"This bubble is aligned to the end. Use this for user messages.")
	})
}

func GroupDemo() {
	thread(32, func() {
		components.Bubble(components.BubbleProps{Variant: components.BubbleMuted}, "Can you tell me what's the issue?")
		components.BubbleGroup(func() {
			components.Bubble(components.BubbleProps{Align: components.BubbleEnd}, "You tell me!")
			components.Bubble(components.BubbleProps{Align: components.BubbleEnd}, "It worked yesterday. You broke it!")
			components.Bubble(components.BubbleProps{Align: components.BubbleEnd, Reactions: "👀", ReactionsAlign: components.BubbleReactionsStart},
				"Find the bug and fix it.")
		})
		components.Bubble(components.BubbleProps{Variant: components.BubbleMuted},
			"Want me to diff yesterday's you against today's you? It's a bit embarrassing.")
	})
}

// LinkButton turns tinted bubbles into suggestion buttons, toasting on click.
func LinkButton() {
	components.ToastHost()
	thread(32, func() {
		components.Bubble(components.BubbleProps{Variant: components.BubbleMuted}, "How can I help you today?")
		components.BubbleGroup(func() {
			for _, s := range []string{"I forgot my password", "I need help with my subscription", "Something else. Talk to a human."} {
				s := s
				components.Bubble(components.BubbleProps{
					Variant: components.BubbleTinted, Align: components.BubbleEnd, Interactive: true,
					OnClick: func() { components.ToastShow("You clicked "+s, "") },
				}, s)
			}
		})
	})
}

// ghostHover is the ghost button hover fill: muted, muted/50 in dark.
func ghostHover() style.Color {
	return theme.Adaptive(func(t *theme.Tokens) style.Color {
		if t.Dark {
			return t.Muted.Alpha(0.5)
		}
		return t.Muted
	})
}

// ghostFocus is the ghost button focus ring: ring-ring/50, 3 DIP spread.
func ghostFocus() style.Attr {
	return style.FocusVisible(style.Shadow(style.BoxShadow{Spread: 3, Color: theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Ring.Alpha(0.5) })}))
}

// quickAction is the ghost xs button of the reactions row.
func quickAction(label string, onClick func()) {
	tk := theme.TokensOf()
	b := ui.ButtonBase().Style(style.Height(24), style.Padding(0, 8), style.Align(style.Center), style.Justify(style.Center), style.Radius(8), style.Cursor(style.CursorPointer), style.Background(style.Transparent), style.FontSize(12),
		style.Hover(style.Background(ghostHover())), ghostFocus()).FocusRing(false)
	b.Children(func() {
		ui.Text(label).Style(style.SingleLine(true), style.FontSize(12), style.TextColor(tk.Foreground))
	})
	b.OnClick(func() {
		onClick()
	})
}

func Reactions() {
	components.ToastHost()
	thread(48, func() {
		components.Bubble(components.BubbleProps{
			Variant: components.BubbleMuted, Align: components.BubbleEnd,
			Reactions: "👍 😮", ReactionsAlign: components.BubbleReactionsStart,
		},
			"I don't need tests, I know my code works.")
		components.Bubble(components.BubbleProps{Variant: components.BubbleMuted, Reactions: "👀 🚀 +2"},
			"Bold. Fine I'll add some tests. I'll let you know when they're done.")
		components.Bubble(components.BubbleProps{
			Align:     components.BubbleEnd,
			Reactions: "🎉 👏", ReactionsSide: components.BubbleTop, ReactionsAlign: components.BubbleReactionsStart,
		},
			"Tests passed on the first try. All 142 of them. Looking good!")
		components.Bubble(components.BubbleProps{
			Variant: components.BubbleDestructive,
			ReactionsContent: func() {
				quickAction("Yes, run it", func() {
					components.ToastShow("You clicked yes, running command...", "")
				})
			},
		},
			"Are you sure I can run this command?")
	})
}

const longText = `The accessibility review found two focus states that were visually too subtle in dark mode.

I checked the dialog, menu, and drawer paths because each one renders focusable controls inside a layered surface.

The dialog and drawer are fine. The menu needs the hover and focus tokens split so keyboard focus stays visible when the pointer is not involved.

I also recommend keeping the change in the style file instead of the primitive so the other themes can choose their own focus treatment later.`

var (
	collapsedOpen  = ui.NewSignal(false)
	collapsedHover = ui.NewSignal(false)
)

// Collapsible shows a long bubble with a show more / show less link.
func Collapsible() {
	thread(32, func() {
		components.Bubble(components.BubbleProps{Variant: components.BubbleMuted}, "How can I help you today?")
		components.Bubble(components.BubbleProps{
			Variant: components.BubbleMuted, Align: components.BubbleEnd,
			Content: func() {
				tk := theme.TokensOf()
				ui.Dynamic(func() {
					shown := longText
					label := "Show more"
					if collapsedOpen.Get() {
						label = "Show less"
					} else if len(longText) > 180 {
						shown = longText[:180] + "..."
					}
					ui.Text(shown).Style(style.FontSize(14), style.LineHeight(1.625), style.TextColor(tk.Foreground))
					// The docs' Button variant="link" with gap-1 p-0: 32 high,
					// underlined on hover, muted text and a 16px chevron, laid out
					// at the bubble's start edge.
					trigger := ui.ButtonBase().Style(style.Height(32), style.Gap(4), style.Align(style.Center), style.Justify(style.Start), style.AlignSelf(style.Start), style.Cursor(style.CursorPointer), style.Background(style.Transparent), style.Padding(0), ghostFocus()).FocusRing(false)
					trigger.Children(func() {
						ui.Text(label).Style(style.SingleLine(true), style.FontSize(14), style.TextColor(tk.MutedForeground), style.UnderlineOffset(4), style.Underline(collapsedHover))
						chev := ui.Icon(chevronDown).Style(style.FontSize(16), style.TextColor(tk.MutedForeground))
						if collapsedOpen.Get() {
							chev.Style(style.Rotate(180))
						}
					})
					trigger.OnHover(collapsedHover.Set)
					trigger.OnClick(func() {
						collapsedOpen.Set(!collapsedOpen.Peek())
					})
				})
			},
		}, "")
	})
}

// iconTrigger is the ghost icon-xs button of a reactions row: foreground
// icon, muted hover fill.
func iconTrigger(icon *ui.SVG, label string) ui.Element {
	tk := theme.TokensOf()
	b := ui.ButtonBase().Style(style.Width(24), style.Height(24), style.Align(style.Center), style.Justify(style.Center), style.Radius(8), style.Cursor(style.CursorPointer), style.Background(style.Transparent),
		style.Hover(style.Background(ghostHover())), ghostFocus()).FocusRing(false).Label(label)
	b.Children(func() {
		ui.Icon(icon).Style(style.FontSize(12), style.TextColor(tk.Foreground))
	})
	return b
}

func Tooltip() {
	thread(16, func() {
		components.Bubble(components.BubbleProps{Variant: components.BubbleSecondary}, "Did you remove the stale route?")
		components.Bubble(components.BubbleProps{
			Align: components.BubbleEnd,
			ReactionsContent: func() {
				trigger := iconTrigger(checkIcon, "Read receipt")
				components.Tooltip(trigger, "Read on Jan 5, 2026 at 4:32 PM")
			},
		},
			"Yes, removed it from the registry.")
	})
}

var popoverOpen = ui.NewSignal(false)

func Popover() {
	thread(16, func() {
		components.Bubble(components.BubbleProps{Align: components.BubbleEnd}, "Run the build script.")
		components.Bubble(components.BubbleProps{
			Variant: components.BubbleDestructive,
			ReactionsContent: func() {
				tk := theme.TokensOf()
				trigger := iconTrigger(infoIcon, "Show error details")
				components.Popover(trigger, popoverOpen, components.PopoverProps{}, func() {
					ui.Column().Style(style.Gap(2)).Children(func() {
						ui.Text("Command failed with exit code 1").Style(style.FontSize(14), style.FontWeight(500), style.TextColor(tk.Foreground))
						ui.Text("ENOENT: no such file or directory, open pnpm-lock.yaml").Style(style.FontSize(14), style.TextColor(tk.MutedForeground))
					})
				})
			},
		},
			"Failed to run the command.")
	})
}
