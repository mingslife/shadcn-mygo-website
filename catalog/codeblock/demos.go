package codeblock

import (
	"fmt"
	"net/url"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/theme"
)

var (
	fileCodeIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M10 12.5 8 15l2 2.5"/><path d="m14 12.5 2 2.5-2 2.5"/><path d="M14 2v4a2 2 0 0 0 2 2h4"/><path d="M15 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V7z"/></svg>`))
	terminalIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><polyline points="4 17 10 11 4 5"/><line x1="12" x2="20" y1="19" y2="19"/></svg>`))
	wrapIcon     = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><line x1="3" x2="21" y1="6" y2="6"/><path d="M3 12h15a3 3 0 1 1 0 6h-4"/><polyline points="16 16 14 18 16 20"/><line x1="3" x2="10" y1="18" y2="18"/></svg>`))
	downloadIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4"/><polyline points="7 10 12 15 17 10"/><line x1="12" x2="12" y1="15" y2="3"/></svg>`))
	chevronDown  = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m6 9 6 6 6-6"/></svg>`))
)

const routeCode = `import { streamText } from "ai"

export async function POST(request: Request) {
  const { messages } = await request.json()

  const result = streamText({
    model: "anthropic/claude-sonnet-4.5",
    system: "You are a helpful assistant. Answer in one short paragraph.",
    messages,
  })

  return result.toUIMessageStreamResponse()
}`

// wrapToggle is the circular wrap action; it flips wrap.
func wrapToggle(wrap *ui.Signal[bool]) {
	b := components.CodeBlockActionButton(wrapIcon, "Wrap lines")
	b.OnClick(func() { wrap.Set(!wrap.Peek()) })
}

// downloadButton is the circular download action; it opens the code as a
// data URL, the closest MyGo has to the docs' blob download.
func downloadButton(code string) {
	b := components.CodeBlockActionButton(downloadIcon, "Download")
	b.OnClick(func() {
		ui.Current().OpenURL("data:text/plain;charset=utf-8," + url.QueryEscape(code))
	})
}

var heroWrap = ui.NewSignal(false)

// Demo is the docs' hero: a route handler with line numbers, the streamText
// call highlighted, and wrap and copy actions.
func Demo() {
	ui.Column().Style(s.Width(512)).Children(func() {
		ui.Dynamic(func() {
			components.CodeBlock(func() {
				components.CodeBlockHeader("app/api/chat/route.ts", fileCodeIcon, func() {
					wrapToggle(heroWrap)
					downloadButton(routeCode)
					components.CodeBlockCopyButton(routeCode)
				})
				components.CodeBlockContent(routeCode, components.CodeBlockContentProps{
					LineNumbers: true, Wrap: heroWrap.Get(),
					States: map[int]components.CodeBlockLineState{
						5: components.CodeBlockHighlighted, 6: components.CodeBlockHighlighted,
						7: components.CodeBlockHighlighted, 8: components.CodeBlockHighlighted,
						9: components.CodeBlockHighlighted,
					},
				})
			})
		})
	})
}

const buildOutput = `$ pnpm build
> next build

 ✓ Compiled successfully in 4.2s
 ✓ Generating static pages (12/12)

Route (app)                Size  First Load JS
┌ ○ /                    1.9 kB         112 kB
├ ○ /_not-found           993 B         103 kB
└ ƒ /api/chat             141 B         102 kB`

// Basic passes a string: one cheap text run per line.
func Basic() {
	ui.Column().Style(s.Width(448)).Children(func() {
		components.CodeBlock(func() {
			components.CodeBlockContent(buildOutput, components.CodeBlockContentProps{})
		})
	})
}

const installOutput = `$ pnpm add ai @ai-sdk/react zod
Packages: +14
Progress: resolved 412, reused 398, downloaded 14, added 14, done
Done in 2.8s using pnpm v10.18.0`

// Header titles the block and holds the copy action.
func Header() {
	ui.Column().Style(s.Width(448)).Children(func() {
		components.CodeBlock(func() {
			components.CodeBlockHeader("Terminal", terminalIcon, func() {
				components.CodeBlockCopyButton("pnpm add ai @ai-sdk/react zod")
			})
			components.CodeBlockContent(installOutput, components.CodeBlockContentProps{})
		})
	})
}

const lintOutput = `$ pnpm lint
apps/web/components/message-list.tsx
  18:22  error  'messages' is possibly 'undefined'. Add a guard before calling map  @typescript-eslint/no-unsafe-call
  42:7   warning  React Hook React.useEffect has a missing dependency: 'scrollToBottom'  react-hooks/exhaustive-deps

✖ 2 problems (1 error, 1 warning)`

