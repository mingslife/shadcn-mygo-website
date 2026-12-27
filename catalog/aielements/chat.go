package aielements

import (
	"fmt"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo-website/catalog/internal/chattheme"
	"github.com/mingslife/shadcn-mygo/components"
	group "github.com/mingslife/shadcn-mygo/components/inputgroup"
	"github.com/mingslife/shadcn-mygo/theme"
)

type chatTurn struct {
	user, reasoning, command, output, reply string
}

var chatScript = []chatTurn{
	{
		user:      "Add a dark mode toggle to the settings page.",
		reasoning: "I need to know how themes are set up before I add a toggle. If next-themes is already in the layout, the toggle only has to call setTheme.",
		command:   "rg -l ThemeProvider app",
		output:    "app/layout.tsx",
		reply: "next-themes is already set up in `app/layout.tsx`, so the toggle only has to call `setTheme`.\n\n" +
			"**Changes**\n\n" +
			"- Added `components/mode-toggle.tsx` with a Light and Dark option.\n" +
			"- Put `<ModeToggle />` next to the Appearance heading in `app/settings/page.tsx`.\n\n" +
			"```tsx\nconst { setTheme } = useTheme()\n```",
	},
	{
		user:      "Make it follow the system setting by default.",
		reasoning: "The default theme lives on the ThemeProvider. I should check what it is set to now.",
		command:   "rg -n defaultTheme app/layout.tsx",
		output:    `12:  <ThemeProvider attribute="class" defaultTheme="light">`,
		reply: "It was set to `light`. I updated the `ThemeProvider` in `app/layout.tsx`:\n\n" +
			"```tsx\n<ThemeProvider attribute=\"class\" defaultTheme=\"system\" enableSystem>\n```\n\n" +
			"New visitors now get the theme from their OS. The toggle also has a **System** option, so anyone who picked Light or Dark can switch back.",
	},
	{
		user:    "Run the build before I ship it.",
		command: "pnpm build",
		output:  "▲ Next.js 16.0.0\n\n✓ Compiled successfully in 4.2s\n✓ Linting and checking validity of types\n✓ Generating static pages (12/12)",
		reply: "The build passes, so it is ready to ship.\n\n" +
			"- Compiled in **4.2s**.\n" +
			"- No lint or type errors.\n" +
			"- Generated all **12** static pages.",
	},
}

type chatRow struct {
	id               string
	own              bool
	text             string
	reasoning        string
	reasoningRunning bool
	reasoningOpen    *ui.Signal[bool]
	command          string
	output           string
	toolRunning      bool
	toolOpen         *ui.Signal[bool]
}

type chatState struct {
	feed  *ui.ScrollState
	rev   *ui.Signal[int]
	draft *ui.Signal[string]
	busy  *ui.Signal[bool]
	rows  []*chatRow
	next  int
	seq   int
	gen   int
}

func newChatState() *chatState {
	return &chatState{
		feed:  ui.NewScrollState(),
		rev:   ui.NewSignal(0),
		draft: ui.NewSignal(chatScript[0].user),
		busy:  ui.NewSignal(false),
	}
}

func (st *chatState) bump() { st.rev.Set(st.rev.Peek() + 1) }

func (st *chatState) reset() {
	st.gen++
	st.rows = nil
	st.next = 0
	st.busy.Set(false)
	st.draft.Set(chatScript[0].user)
	components.MessageScrollerReset(st.feed)
	st.bump()
}

func (st *chatState) appendOwn(text string) *chatRow {
	st.seq++
	r := &chatRow{id: fmt.Sprintf("m%d", st.seq), own: true, text: text}
	st.rows = append(st.rows, r)
	return r
}

func (st *chatState) appendAssistant() *chatRow {
	st.seq++
	r := &chatRow{
		id:            fmt.Sprintf("m%d", st.seq),
		reasoningOpen: ui.NewSignal(false),
		toolOpen:      ui.NewSignal(false),
	}
	st.rows = append(st.rows, r)
	return r
}

func (st *chatState) prefill() {
	if st.next < len(chatScript) {
		st.draft.Set(chatScript[st.next].user)
	}
}

