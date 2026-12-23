package messagescroller

import (
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo-website/catalog/internal/chattheme"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/theme"
)

func svg(d string) *ui.SVG {
	return ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">` + d + `</svg>`))
}

var (
	arrowUp     = svg(`<path d="m5 12 7-7 7 7"/><path d="M12 19V5"/>`)
	rotateCw    = svg(`<path d="M21 12a9 9 0 1 1-9-9c2.52 0 4.93 1 6.74 2.74L21 8"/><path d="M21 3v5h-5"/>`)
	plusIcon    = svg(`<path d="M5 12h14"/><path d="M12 5v14"/>`)
	chatDashed  = svg(`<path d="M10.1 2.182a10 10 0 0 1 3.8 0"/><path d="M13.9 21.818a10 10 0 0 1-3.8 0"/><path d="M17.609 3.72a10 10 0 0 1 2.69 2.7"/><path d="M2.182 13.9a10 10 0 0 1 0-3.8"/><path d="M20.28 17.61a10 10 0 0 1-2.7 2.69"/><path d="M21.818 10.1a10 10 0 0 1 0 3.8"/><path d="M3.721 6.391a10 10 0 0 1 2.7-2.69"/><path d="m6.163 21.117-2.906.85a1 1 0 0 1-1.236-1.169l.965-2.98"/>`)
	paperclip   = svg(`<path d="m21.44 11.05-9.19 9.19a6 6 0 0 1-8.49-8.49l8.57-8.57A4 4 0 1 1 18 8.84l-8.59 8.57a2 2 0 0 1-2.83-2.83l8.49-8.48"/>`)
	imageIcon   = svg(`<rect width="18" height="18" x="3" y="3" rx="2" ry="2"/><circle cx="9" cy="9" r="2"/><path d="m21 15-3.086-3.086a2 2 0 0 0-2.828 0L6 21"/>`)
	searchIcon  = svg(`<circle cx="11" cy="11" r="8"/><path d="m21 21-4.3-4.3"/>`)
	globeIcon   = svg(`<circle cx="12" cy="12" r="10"/><path d="M12 2a14.5 14.5 0 0 0 0 20 14.5 14.5 0 0 0 0-20"/><path d="M2 12h20"/>`)
	chevronDown = svg(`<path d="m6 9 6 6 6-6"/>`)
	checkIcon   = svg(`<path d="m5 12 4 4L19 6"/>`)
)

// turn is one transcript row. own marks the reader's side; the official
// scroller paints the reader muted and the assistant ghost (plain text).
type turn struct {
	id       string
	own      bool
	text     string
	sender   string
	variant  components.BubbleVariant
	hasVar   bool
	entrance string
}

func user(id, text string) turn  { return turn{id: id, own: true, text: text} }
func agent(id, text string) turn { return turn{id: id, text: text} }

func alignOf(own bool) components.BubbleAlign {
	if own {
		return components.BubbleEnd
	}
	return components.BubbleStart
}

// row draws one message: reader muted on the end, assistant ghost on the
// start, splitting blank-line paragraphs as the docs' BubbleContent.
func row(t turn) {
	tk := theme.TokensOf()
	a := components.MessageStart
	variant := components.BubbleGhost
	if t.own {
		a, variant = components.MessageEnd, components.BubbleMuted
	}
	if t.hasVar {
		variant = t.variant
	}
	components.Message(a, nil, func() {
		components.MessageContent(a, func() {
			if t.sender != "" {
				components.MessageHeader(t.sender)
			}
			paras := strings.Split(t.text, "\n\n")
			components.Bubble(components.BubbleProps{
				Variant: variant, Align: alignOf(t.own),
				Content: func() {
					ui.Column().Style(style.Gap(8), style.Width(style.Fill)).Children(func() {
						for _, p := range paras {
							ui.Text(strings.TrimSpace(p)).Style(style.FontSize(14), style.TextColor(tk.Foreground))
						}
					})
				},
			}, "")
		})
	})
}

// transcript draws the rows, gap 32 / padding 20 as cn-message-scroller-content.
func transcript(turns []turn, anchorUser bool) {
	ui.Column().Style(style.Gap(32), style.Width(style.Fill), style.Padding(20)).Children(func() {
		for _, t := range turns {
			t := t
			components.MessageScrollerItem(t.id, anchorUser && t.own, func() { row(t) })
		}
	})
}

// card is the docs' chat card: 384 wide, 560 tall, radius 24, spacing 20, a
// border-b header with an optional reset action, a flex content and footer.
func card(title, desc string, reset func(), body func(), footer func(), footerBorder bool) {
	tk := theme.TokensOf()
	ui.Column().Style(style.Width(style.Fill), style.MaxWidth(384), style.Height(560), style.Radius(24), style.Overflow(style.Clip), style.BorderWidth(1), style.BorderColor(tk.Foreground.Alpha(0.05)), style.Background(tk.Background), style.Shadow(style.BoxShadow{X: 0, Y: 1, Blur: 3, Spread: 0, Color: style.RGBA(0, 0, 0, 0.1)}, style.BoxShadow{X: 0, Y: 1, Blur: 2, Spread: -1, Color: style.RGBA(0, 0, 0, 0.1)}), style.Padding(20, 0, 20, 0), style.Gap(0)).Children(func() {
		ui.Column().Style(style.Gap(4), style.Padding(0, 20, 20, 20), style.Width(style.Fill), style.BorderColor(tk.Border), style.BorderWidth(0, 0, 1, 0)).Children(func() {
			ui.Row().Style(style.Align(style.Center), style.Width(style.Fill)).Children(func() {
				ui.Text(title).Style(style.FontSize(16), style.FontWeight(500), style.TextColor(tk.Foreground))
				if reset != nil {
					ui.Row().Style(style.Grow(1), style.Justify(style.End)).Children(reset)
				}
			})
			if desc != "" {
				ui.Text(desc).Style(style.FontSize(14), style.TextColor(tk.MutedForeground))
			}
		})
		ui.Column().Style(style.Grow(1), style.Width(style.Fill), style.MinHeight(0)).Children(body)
		if footer != nil {
			f := ui.Column().Style(style.Gap(8), style.Padding(0, 20, 0, 20), style.Width(style.Fill))
			if footerBorder {
				f.Style(style.PaddingTop(20), style.BorderWidth(1, 0, 0, 0), style.BorderColor(tk.Border))
			}
			f.Children(footer)
		}
	})
}

