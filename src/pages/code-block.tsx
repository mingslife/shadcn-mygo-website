import { CodeBlock } from "@/components/code-block"
import { ApiTable } from "@/components/component-page"
import { DocsPage, DocHeading, type TocItem } from "@/components/docs-page"
import { Example } from "@/components/example"
import demoSrc from "@catalog/codeblock/demos.go?raw"

const toc: TocItem[] = [
  ["installation", "Installation"],
  ["usage", "Usage"],
  ["composition", "Composition"],
  ["features", "Features"],
  ["basic", "Basic"],
  ["header", "Header"],
  ["actions", "Actions"],
  ["floating-actions", "Floating Actions"],
  ["line-numbers", "Line Numbers"],
  ["start-line", "Start Line"],
  ["wrap", "Wrap"],
  ["highlighted-lines", "Highlighted Lines"],
  ["diff", "Diff"],
  ["height", "Height"],
  ["show-more", "Show More"],
  ["size", "Size"],
  ["destructive", "Destructive"],
  ["trace", "Trace"],
  ["tabs", "Tabs"],
  ["message", "Message"],
  ["rtl", "RTL"],
  ["api-reference", "API Reference"],
]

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

function Box({
  title, lines, numbered = false, start = 1, highlighted = [], added = [], removed = [],
  destructive = false, small = false, wrap = false, className = "",
}: {
  title?: string; lines: string[]; numbered?: boolean; start?: number
  highlighted?: number[]; added?: number[]; removed?: number[]
  destructive?: boolean; small?: boolean; wrap?: boolean; className?: string
}) {
  const px = small ? "px-3" : "px-4"
  const text = small ? "text-xs" : "text-sm"
  return (
    <div className={`w-full overflow-hidden ${small ? "rounded-xl" : "rounded-2xl"} ring-1 ${destructive ? "bg-destructive/5 text-destructive ring-destructive/15" : "bg-muted text-foreground ring-foreground/5"} ${className}`}>
      {title && (
        <div className={`flex items-center gap-2 ${px} ${small ? "pt-3" : "pt-4"} text-sm font-medium ${destructive ? "text-destructive" : ""}`}>
          {title}
        </div>
      )}
      <pre className={`${px} ${title ? (small ? "pt-1.5" : "pt-2") : small ? "pt-3" : "pt-4"} ${small ? "pb-3" : "pb-4"} font-mono ${text} leading-relaxed ${wrap ? "whitespace-pre-wrap break-words" : "overflow-x-auto"}`}>
        {lines.map((l, i) => (
          <div
            key={i}
            className={`-mx-4 ${px} flex gap-3 ${added.includes(i) ? "bg-foreground/5" : removed.includes(i) ? "bg-destructive/10" : highlighted.includes(i) ? "bg-foreground/5" : ""}`}
          >
            {numbered && <span className="w-6 shrink-0 text-end text-muted-foreground select-none">{start + i}</span>}
            <span className="relative">
              {added.includes(i) && <span className="absolute -left-3 text-muted-foreground select-none">+</span>}
              {removed.includes(i) && <span className="absolute -left-3 text-destructive select-none">−</span>}
              {l || " "}
            </span>
          </div>
        ))}
      </pre>
    </div>
  )
}

const buildOutput = `$ pnpm build
> next build

 ✓ Compiled successfully in 4.2s
 ✓ Generating static pages (12/12)

Route (app)                Size  First Load JS
┌ ○ /                    1.9 kB         112 kB
├ ○ /_not-found           993 B         103 kB
└ ƒ /api/chat             141 B         102 kB`

const installOutput = `$ pnpm add ai @ai-sdk/react zod
Packages: +14
Progress: resolved 412, reused 398, downloaded 14, added 14, done
Done in 2.8s using pnpm v10.18.0`

const lintOutput = `$ pnpm lint
apps/web/components/message-list.tsx
  18:22  error  'messages' is possibly 'undefined'. Add a guard before calling map  @typescript-eslint/no-unsafe-call
  42:7   warning  React Hook React.useEffect has a missing dependency: 'scrollToBottom'  react-hooks/exhaustive-deps

✖ 2 problems (1 error, 1 warning)`

