package messagescroller

import (
	"math"
	"strconv"
	"strings"
	"time"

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
func row(c *ui.Context, t turn) {
	a := components.MessageStart
	variant := components.BubbleGhost
	if t.own {
		a, variant = components.MessageEnd, components.BubbleMuted
	}
	if t.hasVar {
		variant = t.variant
	}
	components.Message(c, a, nil, func() {
		components.MessageContent(c, a, func() {
			if t.sender != "" {
				components.MessageHeader(c, t.sender)
			}
			paras := strings.Split(t.text, "\n\n")
			components.Bubble(c, components.BubbleProps{
				Variant: variant, Align: alignOf(t.own),
				Content: func() {
					ui.Column(c).Gap(8).FillWidth().Children(func() {
						for _, p := range paras {
							ui.Text(c, strings.TrimSpace(p)).FontSize(14).TextColor(theme.TokensOf(c).Foreground)
						}
					})
				},
			}, "")
		})
	})
}

// transcript draws the rows, gap 32 / padding 20 as cn-message-scroller-content.
func transcript(c *ui.Context, turns []turn, anchorUser bool) {
	ui.Column(c).Gap(32).FillWidth().Padding(20).Children(func() {
		for _, t := range turns {
			t := t
			components.MessageScrollerItem(c, t.id, anchorUser && t.own, func() { row(c, t) })
		}
	})
}

// card is the docs' chat card: 384 wide, 560 tall, radius 24, spacing 20, a
// border-b header with an optional reset action, a flex content and footer.
func card(c *ui.Context, title, desc string, reset func(), body func(), footer func(), footerBorder bool) {
	tk := theme.TokensOf(c)
	ui.Column(c).FillWidth().MaxWidth(384).Height(560).Radius(24).Clip().
		Border(1, tk.Foreground.Alpha(0.05)).Background(tk.Background).
		Shadow(0, 1, 3, 0, ui.RGBA(0, 0, 0, 0.1)).Shadow(0, 1, 2, -1, ui.RGBA(0, 0, 0, 0.1)).
		PaddingY(20).Gap(0).Children(func() {
		ui.Column(c).Gap(4).PaddingX(20).PaddingBottom(20).FillWidth().
			BorderWidth(0, 0, 1, 0).BorderColor(tk.Border).Children(func() {
			ui.Row(c).AlignItems(ui.Center).FillWidth().Children(func() {
				ui.Text(c, title).FontSize(16).FontWeight(500).TextColor(tk.Foreground)
				if reset != nil {
					ui.Row(c).Grow(1).Justify(ui.End).Children(reset)
				}
			})
			if desc != "" {
				ui.Text(c, desc).FontSize(14).TextColor(tk.MutedForeground)
			}
		})
		ui.Column(c).Grow(1).FillWidth().MinHeight(0).Children(body)
		if footer != nil {
			f := ui.Column(c).Gap(8).PaddingX(20).FillWidth()
			if footerBorder {
				f.PaddingTop(20).BorderWidth(1, 0, 0, 0).BorderColor(tk.Border)
			}
			f.Children(footer)
		}
	})
}

func resetButton(c *ui.Context, disabled bool, onClick func()) {
	if components.Button(c, "", components.ButtonProps{Variant: components.ButtonOutline, Size: components.ButtonSizeIcon, Icon: rotateCw, Title: "Reset", Disabled: disabled}).Radius(999).Clicked() {
		onClick()
	}
}

// roleToggle matches the Rhea toggle group's individual, separated pills.
func roleToggle(c *ui.Context, on *bool, label string) ui.Element {
	tk := theme.TokensOf(c)
	e := ui.ToggleBase(c, on).Height(32).PaddingX(10).Radius(999).
		Cursor(ui.CursorPointer).FocusRing(false).TextColor(tk.Foreground)
	if *on {
		e.Background(tk.Muted)
	} else if e.Hovered() {
		e.Background(tk.Muted.Alpha(0.5))
	}
	if e.FocusVisible() {
		e.Border(1, tk.Ring).Shadow(0, 0, 0, 3, tk.Ring.Alpha(0.3))
	}
	e.Children(func() { ui.Text(c, label).FontSize(14).FontWeight(500) })
	return e
}

// positionTabs fills the footer and gives every option an equal share.
func positionTabs(c *ui.Context, selected *int) {
	tk := theme.TokensOf(c)
	labels := []string{"start", "end", "last-anchor"}
	tabs := ui.TabsBase(c, selected, len(labels))
	tabs.List.FillWidth().Height(32).Padding(3).Gap(2).Radius(999).Background(tk.Muted)
	tabs.List.Children(func() {
		for i, label := range labels {
			tab := tabs.Tab(i).Grow(1).Basis(0).MinWidth(0).Height(26).Center().Radius(999).Cursor(ui.CursorPointer)
			fg := tk.MutedForeground
			if i == *selected {
				tab.Background(tk.Background).
					Shadow(0, 1, 3, 0, ui.RGBA(0, 0, 0, 0.1))
				fg = tk.Foreground
			}
			tab.Children(func() { ui.Text(c, label).SingleLine().FontSize(14).FontWeight(500).TextColor(fg) })
		}
	})
}

// animationSelect uses the Rhea select's pill trigger and rounded option list.
func animationSelect(c *ui.Context, selected *string) {
	tk := theme.TokensOf(c)
	sel := ui.SelectBase(c, selected)
	trigger := sel.Trigger.Height(32).PaddingX(12).Gap(6).Radius(999).
		Border(1, ui.Transparent).Background(tk.Input.Alpha(0.5)).
		Cursor(ui.CursorPointer).FocusRing(false).Label("Animation preset")
	if trigger.FocusVisible() {
		trigger.Border(1, tk.Ring).Shadow(0, 0, 0, 3, tk.Ring.Alpha(0.3))
	}
	trigger.Children(func() {
		ui.Text(c, *selected).SingleLine().FontSize(14).TextColor(tk.Foreground)
		ui.Icon(c, chevronDown).FontSize(16).TextColor(tk.MutedForeground)
	})
	sel.Popup(func(panel ui.Element) {
		panel.Padding(4).Radius(16).Clip().Background(tk.Popover).
			Border(1, tk.Foreground.Alpha(0.05)).
			Shadow(0, 4, 6, -1, ui.RGBA(0, 0, 0, 0.1))
		panel.Children(func() {
			ui.Column(c).MinWidth(136).Children(func() {
				for _, opt := range animPresets {
					item := sel.Item(opt).Height(28).PaddingX(8).Gap(8).Radius(12).Cursor(ui.CursorPointer)
					if item.Highlighted() {
						item.Background(tk.Accent)
					}
					item.Children(func() {
						ui.Text(c, opt).SingleLine().FontSize(14).TextColor(tk.Foreground).Grow(1)
						if opt == *selected {
							ui.Icon(c, checkIcon).FontSize(16).TextColor(tk.Foreground)
						}
					})
				}
			})
		})
	})
}

func caption(c *ui.Context, text string) {
	ui.Row(c).FillWidth().Justify(ui.Center).Children(func() {
		ui.Text(c, text).FontSize(12).TextColor(theme.TokensOf(c).MutedForeground).MaxLines(2)
	})
}

func emptyState(c *ui.Context, title, desc string) {
	components.EmptyRoot(c, func() {
		components.EmptyHeader(c, func() {
			components.EmptyMedia(c, components.EmptyMediaIcon, func() {
				ui.Icon(c, chatDashed).FontSize(20)
			}).Size(40, 40).Radius(12)
			components.EmptyTitle(c, title).FontSize(18)
			components.EmptyDescription(c, desc)
		})
	}).FillHeight().Padding(48)
}

// composer is the read-only prompt preview + send row, as the docs' InputGroup
// footer: a preview of the next scripted message and a block-end addon.
func composer(c *ui.Context, next string, busy, canSend bool, onSend func(), extra func()) {
	tk := theme.TokensOf(c)
	bg := ui.Transparent
	if tk.Dark {
		bg = theme.Over(tk.Background, tk.Input.Alpha(0.3))
	}
	ui.Column(c).FillWidth().Radius(tk.Radius).Border(1, tk.Input).Background(bg).Children(func() {
		preview := ui.Column(c).FillWidth().Height(56).Padding(10, 12).Justify(ui.Center)
		label := next
		if next == "" {
			label = "No messages queued. Reset the conversation."
		}
		preview.Children(func() {
			t := ui.Text(c, label).FontSize(14).MaxLines(2)
			if next == "" {
				t.TextColor(tk.MutedForeground)
			} else if busy {
				t.Opacity(0.6)
			}
		})
		ui.Row(c).AlignItems(ui.Center).Gap(8).Padding(8, 10).FillWidth().Children(func() {
			plusMenu(c)
			if extra != nil {
				extra()
			}
			ui.Row(c).Grow(1).Justify(ui.End).Children(func() {
				if components.Button(c, "", components.ButtonProps{Size: components.ButtonSizeIconSM, Icon: arrowUp, Title: "Send", Disabled: !canSend || busy}).Radius(999).Clicked() {
					onSend()
				}
			})
		})
	})
}

func plusMenu(c *ui.Context) {
	trigger := components.Button(c, "", components.ButtonProps{Variant: components.ButtonOutline, Size: components.ButtonSizeIconSM, Icon: plusIcon, Title: "Add files"}).Radius(999)
	open := ui.Local(trigger, "open", func() bool { return false })
	components.DropdownMenu(c, trigger, open, components.DropdownMenuProps{Width: 176}, func() {
		if _, selected := components.DropdownMenuItem(c, "Add Photos & Files", components.DropdownMenuItemProps{Icon: paperclip}); selected {
			*open = false
		}
		components.DropdownMenuSeparator(c)
		if _, selected := components.DropdownMenuItem(c, "Create Image", components.DropdownMenuItemProps{Icon: imageIcon}); selected {
			*open = false
		}
		if _, selected := components.DropdownMenuItem(c, "Deep Research", components.DropdownMenuItemProps{Icon: searchIcon}); selected {
			*open = false
		}
		if _, selected := components.DropdownMenuItem(c, "Web Search", components.DropdownMenuItemProps{Icon: globeIcon}); selected {
			*open = false
		}
	})
}

// ---- scripted chat engine (demo / previous-context / streaming / animation) ----

type scriptMsg struct {
	own  bool
	text string
}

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
	preset string
}