func resetButton(disabled bool, onClick func()) {
	components.Button("", components.ButtonProps{Variant: components.ButtonOutline, Size: components.ButtonSizeIcon, Icon: rotateCw, Title: "Reset", Disabled: disabled}).Style(style.Radius(999)).OnClick(onClick)
}

// roleToggle matches the Rhea toggle group's individual, separated pills.
func roleToggle(on *ui.Signal[bool], label string) ui.Element {
	tk := theme.TokensOf()
	e := ui.ToggleBase(on).Style(
		style.Height(32), style.Padding(0, 10, 0, 10), style.Radius(999), style.Cursor(style.CursorPointer),
		style.TextColor(tk.Foreground),
		style.Background(func() style.Color {
			if on.Get() {
				return tk.Muted
			}
			return style.Transparent
		}),
		style.Hover(style.Background(tk.Muted.Alpha(0.5))),
		style.FocusVisible(style.BorderWidth(1), style.BorderColor(tk.Ring), style.Shadow(style.BoxShadow{X: 0, Y: 0, Blur: 0, Spread: 3, Color: tk.Ring.Alpha(0.3)})),
	).FocusRing(false)
	e.Children(func() { ui.Text(label).Style(style.FontSize(14), style.FontWeight(500)) })
	return e
}

// positionTabs fills the footer and gives every option an equal share.
func positionTabs(selected *ui.Signal[int]) {
	tk := theme.TokensOf()
	labels := []string{"start", "end", "last-anchor"}
	tabs := ui.TabsBase(selected)
	tabs.List.Style(style.Width(style.Fill), style.Height(32), style.Padding(3), style.Gap(2), style.Radius(999), style.Background(tk.Muted))
	tabs.List.Children(func() {
		for i, label := range labels {
			i := i
			tab := tabs.Tab().Style(style.Grow(1), style.Basis(0), style.MinWidth(0), style.Height(26), style.Align(style.Center), style.Justify(style.Center), style.Radius(999), style.Cursor(style.CursorPointer))
			fg := tk.MutedForeground
			if i == selected.Get() {
				tab.Style(style.Background(tk.Background), style.Shadow(style.BoxShadow{Y: 1, Blur: 3, Color: style.RGBA(0, 0, 0, 0.1)}))
				fg = tk.Foreground
			}
			tab.Children(func() {
				ui.Text(label).Style(style.SingleLine(true), style.FontSize(14), style.FontWeight(500), style.TextColor(fg))
			})
		}
	})
}

// animationSelect uses the Rhea select's pill trigger and rounded option list.
func animationSelect(selected *ui.Signal[string]) {
	tk := theme.TokensOf()
	sel := ui.SelectBase(selected)
	trigger := sel.Trigger.Style(
		style.Height(32), style.PaddingX(12), style.Gap(6), style.Radius(999),
		style.BorderWidth(1), style.BorderColor(style.Transparent), style.Background(tk.Input.Alpha(0.5)),
		style.Cursor(style.CursorPointer),
		style.FocusVisible(style.BorderWidth(1), style.BorderColor(tk.Ring), style.Shadow(style.BoxShadow{X: 0, Y: 0, Blur: 0, Spread: 3, Color: tk.Ring.Alpha(0.3)})),
	).FocusRing(false).Label("Animation preset")
	trigger.Children(func() {
		ui.Text(selected.Get()).Style(style.SingleLine(true), style.FontSize(14), style.TextColor(tk.Foreground))
		ui.Icon(chevronDown).Style(style.FontSize(16), style.TextColor(tk.MutedForeground))
	})
	sel.Popup(func(panel ui.Element) {
		panel.Style(
			style.Padding(4), style.Radius(16), style.Overflow(style.Clip),
			style.Background(tk.Popover), style.BorderWidth(1), style.BorderColor(tk.Foreground.Alpha(0.05)),
			style.Shadow(style.BoxShadow{Y: 4, Blur: 6, Spread: -1, Color: style.RGBA(0, 0, 0, 0.1)}),
		)
		panel.Children(func() {
			ui.Column().Style(style.MinWidth(136)).Children(func() {
				for _, opt := range animPresets {
					opt := opt
					item := sel.Item(opt).Style(style.Height(28), style.PaddingX(8), style.Gap(8), style.Radius(12), style.Cursor(style.CursorPointer),
						style.Hover(style.Background(tk.Accent)))
					item.Children(func() {
						ui.Text(opt).Style(style.SingleLine(true), style.FontSize(14), style.TextColor(tk.Foreground), style.Grow(1))
						if opt == selected.Get() {
							ui.Icon(checkIcon).Style(style.FontSize(16), style.TextColor(tk.Foreground))
						}
					})
				}
			})
		})
	})
}

func caption(text string) {
	ui.Row().Style(style.Width(style.Fill), style.Justify(style.Center)).Children(func() {
		ui.Text(text).Style(style.FontSize(12), style.TextColor(theme.TokensOf().MutedForeground), style.MaxLines(2))
	})
}

func emptyState(title, desc string) {
	components.EmptyRoot(func() {
		components.EmptyHeader(func() {
			components.EmptyMedia(components.EmptyMediaIcon, func() {
				ui.Icon(chatDashed).Style(style.FontSize(20))
			}).Style(style.Width(40), style.Height(40), style.Radius(12))
			components.EmptyTitle(title).Style(style.FontSize(18))
			components.EmptyDescription(desc)
		})
	}).Style(style.Height(style.Fill), style.Padding(48))
}

// composer is the read-only prompt preview + send row, as the docs' InputGroup
// footer: a preview of the next scripted message and a block-end addon.
func composer(next string, busy, canSend bool, onSend func(), extra func()) {
	tk := theme.TokensOf()
	bg := theme.Adaptive(func(t *theme.Tokens) style.Color {
		if t.Dark {
			return theme.Over(t.Background, t.Input.Alpha(0.3))
		}
		return style.Transparent
	})
	ui.Column().Style(style.Width(style.Fill), style.Radius(tk.Radius), style.BorderWidth(1), style.BorderColor(tk.Input), style.Background(bg)).Children(func() {
		preview := ui.Column().Style(style.Width(style.Fill), style.Height(56), style.Padding(10, 12), style.Justify(style.Center))
		label := next
		if next == "" {
			label = "No messages queued. Reset the conversation."
		}
		preview.Children(func() {
			t := ui.Text(label).Style(style.FontSize(14), style.MaxLines(2))
			if next == "" {
				t.Style(style.TextColor(tk.MutedForeground))
			} else if busy {
				t.Style(ui.LiveOpacity(0.6))
			}
		})
		ui.Row().Style(style.Align(style.Center), style.Gap(8), style.Padding(8, 10), style.Width(style.Fill)).Children(func() {
			plusMenu()
			if extra != nil {
				extra()
			}
			ui.Row().Style(style.Grow(1), style.Justify(style.End)).Children(func() {
				components.Button("", components.ButtonProps{Size: components.ButtonSizeIconSM, Icon: arrowUp, Title: "Send", Disabled: !canSend || busy}).Style(style.Radius(999)).OnClick(onSend)
			})
		})
	})
}