func (st *chatState) send(c *ui.Context) {
	if st.busy.Peek() {
		return
	}
	text := strings.TrimSpace(st.draft.Peek())
	if text == "" {
		return
	}
	st.draft.Set("")
	st.gen++
	gen := st.gen
	st.busy.Set(true)
	st.appendOwn(text)
	if st.next < len(chatScript) && text == chatScript[st.next].user {
		turn := chatScript[st.next]
		st.next++
		st.prefill()
		row := st.appendAssistant()
		row.reasoning = turn.reasoning
		if row.reasoning != "" {
			row.reasoningRunning = true
			row.reasoningOpen.Set(true)
		}
		if row.reasoning == "" && turn.command != "" {
			row.command = turn.command
			row.toolRunning = true
		}
		st.bump()
		st.play(c, gen, row, turn)
		return
	}
	st.prefill()
	row := st.appendAssistant()
	row.text = "This demo only knows the scripted turns. Press reset to start over."
	st.busy.Set(false)
	st.bump()
}

func (st *chatState) play(c *ui.Context, gen int, row *chatRow, turn chatTurn) {
	finish := func() {
		if st.gen != gen {
			return
		}
		if row.toolRunning {
			row.toolRunning = false
			row.output = turn.output
		}
		row.text = turn.reply
		st.busy.Set(false)
		st.bump()
	}
	startTool := func() {
		if turn.command == "" {
			finish()
			return
		}
		row.command = turn.command
		row.toolRunning = true
		st.bump()
		c.After(800*time.Millisecond, finish)
	}
	if row.reasoning != "" {
		c.After(600*time.Millisecond, func() {
			if st.gen != gen {
				return
			}
			row.reasoningRunning = false
			row.reasoningOpen.Set(false)
			st.bump()
			startTool()
		})
		return
	}
	startTool()
}

func chatRowContent(r *chatRow) {
	if r.own {
		components.Message(components.MessageEnd, nil, func() {
			components.MessageContent(components.MessageEnd, func() {
				components.Bubble(components.BubbleProps{Align: components.BubbleEnd, Variant: components.BubbleMuted}, r.text)
			})
		})
		return
	}
	components.Message(components.MessageStart, nil, func() {
		components.MessageContent(components.MessageStart, func() {
			if r.reasoning != "" || r.command != "" {
				components.Trace(func() {
					if r.reasoning != "" {
						title := "Thought"
						status := components.TraceDone
						if r.reasoningRunning {
							title, status = "Thinking", components.TraceRunning
						}
						components.TraceCollapsible(r.reasoningOpen, nil, title, "", status, func() {
							paragraph(r.reasoning)
						})
					}
					if r.command != "" {
						if r.toolRunning {
							components.TraceLine(terminalIcon, "Running "+r.command, "", components.TraceRunning)
						} else {
							components.TraceCollapsible(r.toolOpen, terminalIcon, "Ran "+r.command, "", components.TraceDone, func() {
								codeSmall(r.output)
							})
						}
					}
				})
			}
			if r.text != "" {
				markdown(r.text)
			}
		}).Style(s.Gap(12))
	})
}

func chatComposer(st *chatState, c *ui.Context) {
	plusOpen := ui.NewSignal(false)
	props := group.Props{
		Textarea:  true,
		MinHeight: 56,
		BlockEnd: func() {
			plus := components.Button("", components.ButtonProps{
				Variant: components.ButtonOutline, Size: components.ButtonSizeIcon, Icon: plusIcon, Title: "Add context",
			}).Style(s.Radius(999))
			components.DropdownMenu(plus, plusOpen, components.DropdownMenuProps{Width: 176}, func() {
				components.DropdownMenuItem("Add Photos & Files", components.DropdownMenuItemProps{Icon: paperclip}).OnClick(func() {
					plusOpen.Set(false)
				})
				components.DropdownMenuSeparator()
				components.DropdownMenuItem("Deep Research", components.DropdownMenuItemProps{Icon: telescope}).OnClick(func() {
					plusOpen.Set(false)
				})
				components.DropdownMenuItem("Web Search", components.DropdownMenuItemProps{Icon: globeIcon}).OnClick(func() {
					plusOpen.Set(false)
				})
			})
			ui.Box().Style(s.Grow(1), s.Height(1))
			ui.Dynamic(func() {
				themed(func() {
					can := strings.TrimSpace(st.draft.Get()) != "" && !st.busy.Get()
					components.Button("", components.ButtonProps{
						Variant: components.ButtonDefault, Size: components.ButtonSizeIcon, Icon: arrowUpIcon, Title: "Send", Disabled: !can,
					}).Style(s.Radius(999)).OnClick(func() { st.send(c) })
				})
			})
		},
	}
	composerGroup(props, func() ui.Element {
		return composerTextarea(st.draft, "Ask the agent...", "Message", 56, 0, func() { st.send(c) })
	})
}