func (st *chatState) append(m scriptMsg) {
	st.seq++
	id := "m" + strconv.Itoa(st.seq)
	t := agent(id, m.text)
	if m.own {
		t = user(id, m.text)
		t.entrance = st.preset
	}
	st.turns = append(st.turns, t)
}

func (st *chatState) reset() {
	st.turns = nil
	st.feed = resetFeed(st.feed)
	st.next = 0
	st.waiting, st.stream = false, false
	st.shown = 0
	for i := 0; i < st.initial && i < len(st.script); i++ {
		st.append(st.script[i])
		st.next = i + 1
	}
}

// resetFeed releases the old transcript's measurements before replacing it.
func resetFeed(old *ui.ScrollState) *ui.ScrollState {
	components.MessageScrollerRelease(old)
	return &ui.ScrollState{}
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
}

func (st *chatState) tick(c *ui.Context) {
	now := c.Now()
	if st.waiting && now.After(st.timer) {
		st.waiting = false
		st.stream = true
		st.shown = 0
		st.append(scriptMsg{own: false, text: ""})
		st.timer = now
		c.Invalidate()
	}
	if st.stream && now.After(st.timer) {
		st.shown += 4
		if st.shown >= len(st.full) {
			st.shown = len(st.full)
			st.stream = false
		}
		st.turns[len(st.turns)-1].text = string(st.full[:st.shown])
		st.timer = now.Add(20 * time.Millisecond)
		c.Invalidate()
	}
	if st.busy() {
		c.After(20 * time.Millisecond)
	}
}