func plusMenu() {
	trigger := components.Button("", components.ButtonProps{Variant: components.ButtonOutline, Size: components.ButtonSizeIconSM, Icon: plusIcon, Title: "Add files"}).Style(style.Radius(999))
	open := ui.NewSignal(false)
	components.DropdownMenu(trigger, open, components.DropdownMenuProps{Width: 176}, func() {
		components.DropdownMenuItem("Add Photos & Files", components.DropdownMenuItemProps{Icon: paperclip}).OnClick(func() {
			open.Set(false)
		})
		components.DropdownMenuSeparator()
		components.DropdownMenuItem("Create Image", components.DropdownMenuItemProps{Icon: imageIcon}).OnClick(func() {
			open.Set(false)
		})
		components.DropdownMenuItem("Deep Research", components.DropdownMenuItemProps{Icon: searchIcon}).OnClick(func() {
			open.Set(false)
		})
		components.DropdownMenuItem("Web Search", components.DropdownMenuItemProps{Icon: globeIcon}).OnClick(func() {
			open.Set(false)
		})
	})
}

// ---- scripted chat engine (demo / previous-context / streaming / animation) ----

type scriptMsg struct {
	own  bool
	text string
}

// chatState is the scripted conversation. It keeps plain fields and reports
// every change through rev: a count signal the scroller follows and the view
// rebuilds from. gen changes when the feed itself is replaced.
type chatState struct {
	script  []scriptMsg
	initial int
	turns   []turn
	feed    *ui.ScrollState
	next    int
	waiting bool
	stream  bool
	// full holds the reply as runes so streaming never splits a multi-byte
	// character mid-frame.
	full   []rune
	shown  int
	timer  time.Time
	seq    int
	preset *ui.Signal[string]
	rev    *ui.Signal[int]
	loop   *ui.FrameLoop
}

func (st *chatState) append(m scriptMsg) {
	st.seq++
	id := "m" + strconv.Itoa(st.seq)
	t := agent(id, m.text)
	if m.own {
		t = user(id, m.text)
		t.entrance = st.preset.Get()
	}
	st.turns = append(st.turns, t)
}

func (st *chatState) bump() {
	st.rev.Set(len(st.turns)*1000 + st.shown)
}

func (st *chatState) reset() {
	components.MessageScrollerRelease(st.feed)
	st.feed = ui.NewScrollState()
	st.turns = nil
	st.next = 0
	st.waiting, st.stream = false, false
	st.shown = 0
	for i := 0; i < st.initial && i < len(st.script); i++ {
		st.append(st.script[i])
		st.next = i + 1
	}
	st.bump()
}

func (st *chatState) busy() bool    { return st.waiting || st.stream }
func (st *chatState) canSend() bool { return st.next < len(st.script) && !st.busy() }
func (st *chatState) nextText() string {
	if st.next < len(st.script) {
		return st.script[st.next].text
	}
	return ""
}

func (st *chatState) send(now time.Time) {
	if !st.canSend() {
		return
	}
	st.append(st.script[st.next])
	st.next++
	if st.next < len(st.script) {
		st.full = []rune(st.script[st.next].text)
		st.next++
		st.waiting = true
		st.timer = now.Add(350 * time.Millisecond)
	}
	st.bump()
	if st.loop != nil {
		st.loop.Start()
	}
}

// step advances the scripted timers and reports any change to the view.
func (st *chatState) step(now time.Time) {
	changed := false
	if st.waiting && now.After(st.timer) {
		st.waiting = false
		st.stream = true
		st.shown = 0
		st.append(scriptMsg{own: false, text: ""})
		st.timer = now
		changed = true
	}
	if st.stream && now.After(st.timer) {
		st.shown += 4
		if st.shown >= len(st.full) {
			st.shown = len(st.full)
			st.stream = false
		}
		st.turns[len(st.turns)-1].text = string(st.full[:st.shown])
		st.timer = now.Add(20 * time.Millisecond)
		changed = true
	}
	if changed {
		st.bump()
	}
}

// tick starts the frame loop that drives the scripted timers while busy.
func (st *chatState) tick() {
	st.loop = ui.OnFrame(func(f ui.Frame) bool {
		st.step(f.Now)
		return st.busy()
	})
}

var scrollScript = []scriptMsg{
	{true, "I'm building a chat for our app and the scroll behavior is driving me nuts. Every time the AI streams a reply, the whole thread jumps around."},
	{false, "That's the classic streaming scroll problem. Wrap your message list in `MessageScroller` and turn on `autoScroll` — the viewport pins to the bottom as tokens arrive, so users always see the latest text land in place.\n\nThe important part: it only auto-scrolls while the reader is already at the bottom. The moment they scroll up to read something earlier, auto-scroll backs off and their position is preserved. You get smooth streaming without fighting the user's intent."},
	{true, "Okay, but when someone sends a new message the view still feels jarring — like the whole conversation reloads from the top."},
	{false, "MessageScrollerItem fixes that with turn anchoring. Set `scrollAnchor` on the turn that should settle near the top instead of blindly snapping to the document bottom.\n\nIt also leaves a small peek of the previous exchange visible above the anchor, so context isn't lost. The reply starts in view without that disorienting jump you get from a plain overflow container."},
	{true, "And if they've scrolled up to re-read an older answer? I don't want to yank them back down."},
	{false, "You won't. Auto-scroll only runs when the viewport is already pinned to the bottom, so scrolling up is a deliberate opt-out — their place in the thread stays put even as new tokens keep arriving below.\n\nWhen there is content they haven't seen yet, `MessageScrollerButton` appears at the bottom of the viewport. One tap jumps them back to the newest message and re-engages auto-scroll. Same pattern as Slack or iMessage: quiet when you're caught up, helpful when you're not."},
	{true, "Last one — does this work with assistive tech?"},
	{false, "The MyGo jump-to-end control has an accessible label. Platform accessibility support depends on the MyGo runtime and host.\n\nThe web component also provides a labelled scroll region and live-region announcements; those browser-specific semantics should not be assumed for this native preview."},
}

