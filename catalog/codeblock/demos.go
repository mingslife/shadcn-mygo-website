package codeblock

import (
	"fmt"
	"net/url"
	"strings"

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

// wrapToggle is the circular wrap action; it flips *wrap.
func wrapToggle(c *ui.Context, wrap *bool) {
	if components.CodeBlockActionButton(c, wrapIcon, "Wrap lines").Clicked() {
		*wrap = !*wrap
	}
}

// downloadButton is the circular download action; it opens the code as a
// data URL, the closest MyGo has to the docs' blob download.
func downloadButton(c *ui.Context, code string) {
	if components.CodeBlockActionButton(c, downloadIcon, "Download").Clicked() {
		c.OpenURL("data:text/plain;charset=utf-8," + url.QueryEscape(code))
	}
}

var heroWrap bool

// Demo is the docs' hero: a route handler with line numbers, the streamText
// call highlighted, and wrap and copy actions.
func Demo(c *ui.Context) {
	ui.Column(c).Width(512).Children(func() {
		components.CodeBlock(c, func() {
			components.CodeBlockHeader(c, "app/api/chat/route.ts", fileCodeIcon, func() {
				wrapToggle(c, &heroWrap)
				downloadButton(c, routeCode)
				components.CodeBlockCopyButton(c, routeCode)
			})
			components.CodeBlockContent(c, routeCode, components.CodeBlockContentProps{
				LineNumbers: true, Wrap: heroWrap,
				States: map[int]components.CodeBlockLineState{
					5: components.CodeBlockHighlighted, 6: components.CodeBlockHighlighted,
					7: components.CodeBlockHighlighted, 8: components.CodeBlockHighlighted,
					9: components.CodeBlockHighlighted,
				},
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
func Basic(c *ui.Context) {
	ui.Column(c).Width(448).Children(func() {
		components.CodeBlock(c, func() {
			components.CodeBlockContent(c, buildOutput, components.CodeBlockContentProps{})
		})
	})
}

const installOutput = `$ pnpm add ai @ai-sdk/react zod
Packages: +14
Progress: resolved 412, reused 398, downloaded 14, added 14, done
Done in 2.8s using pnpm v10.18.0`

// Header titles the block and holds the copy action.
func Header(c *ui.Context) {
	ui.Column(c).Width(448).Children(func() {
		components.CodeBlock(c, func() {
			components.CodeBlockHeader(c, "Terminal", terminalIcon, func() {
				components.CodeBlockCopyButton(c, "pnpm add ai @ai-sdk/react zod")
			})
			components.CodeBlockContent(c, installOutput, components.CodeBlockContentProps{})
		})
	})
}

const lintOutput = `$ pnpm lint
apps/web/components/message-list.tsx
  18:22  error  'messages' is possibly 'undefined'. Add a guard before calling map  @typescript-eslint/no-unsafe-call
  42:7   warning  React Hook React.useEffect has a missing dependency: 'scrollToBottom'  react-hooks/exhaustive-deps

✖ 2 problems (1 error, 1 warning)`

var actionsWrap = true

// Actions holds any buttons; the wrap toggle keeps its state in the caller.
func Actions(c *ui.Context) {
	ui.Column(c).Width(448).Children(func() {
		components.CodeBlock(c, func() {
			components.CodeBlockHeader(c, "Terminal", terminalIcon, func() {
				wrapToggle(c, &actionsWrap)
				downloadButton(c, lintOutput)
				components.CodeBlockCopyButton(c, lintOutput)
			})
			components.CodeBlockContent(c, lintOutput, components.CodeBlockContentProps{Wrap: actionsWrap})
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
func Floating(c *ui.Context) {
	ui.Column(c).Width(448).Children(func() {
		components.CodeBlock(c, func() {
			components.CodeBlockFloatingActions(c, func() {
				components.CodeBlockCopyButton(c, addOutput)
			})
			components.CodeBlockContent(c, addOutput, components.CodeBlockContentProps{})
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
func LineNumbers(c *ui.Context) {
	ui.Column(c).Width(448).Children(func() {
		components.CodeBlock(c, func() {
			components.CodeBlockContent(c, pkgJSON, components.CodeBlockContentProps{LineNumbers: true})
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
func StartLine(c *ui.Context) {
	ui.Column(c).Width(448).Children(func() {
		components.CodeBlock(c, func() {
			components.CodeBlockHeader(c, "app/dashboard/page.tsx", nil, nil)
			components.CodeBlockContent(c, dashboardSnippet, components.CodeBlockContentProps{
				LineNumbers: true, StartLine: 995,
			})
		})
	})
}

const tooLarge = `Error: The model "anthropic/claude-sonnet-4.5" returned an error: Request too large. The prompt is 212,431 tokens and the context window is 200,000 tokens. Remove some messages or summarize the conversation and try again.`

// Wrap contrasts a clipped long line with a folded one.
func Wrap(c *ui.Context) {
	ui.Column(c).Width(448).Gap(16).Children(func() {
		components.CodeBlock(c, func() {
			components.CodeBlockContent(c, tooLarge, components.CodeBlockContentProps{})
		})
		components.CodeBlock(c, func() {
			components.CodeBlockContent(c, tooLarge, components.CodeBlockContentProps{Wrap: true})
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
func Highlighted(c *ui.Context) {
	ui.Column(c).Width(448).Children(func() {
		components.CodeBlock(c, func() {
			components.CodeBlockContent(c, nextConfig, components.CodeBlockContentProps{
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
func Diff(c *ui.Context) {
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
	ui.Column(c).Width(448).Children(func() {
		components.CodeBlock(c, func() {
			components.CodeBlockHeader(c, "components/greeting.tsx", nil, func() {
				components.CodeBlockCopyButton(c, patch)
			})
			components.CodeBlockContent(c, code, components.CodeBlockContentProps{States: states})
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
func Height(c *ui.Context) {
	ui.Column(c).Width(448).Children(func() {
		components.CodeBlock(c, func() {
			components.CodeBlockHeader(c, "Logs", nil, func() {
				components.CodeBlockCopyButton(c, logs)
			})
			components.CodeBlockContent(c, logs, components.CodeBlockContentProps{MaxHeight: 192})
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

var expanded bool

// ShowMore caps the content while collapsed; the footer button expands it.
func ShowMore(c *ui.Context) {
	ui.Column(c).Width(448).Children(func() {
		components.CodeBlock(c, func() {
			components.CodeBlockHeader(c, "components/chat.tsx", nil, func() {
				components.CodeBlockCopyButton(c, chatCode)
			})
			p := components.CodeBlockContentProps{LineNumbers: true}
			if !expanded {
				p.MaxHeight = 256
			}
			components.CodeBlockContent(c, chatCode, p)
			components.CodeBlockFooter(c, func() {
				ui.Row(c).Grow(1).Justify(ui.Center).Children(func() {
					label := "Show more"
					if expanded {
						label = "Show less"
					}
					b := components.Button(c, label, components.ButtonProps{
						Variant: components.ButtonGhost, Size: components.ButtonSizeXS,
						Icon: chevronDown, Title: label,
					})
					if b.Clicked() {
						expanded = !expanded
					}
				})
			})
		})
	})
}

const sizeOutput = `$ pnpm add ai @ai-sdk/react zod
Progress: resolved 412, reused 398, downloaded 14, added 14, done
Done in 2.8s using pnpm v10.18.0`

// Size contrasts the default block with the small one for tool output.
func Size(c *ui.Context) {
	ui.Column(c).Width(448).Gap(16).Children(func() {
		for _, small := range []bool{false, true} {
			small := small
			components.CodeBlockWith(c, components.CodeBlockProps{Small: small}, func() {
				components.CodeBlockHeader(c, "Terminal", terminalIcon, func() {
					components.CodeBlockCopyButton(c, sizeOutput)
				})
				components.CodeBlockContent(c, sizeOutput, components.CodeBlockContentProps{Wrap: true})
			})
		}
	})
}

const typeError = `TypeError: Cannot read properties of undefined (reading 'map')
    at MessageList (components/message-list.tsx:18:22)
    at renderWithHooks (react-dom.development.js:16305:18)`

// Destructive tones the block for errors.
func Destructive(c *ui.Context) {
	ui.Column(c).Width(448).Children(func() {
		components.CodeBlockWith(c, components.CodeBlockProps{Destructive: true}, func() {
			components.CodeBlockHeader(c, "Error", nil, func() {
				components.CodeBlockCopyButton(c, typeError)
			})
			components.CodeBlockContent(c, typeError, components.CodeBlockContentProps{Wrap: true})
		})
	})
}

var traceNodeOpen, traceDevOpen = true, true

// Trace embeds small blocks as tool output inside collapsible steps.
func Trace(c *ui.Context) {
	ui.Column(c).Width(448).Children(func() {
		components.Trace(c, func() {
			components.TraceCollapsible(c, &traceNodeOpen, terminalIcon, "Ran node --version", "", components.TraceDone, func() {
				components.CodeBlockWith(c, components.CodeBlockProps{Small: true}, func() {
					components.CodeBlockContent(c, "$ node --version\nv24.18.0", components.CodeBlockContentProps{Wrap: true, MaxHeight: 256})
				})
			})
			components.TraceCollapsible(c, &traceDevOpen, terminalIcon, "Failed to run pnpm dev", "", components.TraceError, func() {
				components.CodeBlockWith(c, components.CodeBlockProps{Small: true, Destructive: true}, func() {
					components.CodeBlockContent(c, "$ pnpm dev\nError: listen EADDRINUSE: address already in use :::3000\n    at Server.setupListenHandle [as _listen2] (node:net:1908:16)",
						components.CodeBlockContentProps{Wrap: true, MaxHeight: 256})
				})
			})
		})
	})
}

var tabSel int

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
func Tabs(c *ui.Context) {
	ui.Column(c).Width(448).Gap(12).Children(func() {
		components.Tabs(c, &tabSel, []string{"route.ts", "chat.tsx", ".env.local"})
		f := tabFiles[tabSel]
		components.CodeBlock(c, func() {
			components.CodeBlockHeader(c, f[0], nil, func() {
				components.CodeBlockCopyButton(c, f[1])
			})
			components.CodeBlockContent(c, f[1], components.CodeBlockContentProps{LineNumbers: true})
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
func Message(c *ui.Context) {
	tk := theme.TokensOf(c)
	ui.Column(c).Width(448).Gap(16).Children(func() {
		components.Message(c, components.MessageEnd, nil, func() {
			components.MessageContent(c, components.MessageEnd, func() {
				components.Bubble(c, components.BubbleProps{Variant: components.BubbleMuted, Align: components.BubbleEnd},
					"How do I stream a response?")
			})
		})
		components.Message(c, components.MessageStart, nil, func() {
			components.MessageContent(c, components.MessageStart, func() {
				ui.Text(c, "Create a route handler that returns the stream:").FontSize(14).
					TextColor(tk.Foreground)
				components.CodeBlock(c, func() {
					components.CodeBlockHeader(c, "app/api/chat/route.ts", nil, func() {
						components.CodeBlockCopyButton(c, chatRoute)
					})
					components.CodeBlockContent(c, chatRoute, components.CodeBlockContentProps{})
				})
				ui.Text(c, "The client reads it with useChat.").FontSize(14).
					TextColor(tk.Foreground)
			})
		})
	})
}

// RTL lays the header out right to left; the code still reads left to right.
func RTL(c *ui.Context) {
	tk := theme.TokensOf(c)
	components.DirectionProvider(c, components.DirectionRightToLeft, func() {
		ui.Column(c).Width(448).Gap(12).Children(func() {
			ui.Text(c, "ثبّت الحزم، ثم شغّل خادم التطوير.").FontSize(14).
				TextColor(tk.Foreground)
			components.DirectionProvider(c, components.DirectionLeftToRight, func() {
				components.CodeBlock(c, func() {
					components.DirectionProvider(c, components.DirectionRightToLeft, func() {
						components.CodeBlockHeader(c, "الطرفية", terminalIcon, func() {
							components.CodeBlockCopyButton(c, "pnpm add ai @ai-sdk/react zod\npnpm dev")
						})
					})
					components.CodeBlockContent(c, "pnpm add ai @ai-sdk/react zod\npnpm dev",
						components.CodeBlockContentProps{LineNumbers: true})
				})
			})
		})
	})
}