var actionsWrap = ui.NewSignal(true)

// Actions holds any buttons; the wrap toggle keeps its state in the caller.
func Actions() {
	ui.Column().Style(s.Width(448)).Children(func() {
		ui.Dynamic(func() {
			components.CodeBlock(func() {
				components.CodeBlockHeader("Terminal", terminalIcon, func() {
					wrapToggle(actionsWrap)
					downloadButton(lintOutput)
					components.CodeBlockCopyButton(lintOutput)
				})
				components.CodeBlockContent(lintOutput, components.CodeBlockContentProps{Wrap: actionsWrap.Get()})
			})
		})
	})
}

const addOutput = `$ pnpm add ai @ai-sdk/react zod
Progress: resolved 412, reused 398, downloaded 14, added 14, done
dependencies:
+ @ai-sdk/react 3.0.12
+ ai 6.0.12
+ zod 4.1.12
Done in 2.8s using pnpm v10.18.0`

// Floating floats the copy action over a headerless block on hover.
func Floating() {
	ui.Column().Style(s.Width(448)).Children(func() {
		components.CodeBlock(func() {
			components.CodeBlockFloatingActions(func() {
				components.CodeBlockCopyButton(addOutput)
			})
			components.CodeBlockContent(addOutput, components.CodeBlockContentProps{})
		})
	})
}

const pkgJSON = `{
  "name": "chat",
  "private": true,
  "scripts": {
    "dev": "next dev",
    "build": "next build"
  }
}`

// LineNumbers draws the gutter.
func LineNumbers() {
	ui.Column().Style(s.Width(448)).Children(func() {
		components.CodeBlock(func() {
			components.CodeBlockContent(pkgJSON, components.CodeBlockContentProps{LineNumbers: true})
		})
	})
}

const dashboardSnippet = `  if (!session) {
    redirect("/login")
  }

  const projects = await db.project.findMany({
    where: { ownerId: session.user.id },
    orderBy: { updatedAt: "desc" },
  })

  return <ProjectList projects={projects} />
}`

// StartLine numbers a mid-file snippet from line 995.
func StartLine() {
	ui.Column().Style(s.Width(448)).Children(func() {
		components.CodeBlock(func() {
			components.CodeBlockHeader("app/dashboard/page.tsx", nil, nil)
			components.CodeBlockContent(dashboardSnippet, components.CodeBlockContentProps{
				LineNumbers: true, StartLine: 995,
			})
		})
	})
}

const tooLarge = `Error: The model "anthropic/claude-sonnet-4.5" returned an error: Request too large. The prompt is 212,431 tokens and the context window is 200,000 tokens. Remove some messages or summarize the conversation and try again.`

// Wrap contrasts a clipped long line with a folded one.
func Wrap() {
	ui.Column().Style(s.Width(448), s.Gap(16)).Children(func() {
		components.CodeBlock(func() {
			components.CodeBlockContent(tooLarge, components.CodeBlockContentProps{})
		})
		components.CodeBlock(func() {
			components.CodeBlockContent(tooLarge, components.CodeBlockContentProps{Wrap: true})
		})
	})
}

const nextConfig = `export default {
  experimental: {
    reactCompiler: true,
    viewTransition: true,
  },
  images: {
    remotePatterns: [{ hostname: "avatars.githubusercontent.com" }],
  },
}`

// Highlighted washes the called-out lines.
func Highlighted() {
	ui.Column().Style(s.Width(448)).Children(func() {
		components.CodeBlock(func() {
			components.CodeBlockContent(nextConfig, components.CodeBlockContentProps{
				LineNumbers: true,
				States: map[int]components.CodeBlockLineState{
					2: components.CodeBlockHighlighted, 3: components.CodeBlockHighlighted,
				},
			})
		})
	})
}

const patch = ` export function Greeting({ name }: { name: string }) {
-  return <p>Hello, {name}</p>
+  return <p className="text-sm text-muted-foreground">
+    Hello, {name}!
+  </p>
 }`

// Diff marks the changed lines with + and − and their tints.
func Diff() {
	// The marker is drawn by the state; the line text drops its own prefix.
	lines := strings.Split(patch, "\n")
	states := map[int]components.CodeBlockLineState{}
	for i, l := range lines {
		switch l[0] {
		case '+':
			states[i] = components.CodeBlockAdded
		case '-':
			states[i] = components.CodeBlockRemoved
		}
		if l[0] == '+' || l[0] == '-' || l[0] == ' ' {
			lines[i] = l[1:]
		}
	}
	code := strings.Join(lines, "\n")
	ui.Column().Style(s.Width(448)).Children(func() {
		components.CodeBlock(func() {
			components.CodeBlockHeader("components/greeting.tsx", nil, func() {
				components.CodeBlockCopyButton(patch)
			})
			components.CodeBlockContent(code, components.CodeBlockContentProps{States: states})
		})
	})
}