func newChat(script []scriptMsg, initial int) *chatState {
	st := &chatState{
		script: script, initial: initial,
		feed:   ui.NewScrollState(),
		preset: ui.NewSignal(""),
		rev:    ui.NewSignal(0),
	}
	st.reset()
	return st
}

var demoChat = newChat(scrollScript, 0)

// scroller draws the feed for st, following rev, or an empty state while no
// turn has been sent.
func scroller(st *chatState, props components.MessageScrollerProps, anchorUser bool, empty func()) {
	ui.Show(func() bool {
		_ = st.rev.Get()
		return len(st.turns) > 0
	}, func() {
		components.MessageScrollerWith(st.feed, props, func() {
			ui.Dynamic(func() {
				_ = st.rev.Get()
				transcript(st.turns, anchorUser)
			})
		})
	}, empty)
}

func Demo() {
	demoChat.tick()
	chattheme.With(func() {
		ui.Column().Style(style.Gap(16)).Children(func() {
			card("New Chat", "How can I help you today?",
				func() {
					ui.Dynamic(func() {
						_ = demoChat.rev.Get()
						resetButton(demoChat.busy() || len(demoChat.turns) == 0, demoChat.reset)
					})
				},
				func() {
					scroller(demoChat, components.MessageScrollerProps{Count: demoChat.rev, PreserveOnPrepend: true}, true, func() {
						emptyState("Morning, shadcn!", "What are we working on today? Press send to start a new conversation")
					})
				},
				func() {
					ui.Dynamic(func() {
						_ = demoChat.rev.Get()
						composer(demoChat.nextText(), demoChat.busy(), demoChat.canSend(), func() { demoChat.send(ui.Current().Now()) }, nil)
					})
				}, false)
			caption("Demo is read only. Press send to send messages.")
		})
	})
}

var anchorScript = []scriptMsg{
	{true, "Can you show me how anchoring behaves when a new prompt starts the turn?"},
	{false, "Append the user prompt first, then append the assistant response. With User selected, the prompt settles near the top and the assistant response fills in below it."},
	{true, "What changes when assistant messages are the anchor?"},
	{false, "Now each assistant response is the item `MessageScroller` keeps in view. This is useful when the reply is the moment you want readers to land on after each turn."},
	{true, "Can I switch roles and keep adding turns?"},
	{false, "Yes. The next appended message with the selected role becomes the anchor, so you can compare user and assistant anchoring without resetting the demo."},
}

var (
	anchorTurns  []turn
	anchorFeed   = ui.NewScrollState()
	anchorOnUser = ui.NewSignal(true)
	anchorIdx    int
	anchorSeq    int
	anchorRev    = ui.NewSignal(0)
	anchorGen    = ui.NewSignal(0)
)

func anchorReset() {
	components.MessageScrollerRelease(anchorFeed)
	anchorFeed = ui.NewScrollState()
	anchorTurns, anchorIdx = nil, 0
	anchorRev.Set(0)
	anchorGen.Update(func(n int) int { return n + 1 })
}

func Anchoring() {
	chattheme.With(func() {
		ui.Column().Style(style.Gap(16), style.Align(style.Center)).Children(func() {
			card("Anchoring Turns", "Choose which role settles near the top edge.",
				func() {
					ui.Dynamic(func() {
						_ = anchorRev.Get()
						resetButton(len(anchorTurns) == 0, anchorReset)
					})
				},
				func() {
					ui.Dynamic(func() {
						_ = anchorGen.Get()
						ui.Show(func() bool {
							_ = anchorRev.Get()
							return len(anchorTurns) > 0
						}, func() {
							feed := anchorFeed
							components.MessageScrollerWith(feed, components.MessageScrollerProps{Count: anchorRev, Peek: 64}, func() {
								ui.Dynamic(func() {
									_ = anchorRev.Get()
									ui.Column().Style(style.Gap(32), style.Width(style.Fill), style.Padding(20)).Children(func() {
										for _, t := range anchorTurns {
											t := t
											components.MessageScrollerItem(t.id, t.own == anchorOnUser.Get(), func() { row(t) })
										}
									})
								})
							})
						}, func() {
							emptyState("No anchored messages yet", "Send the first message to see the selected role anchor.")
						})
					})
				},
				func() {
					ui.Dynamic(func() {
						_ = anchorRev.Get()
						anchorOn := anchorOnUser.Get()
						ui.Row().Style(style.Align(style.Center), style.Width(style.Fill)).Children(func() {
							ui.Row().Style(style.Gap(8)).Children(func() {
								userOn := ui.NewSignal(anchorOn)
								roleToggle(userOn, "User").OnClick(func() {
									if !anchorOn {
										anchorOnUser.Set(true)
										anchorReset()
									} else {
										userOn.Set(true)
									}
								})
								asstOn := ui.NewSignal(!anchorOn)
								roleToggle(asstOn, "Assistant").OnClick(func() {
									if anchorOn {
										anchorOnUser.Set(false)
										anchorReset()
									} else {
										asstOn.Set(true)
									}
								})
							})
							ui.Row().Style(style.Grow(1), style.Justify(style.End)).Children(func() {
								components.Button("", components.ButtonProps{Size: components.ButtonSizeIcon, Icon: arrowUp, Title: "Send Message", Disabled: anchorIdx >= len(anchorScript)}).Style(style.Radius(999)).OnClick(func() {
									m := anchorScript[anchorIdx]
									anchorIdx++
									anchorSeq++
									id := "a" + strconv.Itoa(anchorSeq)
									t := agent(id, m.text)
									if m.own {
										t = user(id, m.text)
									}
									anchorTurns = append(anchorTurns, t)
									anchorRev.Update(func(n int) int { return n + 1 })
								})
							})
						})
					})
				}, false)
			caption("Toggle the anchor role, then send messages to compare where turns settle.")
		})
	})
}

var (
	groupTurns = []turn{
		{id: "g1", own: true, text: "@mary, the astrophage line keeps matching Venus energy output. Can you check my math?"},
		{id: "g2", sender: "Mary (Agent)", text: "Yes. Confirmed. The curve points to a microorganism harvesting stellar energy and breeding near carbon dioxide. If @rocky agrees, this is the clue we need."},
		{id: "g3", own: true, text: "ping @rocky"},
	}
	groupFeed  = ui.NewScrollState()
	groupStage = ui.NewSignal(0)
	groupRev   = ui.NewSignal(0)
	groupGen   = ui.NewSignal(0)
)