// themed applies the chat theme without painting its background: ui.Themed
// fills its own box with the Background token, which shows as a white square
// behind a round button or over the surface behind a row.
func themed(content func()) {
	e := chattheme.With(content)
	e.Style(s.Background(s.Transparent))
}

// ChatDemo is the chat thread: header, empty state, message scroller, and a
// prompt field that steps through the scripted turns. It fills the preview so
// the transcript scrolls inside the card.
func ChatDemo() {
	c := ui.Current()
	st := newChatState()
	// Themed sizes to its content; give it the window so the transcript's
	// scroller gets a definite height to scroll in.
	chat := chattheme.With(func() {
		tk := theme.TokensOf()
		ui.Column().Style(
			s.Width(s.Fill), s.Height(s.Fill), s.Gap(16),
			s.Background(tk.Background),
		).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Start), s.Justify(s.SpaceBetween), s.Gap(16), s.Padding(32, 32, 16, 32)).Children(func() {
				ui.Column().Style(s.Gap(4)).Children(func() {
					ui.Text("New Thread").Style(s.FontSize(14), s.FontWeight(500), s.TextColor(tk.Foreground))
					ui.Text("Ask the agent to change your code.").Style(s.FontSize(14), s.TextColor(tk.MutedForeground))
				})
				ui.Dynamic(func() {
					themed(func() {
						btn := components.Button("", components.ButtonProps{
							Variant: components.ButtonOutline, Size: components.ButtonSizeIcon, Icon: rotateCw, Title: "Reset conversation", Disabled: st.busy.Get(),
						}).Style(s.Radius(999))
						components.Tooltip(btn, "Reset").OnClick(st.reset)
					})
				})
			})
			ui.Column().Style(s.Grow(1), s.MinHeight(0), s.Width(s.Fill)).Children(func() {
				ui.Show(func() bool {
					_ = st.rev.Get()
					return len(st.rows) > 0
				}, func() {
					components.MessageScrollerWith(st.feed, components.MessageScrollerProps{Count: st.rev, AutoScroll: true}, func() {
						ui.Dynamic(func() {
							_ = st.rev.Get()
							themed(func() {
								ui.Column().Style(s.Width(s.Fill), s.Gap(24), s.Padding(0, 32, 0, 32)).Children(func() {
									for _, r := range st.rows {
										r := r
										components.MessageScrollerItem(r.id, r.own, func() { chatRowContent(r) })
									}
								})
							})
						})
					})
				}, func() {
					themed(func() {
						components.EmptyRoot(func() {
							components.EmptyHeader(func() {
								components.EmptyMedia(components.EmptyMediaIcon, func() {
									ui.Icon(messageDashed).Style(s.FontSize(16), s.TextColor(theme.TokensOf().Foreground))
								})
								components.EmptyTitle("What should we build?")
								components.EmptyDescription("The agent can read your code, run commands and make changes. Press send to start.")
							})
						}).Style(s.Height(s.Fill))
					})
				})
			})
			ui.Column().Style(s.Width(s.Fill), s.Padding(0, 32, 32, 32)).Children(func() {
				chatComposer(st, c)
			})
		})
	})
	chat.Style(s.Width(s.Fill), s.Height(s.Fill))
}