func (st *chatState) count() int { return len(st.turns)*1000 + st.shown }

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
	st := &chatState{script: script, initial: initial}
	st.reset()
	return st
}

var demoChat = newChat(scrollScript, 0)

func Demo(c *ui.Context) {
	demoChat.tick(c)
	chattheme.With(c, func() {
		ui.Column(c).Gap(16).Children(func() {
			card(c, "New Chat", "How can I help you today?",
				func() { resetButton(c, demoChat.busy() || len(demoChat.turns) == 0, demoChat.reset) },
				func() {
					if len(demoChat.turns) == 0 {
						emptyState(c, "Morning, shadcn!", "What are we working on today? Press send to start a new conversation")
					} else {
						components.MessageScrollerWith(c, demoChat.feed, components.MessageScrollerProps{
							Count: demoChat.count(), PreserveOnPrepend: true,
						}, func() { transcript(c, demoChat.turns, true) })
					}
				},
				func() {
					composer(c, demoChat.nextText(), demoChat.busy(), demoChat.canSend(), func() { demoChat.send(c.Now()) }, nil)
				}, false)
			caption(c, "Demo is read only. Press send to send messages.")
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
	anchorFeed   = &ui.ScrollState{}
	anchorOnUser = true
	anchorIdx    int
	anchorSeq    int
)

func Anchoring(c *ui.Context) {
	chattheme.With(c, func() {
		ui.Column(c).Gap(16).AlignItems(ui.Center).Children(func() {
			card(c, "Anchoring Turns", "Choose which role settles near the top edge.",
				func() {
					resetButton(c, len(anchorTurns) == 0, func() { anchorTurns = nil; anchorIdx = 0; anchorFeed = resetFeed(anchorFeed) })
				},
				func() {
					if len(anchorTurns) == 0 {
						emptyState(c, "No anchored messages yet", "Send the first message to see the selected role anchor.")
					} else {
						components.MessageScrollerWith(c, anchorFeed, components.MessageScrollerProps{
							Count: len(anchorTurns), Peek: 64,
						}, func() {
							ui.Column(c).Gap(32).FillWidth().Padding(20).Children(func() {
								for _, t := range anchorTurns {
									t := t
									components.MessageScrollerItem(c, t.id, t.own == anchorOnUser, func() { row(c, t) })
								}
							})
						})
					}
				},
				func() {
					ui.Row(c).AlignItems(ui.Center).FillWidth().Children(func() {
						userOn, asstOn := anchorOnUser, !anchorOnUser
						ui.Row(c).Gap(8).Children(func() {
							if roleToggle(c, &userOn, "User").Clicked() && !anchorOnUser {
								anchorOnUser = true
								anchorTurns, anchorIdx, anchorFeed = nil, 0, resetFeed(anchorFeed)
							}
							if roleToggle(c, &asstOn, "Assistant").Clicked() && anchorOnUser {
								anchorOnUser = false
								anchorTurns, anchorIdx, anchorFeed = nil, 0, resetFeed(anchorFeed)
							}
						})
						ui.Row(c).Grow(1).Justify(ui.End).Children(func() {
							if components.Button(c, "", components.ButtonProps{Size: components.ButtonSizeIcon, Icon: arrowUp, Title: "Send Message", Disabled: anchorIdx >= len(anchorScript)}).Radius(999).Clicked() {
								m := anchorScript[anchorIdx]
								anchorIdx++
								anchorSeq++
								id := "a" + strconv.Itoa(anchorSeq)
								t := agent(id, m.text)
								if m.own {
									t = user(id, m.text)
								}
								anchorTurns = append(anchorTurns, t)
							}
						})
					})
				}, false)
			caption(c, "Toggle the anchor role, then send messages to compare where turns settle.")
		})
	})
}

var (
	groupTurns = []turn{
		{id: "g1", own: true, text: "@mary, the astrophage line keeps matching Venus energy output. Can you check my math?"},
		{id: "g2", sender: "Mary (Agent)", text: "Yes. Confirmed. The curve points to a microorganism harvesting stellar energy and breeding near carbon dioxide. If @rocky agrees, this is the clue we need."},
		{id: "g3", own: true, text: "ping @rocky"},
	}
	groupFeed  = &ui.ScrollState{}
	groupStage int
)

func GroupChat(c *ui.Context) {
	chattheme.With(c, func() {
		ui.Column(c).Gap(16).AlignItems(ui.Center).Children(func() {
			card(c, "Group Chat", "A group chat with several participants and an assistant. The Marker is marked as a turn.",
				func() { resetButton(c, groupStage == 0, func() { groupStage = 0; groupFeed = resetFeed(groupFeed) }) },
				func() {
					components.MessageScrollerWith(c, groupFeed, components.MessageScrollerProps{
						Count: len(groupTurns) + groupStage, Peek: 64,
					}, func() {
						ui.Column(c).Gap(32).FillWidth().Padding(20).Children(func() {
							for _, t := range groupTurns {
								t := t
								components.MessageScrollerItem(c, t.id, t.id == "g3", func() { row(c, t) })
							}
							if groupStage >= 1 {
								components.MessageScrollerItem(c, "rocky-joined", true, func() {
									components.Marker(c, components.MarkerSeparator, func() {
										components.MarkerContent(c, "Rocky has joined the chat")
									})
								})
							}
							if groupStage >= 2 {
								components.MessageScrollerItem(c, "g5", false, func() {
									row(c, turn{id: "g5", sender: "Rocky", text: "Amaze. Astrophage eats light, makes heat, goes to carbon dioxide. Rocky has fuel model. Grace is smart.", variant: components.BubbleTinted, hasVar: true})
								})
							}
						})
					})
				},
				func() {
					label := "Add Rocky"
					if groupStage == 1 {
						label = "Send Message as Rocky"
					}
					if components.Button(c, label, components.ButtonProps{Variant: components.ButtonSecondary, Disabled: groupStage >= 2}).Radius(999).Clicked() {
						groupStage++
					}
					note := "This will create a marker and make it the anchor"
					if groupStage == 1 {
						note = "Now send Rocky's reply into the conversation"
					}
					ui.Row(c).FillWidth().Justify(ui.Center).Children(func() {
						ui.Text(c, note).FontSize(12).TextColor(theme.TokensOf(c).MutedForeground)
					})
				}, true)
			caption(c, "When a user joins, a marker is created. scrollAnchor on the marker marks it as the next turn")
		})
	})
}

var (
	peekChat = newChat(scrollScript, 2)
	peekVal  = float64(64)
)

func PreviousContext(c *ui.Context) {
	peekChat.tick(c)
	chattheme.With(c, func() {
		ui.Column(c).Gap(16).Children(func() {
			card(c, "Keeping Context Visible", "New turns keep part of the previous reply in view.",
				func() { resetButton(c, peekChat.busy(), func() { peekChat.reset(); peekVal = 64 }) },
				func() {
					components.MessageScrollerWith(c, peekChat.feed, components.MessageScrollerProps{
						Count: peekChat.count(), Peek: float32(peekVal), PreserveOnPrepend: true,
					}, func() { transcript(c, peekChat.turns, true) })
				},
				func() {
					composer(c, peekChat.nextText(), peekChat.busy(), peekChat.canSend(), func() { peekChat.send(c.Now()) }, func() {
						ui.Row(c).AlignItems(ui.Center).Gap(8).Width(112).Children(func() {
							ui.Text(c, strconv.Itoa(int(peekVal))+"px").FontSize(12).TextColor(theme.TokensOf(c).MutedForeground)
							components.Slider(c, &peekVal, 64, 128, components.SliderProps{Title: "Previous context peek", Disabled: peekChat.busy()}).Grow(1)
						})
					})
				}, false)
			caption(c, "Adjust the slider and send. Observe the previous message peak")
		})
	})
}

var streamChat = newChat(scrollScript, 0)

func Streaming(c *ui.Context) {
	streamChat.tick(c)
	chattheme.With(c, func() {
		ui.Column(c).Gap(16).Children(func() {
			card(c, "Streaming Messages", "Auto-scroll follows the live edge of the conversation.",
				func() { resetButton(c, streamChat.busy() || len(streamChat.turns) == 0, streamChat.reset) },
				func() {
					if len(streamChat.turns) == 0 {
						emptyState(c, "Ready to Stream", "Press send to stream a scripted launch summary.")
					} else {
						components.MessageScrollerWith(c, streamChat.feed, components.MessageScrollerProps{
							Count: streamChat.count(), AutoScroll: true, PreserveOnPrepend: true,
						}, func() { transcript(c, streamChat.turns, true) })
					}
				},
				func() {
					composer(c, streamChat.nextText(), streamChat.busy(), streamChat.canSend(), func() { streamChat.send(c.Now()) }, nil)
				}, false)
			caption(c, "Streaming is simulated. `autoScroll` is enabled.")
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
	openFeed = &ui.ScrollState{}
	openPos  = 2
)

func OpeningPosition(c *ui.Context) {
	chattheme.With(c, func() {
		ui.Column(c).Gap(16).AlignItems(ui.Center).Children(func() {
			card(c, "Opening Position", "Choose where a saved transcript opens.", nil,
				func() {
					pos := components.MessageScrollerLastAnchor
					if openPos == 0 {
						pos = components.MessageScrollerStart
					} else if openPos == 1 {
						pos = components.MessageScrollerEnd
					}
					components.MessageScrollerWith(c, openFeed, components.MessageScrollerProps{
						Count: len(openTurns), Default: pos,
					}, func() { transcript(c, openTurns, true) })
				},
				func() {
					sel := openPos
					positionTabs(c, &sel)
					if sel != openPos {
						openPos = sel
						openFeed = resetFeed(openFeed)
					}
				}, true)
			caption(c, "Toggle the defaultScrollPosition to see where the transcript starts when you open the thread")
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
	histVisible = 5
	histFeed    = &ui.ScrollState{}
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

func LoadHistory(c *ui.Context) {
	histInit()
	chattheme.With(c, func() {
		ui.Column(c).Gap(16).Children(func() {
			card(c, "Load History", "Prepended messages keep your place.",
				func() { resetButton(c, histVisible == 5, func() { histVisible = 5; histFeed = resetFeed(histFeed) }) },
				func() {
					visible := histAll[len(histAll)-histVisible:]
					components.MessageScrollerWith(c, histFeed, components.MessageScrollerProps{
						Count: len(visible), PreserveOnPrepend: true, Default: components.MessageScrollerEnd,
					}, func() {
						ui.Column(c).Gap(32).FillWidth().Padding(20).Children(func() {
							for _, t := range visible {
								t := t
								components.MessageScrollerItem(c, t.id, false, func() { row(c, t) })
							}
							components.MessageScrollerItem(c, "end-marker", false, func() {
								components.Marker(c, components.MarkerSeparator, func() {
									components.MarkerContent(c, "End of Conversation")
								})
							})
						})
					})
				},
				func() {
					canLoad := histVisible < len(histAll)
					label := "Load History"
					if !canLoad {
						label = "History Loaded"
					}
					if components.Button(c, label, components.ButtonProps{Variant: components.ButtonSecondary, Disabled: !canLoad}).Radius(999).Clicked() {
						histVisible = len(histAll)
						components.ToastShow(c, "History loaded", "Scroll up to see earlier messages.")
					}
					ui.Row(c).FillWidth().Justify(ui.Center).Children(func() {
						ui.Text(c, "Restore earlier messages while keeping your place.").FontSize(12).TextColor(theme.TokensOf(c).MutedForeground)
					})
				}, true)
			caption(c, "Click Load History to load the entire conversation")
			components.ToastHost(c)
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
		st.preset = "Fade"
		return st
	}()
)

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

func Animation(c *ui.Context) {
	animChat.tick(c)
	chattheme.With(c, func() {
		ui.Column(c).Gap(16).Children(func() {
			card(c, "Animation", "Choose how user messages are animated when they are added to the conversation.",
				func() { resetButton(c, animChat.busy() || len(animChat.turns) == 0, animChat.reset) },
				func() {
					if len(animChat.turns) == 0 {
						emptyState(c, "No Messages Yet", "Click the button below to send the first message.")
					} else {
						components.MessageScrollerWith(c, animChat.feed, components.MessageScrollerProps{
							Count: animChat.count(), PreserveOnPrepend: true,
						}, func() {
							ui.Column(c).Gap(32).FillWidth().Padding(20).Children(func() {
								for _, t := range animChat.turns {
									t := t
									ctx := c.Key(t.id)
									components.MessageScrollerItem(ctx, t.id, t.own, func() {
										wrap := ui.Column(ctx).FillWidth()
										if t.own && t.entrance != "" {
											p := wrap.Keyframes("enter", []ui.Keyframe{
												{At: 0, Value: 0},
												{At: 260 * time.Millisecond, Value: 1, Ease: ui.EaseOut},
											}, ui.KeyframeOptions{})
											x, y, scale := entranceTransform(t.entrance, p)
											wrap.Translate(x, y).Scale(scale, scale).Opacity(p)
											if t.entrance == "Blur Fade" {
												wrap.Blur(4 * (1 - p))
											}
										}
										wrap.Children(func() { row(ctx, t) })
									})
								}
							})
						})
					}
				},
				func() {
					ui.Row(c).AlignItems(ui.Center).FillWidth().Children(func() {
						sel := animChat.preset
						animationSelect(c, &sel)
						if sel != animChat.preset {
							animChat.preset = sel
						}
						ui.Row(c).Grow(1).Justify(ui.End).Children(func() {
							if components.Button(c, "", components.ButtonProps{Size: components.ButtonSizeIcon, Icon: arrowUp, Title: "Send Message", Disabled: !animChat.canSend()}).Radius(999).Clicked() {
								animChat.send(c.Now())
							}
						})
					})
				}, true)
			caption(c, "Select an animation then click send to see it in action.")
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
var cmdFeed ui.ScrollState

func trim42(s string) string {
	if len(s) > 42 {
		return s[:39] + "..."
	}
	return s
}

func Commands(c *ui.Context) {
	chattheme.With(c, func() {
		ui.Column(c).Gap(16).Children(func() {
			card(c, "Commands", "Drive the transcript from outside.",
				func() {
					trigger := components.Button(c, "Jump to...", components.ButtonProps{Variant: components.ButtonSecondary, Size: components.ButtonSizeSM}).Radius(999)
					open := ui.Local(trigger, "open", func() bool { return false })
					components.DropdownMenu(c, trigger, open, components.DropdownMenuProps{Width: 256, AlignEnd: true}, func() {
						components.DropdownMenuLabel(c, "Conversations")
						for _, t := range cmdTurns {
							if !t.own {
								continue
							}
							t := t
							if _, ok := components.DropdownMenuItem(c, trim42(t.text), components.DropdownMenuItemProps{}); ok {
								components.MessageScrollerToMessage(&cmdFeed, t.id)
								*open = false
							}
						}
					})
				},
				func() {
					components.MessageScrollerWith(c, &cmdFeed, components.MessageScrollerProps{
						Count: len(cmdTurns), Default: components.MessageScrollerEnd,
					}, func() { transcript(c, cmdTurns, true) })
				}, nil, false)
			caption(c, "Use the controls to jump to any message in the conversation.")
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
	visFeed    ui.ScrollState
	visOutline bool
)

func Visibility(c *ui.Context) {
	chattheme.With(c, func() {
		tk := theme.TokensOf(c)
		ui.Column(c).Gap(16).AlignItems(ui.Center).Children(func() {
			ui.Box(c).FillWidth().MaxWidth(384).Children(func() {
				card(c, "Transcript Outline", "Track the current anchored turn.", nil,
					func() {
						components.MessageScrollerWith(c, &visFeed, components.MessageScrollerProps{
							Count: len(visTurns),
						}, func() { transcript(c, visTurns, true) })
					}, nil, false)
				current := components.MessageScrollerAnchor(&visFeed)
				ui.Column(c).Absolute().Right(-48).Top(0).Bottom(0).Width(36).Justify(ui.Center).Children(func() {
					trigger := ui.Column(c).Gap(4).Center().Width(36).Height(36).Radius(6).Cursor(ui.CursorPointer)
					trigger.Children(func() {
						for _, t := range visTurns {
							if !t.own {
								continue
							}
							col := tk.MutedForeground.Alpha(0.4)
							if t.id == current {
								col = tk.Foreground
							}
							ui.Box(c).Width(16).Height(2).Radius(1).Background(col)
						}
					})
					components.HoverCard(c, trigger, &visOutline, components.HoverCardProps{Side: components.HoverCardSideLeft, Align: components.HoverCardAlignCenter}, func() {
						ui.Column(c).Gap(4).Width(256).Children(func() {
							for _, t := range visTurns {
								if !t.own {
									continue
								}
								t := t
								item := ui.Row(c).FillWidth().Padding(6, 8).Radius(12).Cursor(ui.CursorPointer)
								if t.id == current || item.Hovered() {
									item.Background(tk.Accent)
								}
								item.Children(func() {
									ui.Text(c, trim42(t.text)).SingleLine().FontSize(14).TextColor(tk.Foreground)
								})
								if item.Clicked() {
									components.MessageScrollerToMessage(&visFeed, t.id)
								}
							}
						})
					})
				})
			})
			caption(c, "Open the outline to jump between anchored turns as you read.")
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
var scrollFeed ui.ScrollState

func Scrollable(c *ui.Context) {
	chattheme.With(c, func() {
		ui.Column(c).Gap(16).Children(func() {
			card(c, "Scroll Status", "Where the reader can go scroll to based on current scroll position.", nil,
				func() {
					components.MessageScrollerWith(c, &scrollFeed, components.MessageScrollerProps{
						Count: len(scrollTurns), Default: components.MessageScrollerStart,
					}, func() {
						ui.Column(c).Gap(16).FillWidth().Padding(20).Children(func() {
							for _, t := range scrollTurns {
								t := t
								components.MessageScrollerItem(c, t.id, t.own, func() { row(c, t) })
							}
						})
					})
				},
				func() {
					start, end := scrollFeed.Y > 1, scrollFeed.MaxY-scrollFeed.Y > 1
					text := "All messages fit in the viewport."
					switch {
					case start && end:
						text = "You can scroll both ways."
					case end:
						text = "You are at the top. You can only scroll down."
					case start:
						text = "You are at the bottom. You can only scroll up."
					}
					ui.Row(c).FillWidth().Justify(ui.Center).Children(func() {
						ui.Text(c, text).FontSize(14).TextColor(theme.TokensOf(c).MutedForeground)
					})
				}, true)
			caption(c, "Scroll the transcript to see the footer update.")
		})
	})
}