func groupReset() {
	components.MessageScrollerRelease(groupFeed)
	groupFeed = ui.NewScrollState()
	groupStage.Set(0)
	groupRev.Update(func(n int) int { return n + 1 })
	groupGen.Update(func(n int) int { return n + 1 })
}

func GroupChat() {
	chattheme.With(func() {
		ui.Column().Style(style.Gap(16), style.Align(style.Center)).Children(func() {
			card("Group Chat", "A group chat with several participants and an assistant. The Marker is marked as a turn.",
				func() {
					ui.Dynamic(func() {
						resetButton(groupStage.Get() == 0, groupReset)
					})
				},
				func() {
					ui.Dynamic(func() {
						_ = groupGen.Get()
						components.MessageScrollerWith(groupFeed, components.MessageScrollerProps{Count: groupRev, Peek: 64}, func() {
							ui.Dynamic(func() {
								_ = groupRev.Get()
								stage := groupStage.Get()
								ui.Column().Style(style.Gap(32), style.Width(style.Fill), style.Padding(20)).Children(func() {
									for _, t := range groupTurns {
										t := t
										components.MessageScrollerItem(t.id, t.id == "g3", func() { row(t) })
									}
									if stage >= 1 {
										components.MessageScrollerItem("rocky-joined", true, func() {
											components.Marker(components.MarkerSeparator, func() {
												components.MarkerContent("Rocky has joined the chat")
											})
										})
									}
									if stage >= 2 {
										components.MessageScrollerItem("g5", false, func() {
											row(turn{id: "g5", sender: "Rocky", text: "Amaze. Astrophage eats light, makes heat, goes to carbon dioxide. Rocky has fuel model. Grace is smart.", variant: components.BubbleTinted, hasVar: true})
										})
									}
								})
							})
						})
					})
				},
				func() {
					ui.Dynamic(func() {
						_ = groupRev.Get()
						stage := groupStage.Get()
						label := "Add Rocky"
						if stage == 1 {
							label = "Send Message as Rocky"
						}
						components.Button(label, components.ButtonProps{Variant: components.ButtonSecondary, Disabled: stage >= 2}).Style(style.Radius(999)).OnClick(func() {
							groupStage.Update(func(n int) int { return min(n+1, 2) })
							groupRev.Update(func(n int) int { return n + 1 })
						})
						note := "This will create a marker and make it the anchor"
						if stage == 1 {
							note = "Now send Rocky's reply into the conversation"
						}
						ui.Row().Style(style.Width(style.Fill), style.Justify(style.Center)).Children(func() {
							ui.Text(note).Style(style.FontSize(12), style.TextColor(theme.TokensOf().MutedForeground))
						})
					})
				}, true)
			caption("When a user joins, a marker is created. scrollAnchor on the marker marks it as the next turn")
		})
	})
}

var (
	peekChat = newChat(scrollScript, 2)
	peekVal  = ui.NewSignal(64.0)
)

func PreviousContext() {
	peekChat.tick()
	chattheme.With(func() {
		ui.Column().Style(style.Gap(16)).Children(func() {
			card("Keeping Context Visible", "New turns keep part of the previous reply in view.",
				func() {
					ui.Dynamic(func() {
						_ = peekChat.rev.Get()
						resetButton(peekChat.busy(), func() {
							peekChat.reset()
							peekVal.Set(64)
						})
					})
				},
				func() {
					ui.Dynamic(func() {
						peek := float32(peekVal.Get())
						feed := peekChat.feed
						components.MessageScrollerWith(feed, components.MessageScrollerProps{
							Count: peekChat.rev, Peek: peek, PreserveOnPrepend: true,
						}, func() {
							ui.Dynamic(func() {
								_ = peekChat.rev.Get()
								transcript(peekChat.turns, true)
							})
						})
					})
				},
				func() {
					ui.Dynamic(func() {
						_ = peekChat.rev.Get()
						composer(peekChat.nextText(), peekChat.busy(), peekChat.canSend(), func() { peekChat.send(ui.Current().Now()) }, func() {
							ui.Row().Style(style.Align(style.Center), style.Gap(8), style.Width(112)).Children(func() {
								ui.Text(strconv.Itoa(int(peekVal.Get()))+"px").Style(style.FontSize(12), style.TextColor(theme.TokensOf().MutedForeground))
								components.Slider(peekVal, 64, 128, components.SliderProps{Title: "Previous context peek", Disabled: peekChat.busy()}).Style(style.Grow(1))
							})
						})
					})
				}, false)
			caption("Adjust the slider and send. Observe the previous message peak")
		})
	})
}

var streamChat = newChat(scrollScript, 0)

func Streaming() {
	streamChat.tick()
	chattheme.With(func() {
		ui.Column().Style(style.Gap(16)).Children(func() {
			card("Streaming Messages", "Auto-scroll follows the live edge of the conversation.",
				func() {
					ui.Dynamic(func() {
						_ = streamChat.rev.Get()
						resetButton(streamChat.busy() || len(streamChat.turns) == 0, streamChat.reset)
					})
				},
				func() {
					scroller(streamChat, components.MessageScrollerProps{Count: streamChat.rev, AutoScroll: true, PreserveOnPrepend: true}, true, func() {
						emptyState("Ready to Stream", "Press send to stream a scripted launch summary.")
					})
				},
				func() {
					ui.Dynamic(func() {
						_ = streamChat.rev.Get()
						composer(streamChat.nextText(), streamChat.busy(), streamChat.canSend(), func() { streamChat.send(ui.Current().Now()) }, nil)
					})
				}, false)
			caption("Streaming is simulated. `autoScroll` is enabled.")
		})
	})
}

var openTurns = []turn{
	user("open-1", "This is the first message the user sent in the conversation."),
	agent("open-2", "Workspace creation rose 8%, but first invite completion only rose 2%."),
	user("open-3", "This is the last message the user sent in the conversation."),
	agent("open-4", "Start with the invite step. Teams are creating workspaces but waiting to add collaborators.\n\nRecommended follow-up:\n\n1. Compare invite drop-off by account size.\n2. Check whether users who skip invites still return within 24 hours.\n3. Review the empty-state copy on the first project screen.\n4. Segment activation by template, since template users may not need invites right away.\n\nIf that pattern holds, the next experiment should make collaboration useful earlier instead of prompting for invites harder."),
}