var logs = func() string {
	var b strings.Builder
	for i := 0; i < 40; i++ {
		if i > 0 {
			b.WriteByte('\n')
		}
		fmt.Fprintf(&b, "[%02d] GET /api/chat 200 in %dms", i+1, 12+(i*7)%40)
	}
	return b.String()
}()

// Height caps the content; it scrolls inside the block.
func Height() {
	ui.Column().Style(s.Width(448)).Children(func() {
		components.CodeBlock(func() {
			components.CodeBlockHeader("Logs", nil, func() {
				components.CodeBlockCopyButton(logs)
			})
			components.CodeBlockContent(logs, components.CodeBlockContentProps{MaxHeight: 192})
		})
	})
}

const chatCode = `"use client"

import * as React from "react"
import { useChat } from "@ai-sdk/react"

import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"

export function Chat() {
  const [input, setInput] = React.useState("")
  const { messages, sendMessage, status } = useChat()

  return (
    <div className="flex flex-col gap-4">
      {messages.map((message) => (
        <div key={message.id}>
          {message.parts.map((part, index) =>
            part.type === "text" ? <p key={index}>{part.text}</p> : null
          )}
        </div>
      ))}
      <form
        onSubmit={(event) => {
          event.preventDefault()
          sendMessage({ text: input })
          setInput("")
        }}
      >
        <Input value={input} onChange={(event) => setInput(event.target.value)} />
        <Button disabled={status !== "ready"}>Send</Button>
      </form>
    </div>
  )
}`

var expanded = ui.NewSignal(false)

// ShowMore caps the content while collapsed; the footer button expands it.
func ShowMore() {
	ui.Column().Style(s.Width(448)).Children(func() {
		ui.Dynamic(func() {
			components.CodeBlock(func() {
				components.CodeBlockHeader("components/chat.tsx", nil, func() {
					components.CodeBlockCopyButton(chatCode)
				})
				p := components.CodeBlockContentProps{LineNumbers: true}
				if !expanded.Get() {
					p.MaxHeight = 256
				}
				components.CodeBlockContent(chatCode, p)
				components.CodeBlockFooter(func() {
					ui.Row().Style(s.Grow(1), s.Justify(s.Center)).Children(func() {
						label := "Show more"
						if expanded.Get() {
							label = "Show less"
						}
						b := components.Button(label, components.ButtonProps{
							Variant: components.ButtonGhost, Size: components.ButtonSizeXS,
							Icon: chevronDown, Title: label,
						})
						b.OnClick(func() { expanded.Set(!expanded.Peek()) })
					})
				})
			})
		})
	})
}

const sizeOutput = `$ pnpm add ai @ai-sdk/react zod
Progress: resolved 412, reused 398, downloaded 14, added 14, done
Done in 2.8s using pnpm v10.18.0`

// Size contrasts the default block with the small one for tool output.
func Size() {
	ui.Column().Style(s.Width(448), s.Gap(16)).Children(func() {
		for _, small := range []bool{false, true} {
			small := small
			components.CodeBlockWith(components.CodeBlockProps{Small: small}, func() {
				components.CodeBlockHeader("Terminal", terminalIcon, func() {
					components.CodeBlockCopyButton(sizeOutput)
				})
				components.CodeBlockContent(sizeOutput, components.CodeBlockContentProps{Wrap: true})
			})
		}
	})
}

const typeError = `TypeError: Cannot read properties of undefined (reading 'map')
    at MessageList (components/message-list.tsx:18:22)
    at renderWithHooks (react-dom.development.js:16305:18)`

// Destructive tones the block for errors.
func Destructive() {
	ui.Column().Style(s.Width(448)).Children(func() {
		components.CodeBlockWith(components.CodeBlockProps{Destructive: true}, func() {
			components.CodeBlockHeader("Error", nil, func() {
				components.CodeBlockCopyButton(typeError)
			})
			components.CodeBlockContent(typeError, components.CodeBlockContentProps{Wrap: true})
		})
	})
}

var traceNodeOpen, traceDevOpen = ui.NewSignal(true), ui.NewSignal(true)