const pkgJSON = `{
  "name": "chat",
  "private": true,
  "scripts": {
    "dev": "next dev",
    "build": "next build"
  }
}`

const dashboardSnippet = `  if (!session) {
    redirect("/login")
  }

  const projects = await db.project.findMany({
    where: { ownerId: session.user.id },
    orderBy: { updatedAt: "desc" },
  })

  return <ProjectList projects={projects} />
}`

const tooLarge = `Error: The model "anthropic/claude-sonnet-4.5" returned an error: Request too large. The prompt is 212,431 tokens and the context window is 200,000 tokens. Remove some messages or summarize the conversation and try again.`

const nextConfig = `export default {
  experimental: {
    reactCompiler: true,
    viewTransition: true,
  },
  images: {
    remotePatterns: [{ hostname: "avatars.githubusercontent.com" }],
  },
}`

const patch = `export function Greeting({ name }: { name: string }) {
  return <p>Hello, {name}</p>
  return <p className="text-sm text-muted-foreground">
    Hello, {name}!
  </p>
}`

const logs = Array.from({ length: 40 }, (_, i) => `[${String(i + 1).padStart(2, "0")}] GET /api/chat 200 in ${12 + ((i * 7) % 40)}ms`)

const typeError = `TypeError: Cannot read properties of undefined (reading 'map')
    at MessageList (components/message-list.tsx:18:22)
    at renderWithHooks (react-dom.development.js:16305:18)`