var (
	openFeed = ui.NewScrollState()
	openPos  = ui.NewSignal(2)
)

// openingSession names the latest OpeningPosition view, so watches left by
// test windows that a later test replaced do not touch the shared state.
var openingSession int

func OpeningPosition() {
	openingSession++
	session := openingSession
	gen := ui.NewSignal(0)
	started := false
	ui.Watch(func() int { return openPos.Get() }, func(pos, prev int) {
		if session != openingSession {
			return
		}
		if started && pos != prev {
			components.MessageScrollerRelease(openFeed)
			openFeed = ui.NewScrollState()
			gen.Update(func(n int) int { return n + 1 })
		}
		started = true
	})
	chattheme.With(func() {
		ui.Column().Style(style.Gap(16), style.Align(style.Center)).Children(func() {
			card("Opening Position", "Choose where a saved transcript opens.", nil,
				func() {
					ui.Dynamic(func() {
						if session != openingSession {
							return
						}
						_ = gen.Get()
						pos := components.MessageScrollerLastAnchor
						switch openPos.Get() {
						case 0:
							pos = components.MessageScrollerStart
						case 1:
							pos = components.MessageScrollerEnd
						}
						feed := openFeed
						components.MessageScrollerWith(feed, components.MessageScrollerProps{Count: ui.NewSignal(len(openTurns)), Default: pos}, func() {
							transcript(openTurns, true)
						})
					})
				},
				func() {
					ui.Dynamic(func() {
						positionTabs(openPos)
					})
				}, true)
			caption("Toggle the defaultScrollPosition to see where the transcript starts when you open the thread")
		})
	})
}

var histScript = []scriptMsg{
	{true, "Can you summarize the incident channel?"},
	{false, "The first alert was a delayed export job. It started backing up around 09:42 UTC and triggered the warning once the retry queue crossed the threshold.\n\nNo customer-facing checkout paths were affected, but exports for larger workspaces were running about 12 minutes behind."},
	{true, "Was checkout affected?"},
	{false, "No checkout errors were reported. Payment authorization, order creation, and confirmation emails stayed inside their normal latency bands.\n\nThe only elevated metric was export queue depth, which maps to analytics downloads instead of checkout."},
	{true, "What changed in the last deploy?"},
	{false, "Only the export queue worker changed. The deploy moved large CSV jobs onto the shared retry policy, which made each failed attempt hold a worker slot longer than before.\n\nThe app deploy did not include checkout, pricing, or billing API changes."},
	{true, "Do we need to roll back?"},
	{false, "Not yet. Queue depth is recovering after we reduced retry concurrency, and the oldest pending job is now under five minutes old.\n\nKeep rollback ready if the queue starts climbing again, but the current trend points toward recovery."},
	{true, "Keep watching for customer-visible issues."},
	{false, "I will watch the queue and support tags for another 15 minutes. I am tracking export failures, delayed download requests, and any support thread that mentions missing reports.\n\nIf those stay quiet through the next batch window, we can close this as an internal degradation."},
}

var (
	histAll     []turn
	histVisible = ui.NewSignal(5)
	histFeed    = ui.NewScrollState()
	histRev     = ui.NewSignal(0)
	histGen     = ui.NewSignal(0)
)

func histInit() {
	if histAll == nil {
		for i, m := range histScript {
			id := "h" + strconv.Itoa(i)
			t := agent(id, m.text)
			if m.own {
				t = user(id, m.text)
			}
			histAll = append(histAll, t)
		}
	}
}

func LoadHistory() {
	histInit()
	chattheme.With(func() {
		ui.Column().Style(style.Gap(16)).Children(func() {
			card("Load History", "Prepended messages keep your place.",
				func() {
					ui.Dynamic(func() {
						resetButton(histVisible.Get() == 5, func() {
							components.MessageScrollerRelease(histFeed)
							histFeed = ui.NewScrollState()
							histVisible.Set(5)
							histRev.Update(func(n int) int { return n + 1 })
							histGen.Update(func(n int) int { return n + 1 })
						})
					})
				},
				func() {
					ui.Dynamic(func() {
						_ = histGen.Get()
						feed := histFeed
						components.MessageScrollerWith(feed, components.MessageScrollerProps{
							Count: histRev, PreserveOnPrepend: true, Default: components.MessageScrollerEnd,
						}, func() {
							ui.Dynamic(func() {
								_ = histRev.Get()
								visible := histAll[max(0, len(histAll)-histVisible.Get()):]
								ui.Column().Style(style.Gap(32), style.Width(style.Fill), style.Padding(20)).Children(func() {
									for _, t := range visible {
										t := t
										components.MessageScrollerItem(t.id, false, func() { row(t) })
									}
									components.MessageScrollerItem("end-marker", false, func() {
										components.Marker(components.MarkerSeparator, func() {
											components.MarkerContent("End of Conversation")
										})
									})
								})
							})
						})
					})
				},
				func() {
					ui.Dynamic(func() {
						_ = histRev.Get()
						canLoad := histVisible.Get() < len(histAll)
						label := "Load History"
						if !canLoad {
							label = "History Loaded"
						}
						components.Button(label, components.ButtonProps{Variant: components.ButtonSecondary, Disabled: !canLoad}).Style(style.Radius(999)).OnClick(func() {
							histVisible.Set(len(histAll))
							histRev.Update(func(n int) int { return n + 1 })
							components.ToastShow("History loaded", "Scroll up to see earlier messages.")
						})
						ui.Row().Style(style.Width(style.Fill), style.Justify(style.Center)).Children(func() {
							ui.Text("Restore earlier messages while keeping your place.").Style(style.FontSize(12), style.TextColor(theme.TokensOf().MutedForeground))
						})
					})
				}, true)
			caption("Click Load History to load the entire conversation")
			components.ToastHost()
		})
	})
}

var animScript = []scriptMsg{
	{true, "Can user messages pop in like iMessage without breaking anchoring?"},
	{false, "Yes. Animate the user row with transform and opacity, and let the assistant response stream normally below it.\n\nThat keeps the row measurement predictable while still giving the newly sent bubble a more tactile entrance."},
	{true, "What makes the animation feel more like iMessage?"},
	{false, "Use a quick spring from the trailing edge: a little scale, a small upward move, and no layout animation.\n\nThe bubble feels tactile, but the measured row stays predictable, so anchoring and auto-scroll do not have to fight a changing layout."},
	{true, "Can I switch between presets while testing the same thread?"},
	{false, "Yes. Keep the conversation in place while you change the preset, then send the next message to compare the new entrance against the same context.\n\nThat makes it easier to judge the difference between a subtle fade, a snappy pop, and a more dramatic 3D tilt without rebuilding the scenario each time."},
}