// Trace embeds small blocks as tool output inside collapsible steps.
func Trace() {
	ui.Column().Style(s.Width(448)).Children(func() {
		components.Trace(func() {
			components.TraceCollapsible(traceNodeOpen, terminalIcon, "Ran node --version", "", components.TraceDone, func() {
				components.CodeBlockWith(components.CodeBlockProps{Small: true}, func() {
					components.CodeBlockContent("$ node --version\nv24.18.0", components.CodeBlockContentProps{Wrap: true, MaxHeight: 256})
				})
			})
			components.TraceCollapsible(traceDevOpen, terminalIcon, "Failed to run pnpm dev", "", components.TraceError, func() {
				components.CodeBlockWith(components.CodeBlockProps{Small: true, Destructive: true}, func() {
					components.CodeBlockContent("$ pnpm dev\nError: listen EADDRINUSE: address already in use :::3000\n    at Server.setupListenHandle [as _listen2] (node:net:1908:16)",
						components.CodeBlockContentProps{Wrap: true, MaxHeight: 256})
				})
			})
		})
	})
}

var tabSel = ui.NewSignal(0)

var tabFiles = [3][2]string{
	{"app/api/chat/route.ts", `import { streamText } from "ai"

export async function POST(request: Request) {
  const { messages } = await request.json()
  const result = streamText({ model: "anthropic/claude-sonnet-4.5", messages })

  return result.toUIMessageStreamResponse()
}`},
	{"components/chat.tsx", `"use client"

import { useChat } from "@ai-sdk/react"

export function Chat() {
  const { messages } = useChat()

  return <MessageList messages={messages} />
}`},
	{".env.local", "AI_GATEWAY_API_KEY=your-api-key"},
}

// Tabs shows several files, one block per tab.
func Tabs() {
	ui.Column().Style(s.Width(448), s.Gap(12)).Children(func() {
		components.Tabs(tabSel, []string{"route.ts", "chat.tsx", ".env.local"})
		ui.Dynamic(func() {
			f := tabFiles[tabSel.Get()]
			components.CodeBlock(func() {
				components.CodeBlockHeader(f[0], nil, func() {
					components.CodeBlockCopyButton(f[1])
				})
				components.CodeBlockContent(f[1], components.CodeBlockContentProps{LineNumbers: true})
			})
		})
	})
}

const chatRoute = `import { streamText } from "ai"

export async function POST(request: Request) {
  const { messages } = await request.json()

  const result = streamText({
    model: "anthropic/claude-sonnet-4.5",
    messages,
  })

  return result.toUIMessageStreamResponse()
}`

// Message puts a block between paragraphs of a chat reply.
func Message() {
	tk := theme.TokensOf()
	ui.Column().Style(s.Width(448), s.Gap(16)).Children(func() {
		components.Message(components.MessageEnd, nil, func() {
			components.MessageContent(components.MessageEnd, func() {
				components.Bubble(components.BubbleProps{Variant: components.BubbleMuted, Align: components.BubbleEnd},
					"How do I stream a response?")
			})
		})
		components.Message(components.MessageStart, nil, func() {
			components.MessageContent(components.MessageStart, func() {
				ui.Text("Create a route handler that returns the stream:").Style(s.FontSize(14), s.TextColor(tk.Foreground))
				components.CodeBlock(func() {
					components.CodeBlockHeader("app/api/chat/route.ts", nil, func() {
						components.CodeBlockCopyButton(chatRoute)
					})
					components.CodeBlockContent(chatRoute, components.CodeBlockContentProps{})
				})
				ui.Text("The client reads it with useChat.").Style(s.FontSize(14), s.TextColor(tk.Foreground))
			})
		})
	})
}

// RTL lays the header out right to left; the code still reads left to right.
func RTL() {
	tk := theme.TokensOf()
	components.DirectionProvider(components.DirectionRightToLeft, func() {
		ui.Column().Style(s.Width(448), s.Gap(12)).Children(func() {
			ui.Text("ثبّت الحزم، ثم شغّل خادم التطوير.").Style(s.FontSize(14), s.TextColor(tk.Foreground))
			components.DirectionProvider(components.DirectionLeftToRight, func() {
				components.CodeBlock(func() {
					components.DirectionProvider(components.DirectionRightToLeft, func() {
						components.CodeBlockHeader("الطرفية", terminalIcon, func() {
							components.CodeBlockCopyButton("pnpm add ai @ai-sdk/react zod\npnpm dev")
						})
					})
					components.CodeBlockContent("pnpm add ai @ai-sdk/react zod\npnpm dev",
						components.CodeBlockContentProps{LineNumbers: true})
				})
			})
		})
	})
}