export function CodeBlockPage() {
  return (
    <DocsPage
      title="Code Block"
      description="Displays code, terminal output and diffs with an optional header, line numbers and a copy button."
      toc={toc}
      prev={{ title: "Checkbox", to: "/docs/components/checkbox" }}
      next={{ title: "Collapsible", to: "/docs/components/collapsible" }}
    >
      <Example
        id="demo"
        demo="codeblock/demo"
        source={demoSrc}
        scroll
        height={480}
        preview={
          <div className="w-full max-w-lg">
            <Box title="app/api/chat/route.ts" lines={routeCode.split("\n")} numbered highlighted={[5, 6, 7, 8, 9]} />
          </div>
        }
      />
      <p>
        <code>CodeBlock</code> displays code, terminal output, logs and diffs. It has a
        header with a title and actions, line numbers, wrapping, diff and highlighted
        lines, and a small size for tool output in a <a href="/docs/components/trace">Trace</a>.
      </p>

      <DocHeading id="installation">Installation</DocHeading>
      <CodeBlock lang="bash" code="go get github.com/mingslife/shadcn-mygo" />

      <DocHeading id="usage">Usage</DocHeading>
      <CodeBlock lang="go" code={`import "github.com/mingslife/shadcn-mygo/components"`} />
      <CodeBlock
        lang="go"
        code={`components.CodeBlock(func() {
    components.CodeBlockHeader("Terminal", terminalIcon, func() {
        components.CodeBlockCopyButton(output)
    })
    components.CodeBlockContent(output, components.CodeBlockContentProps{})
})`}
      />

      <DocHeading id="composition">Composition</DocHeading>
      <CodeBlock
        lang="text"
        code={`components.CodeBlock
├── components.CodeBlockHeader (title, icon, actions)
├── components.CodeBlockFloatingActions (when there is no header)
├── components.CodeBlockContent
│   └── ContentProps.States (per-line variants)
└── components.CodeBlockFooter`}
      />
      <p>
        <code>CodeBlockContent</code> takes a string. Use <code>States</code> when you
        need line variants — added, removed or highlighted.
      </p>

      <DocHeading id="features">Features</DocHeading>
      <ul>
        <li><strong>It copies cleanly.</strong> Line numbers and diff markers are drawn separately from the code text.</li>
        <li><strong>It reads left to right.</strong> The content stays left to right; the header follows the page direction.</li>
        <li><strong>It fits where code shows up.</strong> Use it in a message, a Trace line, Tabs or a Dialog.</li>
        <li><strong>It scrolls inside.</strong> Cap the content with <code>MaxHeight</code> and it scrolls within the block.</li>
      </ul>

      <DocHeading id="basic">Basic</DocHeading>
      <p>Pass a string to <code>CodeBlockContent</code>: one monospaced line per newline.</p>
      <Example
        id="basic-example"
        demo="codeblock/basic"
        source={demoSrc}
        scroll
        height={330}
        preview={<div className="w-full max-w-md"><Box lines={buildOutput.split("\n")} /></div>}
      />

      <DocHeading id="header">Header</DocHeading>
      <p>
        <code>CodeBlockHeader</code> holds a title with an optional icon, and the
        actions. <code>CodeBlockCopyButton</code> copies its value.
      </p>
      <Example
        id="header-example"
        demo="codeblock/header"
        source={demoSrc}
        scroll
        height={240}
        preview={<div className="w-full max-w-md"><Box title="Terminal" lines={installOutput.split("\n")} /></div>}
      />

      <DocHeading id="actions">Actions</DocHeading>
      <p>
        The header&apos;s actions closure holds any number of buttons. For a wrap
        toggle, keep the state yourself and pass it to <code>Wrap</code>.
      </p>
      <Example
        id="actions-example"
        demo="codeblock/actions"
        source={demoSrc}
        scroll
        height={330}
        preview={<div className="w-full max-w-md"><Box title="Terminal" lines={lintOutput.split("\n")} wrap /></div>}
      />
      <CodeBlock
        lang="go"
        code={`wrap := ui.NewSignal(false)

ui.Dynamic(func() {
    components.CodeBlock(func() {
        components.CodeBlockHeader("Terminal", terminalIcon, func() {
            components.CodeBlockActionButton(wrapIcon, "Wrap lines").OnClick(func() {
                wrap.Set(!wrap.Peek())
            })
            components.CodeBlockCopyButton(output)
        })
        components.CodeBlockContent(output, components.CodeBlockContentProps{Wrap: wrap.Get()})
    })
})`}
      />

      <DocHeading id="floating-actions">Floating Actions</DocHeading>
      <p>
        Without a header, call <code>CodeBlockFloatingActions</code> inside the block.
        The actions float at the top end and stay hidden until the block is hovered.
      </p>
      <Example
        id="floating-example"
        demo="codeblock/floating"
        source={demoSrc}
        scroll
        height={280}
        preview={<div className="w-full max-w-md"><Box lines={installOutput.split("\n")} /></div>}
      />

      <DocHeading id="line-numbers">Line Numbers</DocHeading>
      <p>
        Add <code>LineNumbers</code> to <code>ContentProps</code>. The string is split
        into lines and numbered in the gutter.
      </p>
      <Example
        id="line-numbers-example"
        demo="codeblock/line-numbers"
        source={demoSrc}
        scroll
        height={280}
        preview={<div className="w-full max-w-md"><Box lines={pkgJSON.split("\n")} numbered /></div>}
      />

      <DocHeading id="start-line">Start Line</DocHeading>
      <p>
        Set <code>StartLine</code> to number lines from a given line, for a snippet
        from the middle of a file. The gutter grows to fit the widest number.
      </p>
      <Example
        id="start-line-example"
        demo="codeblock/start-line"
        source={demoSrc}
        scroll
        height={380}
        preview={<div className="w-full max-w-md"><Box title="app/dashboard/page.tsx" lines={dashboardSnippet.split("\n")} numbered start={995} /></div>}
      />

      <DocHeading id="wrap">Wrap</DocHeading>
      <p>
        Long lines clip by default. Add <code>Wrap</code> to fold them, which suits
        tool output and error messages.
      </p>
      <Example
        id="wrap-example"
        demo="codeblock/wrap"
        source={demoSrc}
        scroll
        height={330}
        preview={
          <div className="flex w-full max-w-md flex-col gap-4">
            <Box lines={[tooLarge]} />
            <Box lines={[tooLarge]} wrap />
          </div>
        }
      />

      <DocHeading id="highlighted-lines">Highlighted Lines</DocHeading>
      <p>
        Set <code>States</code> entries to <code>CodeBlockHighlighted</code> to call
        lines out with a wash.
      </p>
      <Example
        id="highlighted-example"
        demo="codeblock/highlighted"
        source={demoSrc}
        scroll
        height={330}
        preview={<div className="w-full max-w-md"><Box lines={nextConfig.split("\n")} numbered highlighted={[2, 3]} /></div>}
      />

      <DocHeading id="diff">Diff</DocHeading>
      <p>
        Set <code>CodeBlockAdded</code> or <code>CodeBlockRemoved</code> on a line.
        Each one adds a <code>+</code> or <code>−</code> marker and its tint.
      </p>
      <Example
        id="diff-example"
        demo="codeblock/diff"
        source={demoSrc}
        scroll
        height={280}
        preview={<div className="w-full max-w-md"><Box title="components/greeting.tsx" lines={patch.split("\n")} removed={[1]} added={[2, 3, 4]} /></div>}
      />

      <DocHeading id="height">Height</DocHeading>
      <p>
        Cap the height with <code>MaxHeight</code> on <code>ContentProps</code>. The
        content scrolls inside the block.
      </p>
      <Example
        id="height-example"
        demo="codeblock/height"
        source={demoSrc}
        scroll
        height={320}
        preview={<div className="w-full max-w-md"><Box title="Logs" lines={logs} className="max-h-64 overflow-y-auto" /></div>}
      />

      <DocHeading id="show-more">Show More</DocHeading>
      <p>
        <code>CodeBlockFooter</code> is a slot below the content. For Show More, cap
        the content while it is collapsed and put a ghost XS button in the footer.
      </p>
      <Example
        id="show-more-example"
        demo="codeblock/show-more"
        source={demoSrc}
        scroll
        height={430}
        preview={<div className="w-full max-w-md"><Box title="components/chat.tsx" lines={routeCode.split("\n")} numbered className="max-h-80 overflow-y-hidden" /></div>}
      />

      <DocHeading id="size">Size</DocHeading>
      <p>
        Use <code>CodeBlockProps.Small</code> for tool and Trace output. It has
        tighter padding and 12px text.
      </p>
      <Example
        id="size-example"
        demo="codeblock/size"
        source={demoSrc}
        scroll
        height={380}
        preview={
          <div className="flex w-full max-w-md flex-col gap-4">
            <Box title="Terminal" lines={installOutput.split("\n")} wrap />
            <Box title="Terminal" lines={installOutput.split("\n")} wrap small />
          </div>
        }
      />

      <DocHeading id="destructive">Destructive</DocHeading>
      <p>
        Use <code>CodeBlockProps.Destructive</code> for errors and failed output.
      </p>
      <Example
        id="destructive-example"
        demo="codeblock/destructive"
        source={demoSrc}
        scroll
        height={240}
        preview={<div className="w-full max-w-md"><Box title="Error" lines={typeError.split("\n")} wrap destructive /></div>}
      />

      <DocHeading id="trace">Trace</DocHeading>
      <p>
        Put a small <code>CodeBlock</code> in a <code>TraceCollapsible</code> for tool
        and terminal output; add <code>Wrap</code> and a <code>MaxHeight</code> so
        long output wraps and scrolls inside the trace.
      </p>
      <Example
        id="trace-example"
        demo="codeblock/trace"
        source={demoSrc}
        scroll
        height={330}
        preview={
          <div className="flex w-full max-w-md flex-col gap-2 text-sm text-muted-foreground">
            <span>Ran node --version</span>
            <Box lines={["$ node --version", "v24.18.0"]} small wrap />
            <span className="text-destructive">Failed to run pnpm dev</span>
            <Box lines={["$ pnpm dev", "Error: listen EADDRINUSE: address already in use :::3000"]} small wrap destructive />
          </div>
        }
      />

      <DocHeading id="tabs">Tabs</DocHeading>
      <p>
        Show several files with <a href="/docs/components/tabs">Tabs</a>, one{" "}
        <code>CodeBlock</code> per tab.
      </p>
      <Example
        id="tabs-example"
        demo="codeblock/tabs"
        source={demoSrc}
        scroll
        height={380}
        preview={
          <div className="flex w-full max-w-md flex-col gap-3">
            <div className="flex gap-1 rounded-lg bg-muted p-1 text-sm">
              <span className="rounded-md bg-background px-3 py-1 font-medium shadow-sm">route.ts</span>
              <span className="px-3 py-1 text-muted-foreground">chat.tsx</span>
              <span className="px-3 py-1 text-muted-foreground">.env.local</span>
            </div>
            <Box title="app/api/chat/route.ts" lines={routeCode.split("\n").slice(0, 8)} numbered />
          </div>
        }
      />

      <DocHeading id="message">Message</DocHeading>
      <p>
        Put a <code>CodeBlock</code> between paragraphs inside a{" "}
        <a href="/docs/components/message">Message</a>.
      </p>
      <Example
        id="message-example"
        demo="codeblock/message"
        source={demoSrc}
        scroll
        height={480}
        preview={
          <div className="flex w-full max-w-md flex-col gap-4 text-sm">
            <div className="self-end rounded-2xl bg-muted px-4 py-2">How do I stream a response?</div>
            <p>Create a route handler that returns the stream:</p>
            <Box title="app/api/chat/route.ts" lines={routeCode.split("\n").slice(0, 8)} />
            <p>The client reads it with useChat.</p>
          </div>
        }
      />

      <DocHeading id="rtl">RTL</DocHeading>
      <p>
        Wrap the page in <code>components.DirectionProvider</code> with{" "}
        <code>components.DirectionRightToLeft</code>. Code always reads left to
        right; the header follows the page direction.
      </p>
      <Example
        id="rtl-example"
        demo="codeblock/rtl"
        source={demoSrc}
        scroll
        height={280}
        preview={
          <div dir="rtl" className="flex w-full max-w-md flex-col gap-3 text-sm">
            <p>ثبّت الحزم، ثم شغّل خادم التطوير.</p>
            <div dir="ltr"><Box title="الطرفية" lines={["pnpm add ai @ai-sdk/react zod", "pnpm dev"]} numbered /></div>
          </div>
        }
      />

      <DocHeading id="api-reference">API Reference</DocHeading>
      <h3>CodeBlock / CodeBlockWith</h3>
      <p>The surface that holds the header, the content and the footer.</p>
      <ApiTable
        rows={[
          ["Destructive", "bool", "false"],
          ["Small", "bool", "false"],
        ]}
      />
      <h3>CodeBlockHeader</h3>
      <p>A row above the content: an optional icon, a truncating title, and actions.</p>
      <ApiTable
        rows={[
          ["title", "string", "—"],
          ["icon", "*ui.SVG", "nil"],
          ["actions", "func()", "nil"],
        ]}
      />
      <h3>CodeBlockContent</h3>
      <p>The code, one monospaced line per newline.</p>
      <ApiTable
        rows={[
          ["code", "string", "—"],
          ["LineNumbers", "bool", "false"],
          ["StartLine", "int", "1"],
          ["States", "map[int]LineState", "nil"],
          ["Wrap", "bool", "false"],
          ["MaxHeight", "float32", "0 (uncapped)"],
        ]}
      />
      <h3>CopyButton / FloatingActions / Footer</h3>
      <p>
        The ghost copy action (clipboard, then a check for two seconds); the actions
        floating over a headerless block on hover; and the bottom slot.
      </p>
      <ApiTable
        rows={[
          ["value", "string", "—"],
          ["actions / content", "func()", "—"],
        ]}
      />
    </DocsPage>
  )
}