var (
	animPresets = []string{"Fade", "Slide Up", "Slide Side", "Pop", "Spring Bounce", "Blur Fade", "Scale Fade"}
	animChat    = func() *chatState {
		st := newChat(animScript, 0)
		st.preset.Set("Fade")
		return st
	}()
	animProgress = map[string]*ui.Animated{}
)

// entranceProgress keeps one play per message, so rebuilding the transcript
// while a reply streams never replays an entrance.
func entranceProgress(id string) *ui.Animated {
	if p, ok := animProgress[id]; ok {
		return p
	}
	p := ui.Keyframes([]ui.Keyframe{
		{At: 0, Value: 0},
		{At: 260 * time.Millisecond, Value: 1, Ease: ui.EaseOut},
	})
	animProgress[id] = p
	return p
}

// entranceTransform keeps row measurement stable while the message enters.
func entranceTransform(preset string, progress float32) (x, y, scale float32) {
	left := 1 - progress
	scale = 1
	switch preset {
	case "Slide Up":
		y = 10 * left
	case "Slide Side":
		x = 18 * left
	case "Pop":
		y, scale = 6*left, 1-0.06*left
	case "Spring Bounce":
		y = 12 * left * float32(math.Cos(float64(progress)*math.Pi*1.5))
		scale = 1 - 0.04*left
	case "Blur Fade":
		y = 6 * left
	case "Scale Fade":
		scale = 1 - 0.02*left
	}
	return
}

func Animation() {
	animChat.tick()
	chattheme.With(func() {
		ui.Column().Style(style.Gap(16)).Children(func() {
			card("Animation", "Choose how user messages are animated when they are added to the conversation.",
				func() {
					ui.Dynamic(func() {
						_ = animChat.rev.Get()
						resetButton(animChat.busy() || len(animChat.turns) == 0, func() {
							animProgress = map[string]*ui.Animated{}
							animChat.reset()
						})
					})
				},
				func() {
					ui.Show(func() bool {
						_ = animChat.rev.Get()
						return len(animChat.turns) > 0
					}, func() {
						components.MessageScrollerWith(animChat.feed, components.MessageScrollerProps{
							Count: animChat.rev, PreserveOnPrepend: true,
						}, func() {
							ui.Column().Style(style.Gap(32), style.Width(style.Fill), style.Padding(20)).Children(func() {
								ui.Dynamic(func() {
									_ = animChat.rev.Get()
									for _, t := range animChat.turns {
										t := t
										components.MessageScrollerItem(t.id, t.own, func() {
											wrap := ui.Column().Style(style.Width(style.Fill))
											if t.own && t.entrance != "" {
												p := entranceProgress(t.id)
												wrap.Style(
													ui.LivePose(func() style.Transform {
														x, y, scale := entranceTransform(t.entrance, p.Get())
														return style.Transform{X: x, Y: y, Scale: scale}
													}),
													ui.LiveOpacity(p),
												)
												if t.entrance == "Blur Fade" {
													wrap.Style(style.Blur(func() float32 { return 4 * (1 - p.Get()) }))
												}
											}
											wrap.Children(func() { row(t) })
										})
									}
								})
							})
						})
					}, func() {
						emptyState("No Messages Yet", "Click the button below to send the first message.")
					})
				},
				func() {
					ui.Dynamic(func() {
						_ = animChat.rev.Get()
						animationSelect(animChat.preset)
						ui.Row().Style(style.Grow(1), style.Justify(style.End)).Children(func() {
							components.Button("", components.ButtonProps{Size: components.ButtonSizeIcon, Icon: arrowUp, Title: "Send Message", Disabled: !animChat.canSend()}).Style(style.Radius(999)).OnClick(func() {
								animChat.send(ui.Current().Now())
							})
						})
					})
				}, true)
			caption("Select an animation then click send to see it in action.")
		})
	})
}

var cmdTurns = []turn{
	user("command-activation", "We're seeing activation dip after workspace creation. Can you help me find the likely step?"),
	agent("cmd-a1", "The sharpest drop is between creating the workspace and inviting the first teammate.\n\nWorkspace creation is still healthy, but the invite step is where users pause. That suggests the product is asking for collaboration before the user has enough confidence in the workspace."),
	user("command-compare", "What should I compare before we change the onboarding flow?"),
	agent("cmd-a2", "Compare three cohorts:\n\n1. Users who choose a template before inviting teammates.\n2. Users who start from a blank workspace.\n3. Users who skip invites and return within 24 hours.\n\nIf template users invite faster, the fix is probably better first-run guidance rather than a louder invite prompt."),
	user("command-experiment", "Can you turn that into an experiment?"),
	agent("cmd-a3", "Yes. Create a variant that shows a short checklist after workspace creation:\n\n- Pick a template.\n- Add one project detail.\n- Invite a teammate when the workspace has context.\n\nMeasure first invite completion, 24-hour return rate, and whether teams create a second project."),
	user("command-risk", "What's the risk if we delay the invite prompt?"),
	agent("cmd-a4", "The main risk is reducing team creation for accounts that already know who they want to invite.\n\nTo protect that path, keep the invite action visible in the header and only change the primary empty-state guidance. That gives confident teams a direct route without forcing uncertain users through the invite step too early."),
}

var cmdFeed = ui.NewScrollState()

func trim42(s string) string {
	if len(s) > 42 {
		return s[:39] + "..."
	}
	return s
}

func Commands() {
	chattheme.With(func() {
		ui.Column().Style(style.Gap(16)).Children(func() {
			card("Commands", "Drive the transcript from outside.",
				func() {
					trigger := components.Button("Jump to...", components.ButtonProps{Variant: components.ButtonSecondary, Size: components.ButtonSizeSM}).Style(style.Radius(999))
					open := ui.NewSignal(false)
					components.DropdownMenu(trigger, open, components.DropdownMenuProps{Width: 256, AlignEnd: true}, func() {
						components.DropdownMenuLabel("Conversations")
						for _, t := range cmdTurns {
							if !t.own {
								continue
							}
							t := t
							components.DropdownMenuItem(trim42(t.text), components.DropdownMenuItemProps{}).OnClick(func() {
								components.MessageScrollerToMessage(cmdFeed, t.id)
								open.Set(false)
							})
						}
					})
				},
				func() {
					components.MessageScrollerWith(cmdFeed, components.MessageScrollerProps{
						Count: ui.NewSignal(len(cmdTurns)), Default: components.MessageScrollerEnd,
					}, func() { transcript(cmdTurns, true) })
				}, nil, false)
			caption("Use the controls to jump to any message in the conversation.")
		})
	})
}

var visTurns = []turn{
	user("vis-brief", "Review the incident handoff and tell me what to read first."),
	agent("vis-a1", "Start with the summary and the impact section. The regression affected the upload queue, but the recovery path completed for every queued job."),
	user("vis-impact", "What was the customer impact?"),
	agent("vis-a2", "Impact was limited to delayed processing.\n\nNo records were dropped, and the reconciliation worker confirmed each retry batch. Support saw confusion from two customers, but there were no checkout or billing errors."),
	user("vis-actions", "What actions are open?"),
	agent("vis-a3", "Keep the retry window enabled until the next deploy, then add a queue-depth alert as the long-term fix.\n\nThe alert should fire on sustained queue growth, not a single short spike."),
	user("vis-checklist", "Give me the follow-up checklist."),
	agent("vis-a4", "After that, compare the queue recovery graph with the deploy timeline so the handoff shows exactly when processing returned to baseline. That makes it easier for support and engineering to answer the same customer questions without re-reading the whole incident thread.\n\nI would also add a short owner note beside each follow-up item. The checklist is small, but ownership keeps the retry-window decision, alert tuning, and support macro from drifting into separate follow-up conversations.\n\nKeep the retry window enabled until the next deploy, then add a queue-depth alert as the long-term fix.\n\nThe alert should fire on sustained queue growth, not a single short spike."),
}

var (
	visFeed    = ui.NewScrollState()
	visOutline = ui.NewSignal(false)
)

func Visibility() {
	chattheme.With(func() {
		tk := theme.TokensOf()
		ui.Column().Style(style.Gap(16), style.Align(style.Center)).Children(func() {
			ui.Box().Style(style.Width(style.Fill), style.MaxWidth(384)).Children(func() {
				card("Transcript Outline", "Track the current anchored turn.", nil,
					func() {
						components.MessageScrollerWith(visFeed, components.MessageScrollerProps{
							Count: ui.NewSignal(len(visTurns)),
						}, func() { transcript(visTurns, true) })
					}, nil, false)
				ui.Column().Style(style.Position(style.Absolute), style.Right(-48), style.Top(0), style.Bottom(0), style.Width(36), style.Justify(style.Center)).Children(func() {
					trigger := ui.Column().Style(style.Gap(4), style.Align(style.Center), style.Justify(style.Center), style.Width(36), style.Height(36), style.Radius(6), style.Cursor(style.CursorPointer))
					trigger.Children(func() {
						ui.Dynamic(func() {
							current := components.MessageScrollerAnchor(visFeed)
							for _, t := range visTurns {
								if !t.own {
									continue
								}
								col := tk.MutedForeground.Alpha(0.4)
								if t.id == current {
									col = tk.Foreground
								}
								ui.Box().Style(style.Width(16), style.Height(2), style.Radius(1), style.Background(col))
							}
						})
					})
					components.HoverCard(trigger, visOutline, components.HoverCardProps{Side: components.HoverCardSideLeft, Align: components.HoverCardAlignCenter}, func() {
						ui.Column().Style(style.Gap(4), style.Width(256)).Children(func() {
							ui.Dynamic(func() {
								current := components.MessageScrollerAnchor(visFeed)
								for _, t := range visTurns {
									if !t.own {
										continue
									}
									t := t
									item := ui.Row().Style(style.Width(style.Fill), style.Padding(6, 8), style.Radius(12), style.Cursor(style.CursorPointer),
										style.Hover(style.Background(tk.Accent)))
									if t.id == current {
										item.Style(style.Background(tk.Accent))
									}
									item.Children(func() {
										ui.Text(trim42(t.text)).Style(style.SingleLine(true), style.FontSize(14), style.TextColor(tk.Foreground))
									})
									item.OnClick(func() {
										components.MessageScrollerToMessage(visFeed, t.id)
									})
								}
							})
						})
					})
				})
			})
			caption("Open the outline to jump between anchored turns as you read.")
		})
	})
}

var scrollTurns = func() []turn {
	var ts []turn
	for i := 0; i < 12; i++ {
		id := "scrollable-" + strconv.Itoa(i+1)
		if i%2 == 0 {
			ts = append(ts, user(id, "Review scroll checkpoint "+strconv.Itoa(i+1)+"."))
		} else {
			ts = append(ts, agent(id, "Checkpoint "+strconv.Itoa(i+1)+" is synced. The scrollable hook updates as the viewport moves.\n\nWhen the reader is at the first message, the footer should only point them down. Once they move into the middle of the transcript, it should explain that both directions are available.\n\nAt the latest message, the footer should switch again and only point them back up."))
		}
	}
	return ts
}()

var scrollFeed = ui.NewScrollState()

func Scrollable() {
	chattheme.With(func() {
		ui.Column().Style(style.Gap(16)).Children(func() {
			card("Scroll Status", "Where the reader can go scroll to based on current scroll position.", nil,
				func() {
					components.MessageScrollerWith(scrollFeed, components.MessageScrollerProps{
						Count: ui.NewSignal(len(scrollTurns)), Default: components.MessageScrollerStart,
					}, func() {
						ui.Column().Style(style.Gap(16), style.Width(style.Fill), style.Padding(20)).Children(func() {
							for _, t := range scrollTurns {
								t := t
								components.MessageScrollerItem(t.id, t.own, func() { row(t) })
							}
						})
					})
				},
				func() {
					ui.Dynamic(func() {
						start, end := scrollFeed.Y() > 1, scrollFeed.MaxY()-scrollFeed.Y() > 1
						text := "All messages fit in the viewport."
						switch {
						case start && end:
							text = "You can scroll both ways."
						case end:
							text = "You are at the top. You can only scroll down."
						case start:
							text = "You are at the bottom. You can only scroll up."
						}
						ui.Row().Style(style.Width(style.Fill), style.Justify(style.Center)).Children(func() {
							ui.Text(text).Style(style.FontSize(14), style.TextColor(theme.TokensOf().MutedForeground))
						})
					})
				}, true)
			caption("Scroll the transcript to see the footer update.")
		})
	})
}
