import { ArrowUpRight, Brain, CheckCircle2, ChevronRight, Circle, CircleAlert, FilePen, FileText, GitBranch, GitCommitHorizontal, Globe, LoaderCircle, Search, Terminal } from "lucide-react"
import { CodeBlock } from "@/components/code-block"
import { ApiTable } from "@/components/component-page"
import { DocsPage, DocHeading, type TocItem } from "@/components/docs-page"
import { Example } from "@/components/example"
import conversationSrc from "@catalog/trace/conversation.go?raw"
import examplesSrc from "@catalog/trace/examples.go?raw"

type PreviewLine = {
  icon?: typeof Search
  title: string
  description?: string
  status?: "running" | "error" | "pending"
  expandable?: boolean
  external?: boolean
  indent?: boolean
}

type Section = {
  id: string
  title: string
  description: string
  demo: string
  lines: PreviewLine[]
  height?: number
}

const sections: Section[] = [
  { id: "trace-line", title: "Trace Line", demo: "static", description: "Use a line on its own for a step with no detail to show.", lines: [
    { icon: GitBranch, title: "Created branch fix/frozen-lockfile" },
  ] },
  { id: "status", title: "Status", demo: "status", description: "Use a status for work that is running, failed, or pending.", lines: [
    { icon: CheckCircle2, title: "Ran pnpm install" },
    { icon: CircleAlert, title: "Failed to run pnpm lint", status: "error" },
    { icon: LoaderCircle, title: "Running pnpm build", status: "running" },
    { icon: Circle, title: "Run pnpm test", status: "pending" },
  ] },
  { id: "description", title: "Description", demo: "description", description: "Add secondary text such as a diff stat, a duration, or a count after the title.", lines: [
    { icon: FilePen, title: "Edited components/settings/notification-preferences-form.tsx", description: "+48 −12" },
    { icon: Terminal, title: "Ran pnpm test", description: "14s" },
    { icon: Search, title: "Searched for useChat", description: "8 results" },
  ] },
  { id: "collapsible", title: "Collapsible", demo: "collapsible", description: "Expand a line to show more detail.", lines: [
    { icon: Terminal, title: "Ran node --version", expandable: true },
  ] },
  { id: "open-state", title: "Open State", demo: "open", description: "Start a row open or control its state from another action.", lines: [
    { icon: Terminal, title: "Ran node --version", expandable: true },
    { title: "$ node --version   v24.18.0", indent: true },
    { icon: Terminal, title: "Ran pnpm --version", expandable: true },
    { title: "Show the pnpm output" },
  ] },
  { id: "link", title: "Link", demo: "link", description: "Use a line as a link to a file or an external page. This catalog shows the internal file reference in a dialog.", lines: [
    { icon: FileText, title: "Read apps/v4/lib/docs.ts", expandable: true },
    { icon: Globe, title: "Install Astro | docs.astro.build", external: true },
  ] },
  { id: "dialog", title: "Dialog", demo: "dialog", description: "Open a dialog from a line to show related detail.", lines: [
    { icon: Globe, title: "Searched the web for cache keys", expandable: true },
  ], height: 420 },
  { id: "sheet", title: "Sheet", demo: "sheet", description: "Use the same line as the trigger for a sheet.", lines: [
    { icon: Search, title: "Explored 4 files", expandable: true },
  ], height: 420 },
  { id: "group", title: "Group", demo: "group", description: "Group adjacent steps in a trace.", lines: [
    { icon: Search, title: "Searched for minimumReleaseAge" },
    { icon: FileText, title: "Read pnpm-workspace.yaml" },
    { icon: Terminal, title: "Ran pnpm install" },
  ] },
  { id: "sources", title: "Sources", demo: "sources", description: "Show source links inside an expandable row.", lines: [
    { icon: Globe, title: "Used 3 sources", expandable: true },
    { icon: Globe, title: "Install Astro | docs.astro.build", external: true, indent: true },
    { icon: Globe, title: "create-astro | npmjs.com", external: true, indent: true },
    { icon: Globe, title: "Settings: minimumReleaseAge | pnpm.io", external: true, indent: true },
  ] },
  { id: "chain-of-thought", title: "Chain of Thought", demo: "steps", description: "Compose a summary with nested step rows.", lines: [
    { title: "Looking into the slow deploy", status: "running", expandable: true },
    { icon: Search, title: "Searched for the checkout build log", expandable: true, indent: true },
    { icon: FileText, title: "Read the last twelve deploys", expandable: true, indent: true },
    { icon: Search, title: "Searching for the cache key", status: "running", expandable: true, indent: true },
  ] },
  { id: "commit", title: "Commit", demo: "commit", description: "Show changed files and their line counts under a commit.", lines: [
    { icon: GitCommitHorizontal, title: "Committed a1b2c3: Fix the login redirect", expandable: true },
    { icon: FilePen, title: "Edited app/login/page.tsx", description: "+2 −2", expandable: true, indent: true },
    { icon: FilePen, title: "Added lib/auth/redirect.ts", description: "+7 −0", expandable: true, indent: true },
  ], height: 420 },
  { id: "whole-turn", title: "Whole Turn", demo: "turn", description: "Combine a turn summary, nested rows, and text between steps.", lines: [
    { title: "Worked for 2m 4s, 1 command failed", status: "error", expandable: true },
    { icon: Brain, title: "Thought", description: "12s", expandable: true, indent: true },
    { icon: Terminal, title: "Ran 2 commands, 1 failed", status: "error", expandable: true, indent: true },
    { icon: FileText, title: "Read apps/v4/lib/docs.ts", expandable: true, indent: true },
  ], height: 420 },
  { id: "reasoning", title: "Reasoning", demo: "thinking", description: "Represent an assistant's reasoning as a trace row. This example simulates the response locally.", lines: [
    { icon: Brain, title: "Thought", expandable: true },
  ], height: 420 },
  { id: "tool", title: "Tool", demo: "tool-calls", description: "Represent tool calls and their results as trace rows. This example simulates the results without running commands.", lines: [
    { icon: Terminal, title: "Ran node --version", expandable: true },
    { icon: Terminal, title: "Ran npm --version", expandable: true },
    { icon: Terminal, title: "Failed to run pnpm --version", status: "error", expandable: true },
  ], height: 420 },
]

const toc: TocItem[] = [
  ["built-with-trace", "Built with Trace"], ["installation", "Installation"], ["usage", "Usage"],
  ["composition", "Composition"], ["features", "Features"],
  ...sections.map((s): TocItem => [s.id, s.title]),
  ["accessibility", "Accessibility"], ["api-reference", "API Reference"],
]

function TracePreview({ lines }: { lines: PreviewLine[] }) {
  return (
    <div className="flex w-full max-w-sm flex-col gap-1.5 text-sm text-muted-foreground">
      {lines.map(({ icon: Icon, title, description, status, expandable, external, indent }, index) => (
        <div key={`${title}-${index}`} className={`flex min-w-0 items-center gap-1.5 ${indent ? "ml-2 border-l pl-3" : ""} ${status === "error" ? "text-destructive" : ""} ${status === "pending" ? "opacity-60" : ""}`}>
          {Icon && <Icon aria-hidden="true" className={`size-4 shrink-0 ${Icon === LoaderCircle ? "animate-spin" : ""}`} />}
          <span className="min-w-0 truncate">{title}</span>
          {description && <span className="shrink-0 text-xs">{description}</span>}
          {expandable && <ChevronRight aria-hidden="true" className="size-4 shrink-0" />}
          {external && <ArrowUpRight aria-hidden="true" className="size-4 shrink-0" />}
        </div>
      ))}
    </div>
  )
}

export function TracePage() {
  return (
    <DocsPage
      title="Trace"
      description="The building block for reasoning, tool calls, sources and more."
      toc={toc}
      prev={{ title: "Tooltip", to: "/docs/components/tooltip" }}
      next={{ title: "Typography", to: "/docs/components/typography" }}
    >
      <Example id="demo" demo="trace/demo" source={conversationSrc} height={520}
        preview={
          <div className="flex w-full max-w-sm flex-col gap-4 text-sm">
            <p className="self-end rounded-2xl bg-muted px-4 py-2">Why does pnpm install fail in CI?</p>
            <TracePreview lines={[
              { icon: Brain, title: "Thought for 5s", expandable: true },
              { icon: CheckCircle2, title: "Ran pnpm --version", expandable: true },
              { icon: CheckCircle2, title: "Ran git diff --stat", expandable: true },
              { icon: CircleAlert, title: "Failed to run pnpm install --frozen-lockfile", status: "error", expandable: true },
              { icon: Globe, title: "Used 2 sources", expandable: true },
            ]} />
            <p>The last commit bumped a version in package.json without updating pnpm-lock.yaml, so the frozen install fails. Run pnpm install locally and commit the lockfile.</p>
            <span className="self-start rounded-lg border px-3 py-1.5">Replay</span>
          </div>
        }
      />
      <p>Trace is a list of lines, each with an icon, a title, and optional description and status. A line can expand to show detail or serve as the trigger for another view.</p>
      <p>Use Trace for the steps an agent takes, such as calling a tool, running a subagent, or editing a file.</p>

      <DocHeading id="built-with-trace">Built with Trace</DocHeading>
      <p>Compose traces into patterns such as Chain of Thought, Plan, Queue, Reasoning, Sources, Stack Trace, Subagent, Task, Terminal, Test Results, and Tool.</p>

      <DocHeading id="installation">Installation</DocHeading>
      <CodeBlock lang="bash" code="go get github.com/mingslife/shadcn-mygo" />

      <DocHeading id="usage">Usage</DocHeading>
      <p>Use a line for a single step, or a collapsible line for details.</p>
      <CodeBlock lang="go" code={`import "github.com/mingslife/shadcn-mygo/components"

open := ui.NewSignal(false)
components.Trace(func() {
    components.TraceLine(nil, "Searched for minimumReleaseAge", "", components.TraceDone)
    components.TraceCollapsible(open, nil, "Ran node --version", "", components.TraceDone, func() {
        components.TraceLine(nil, "v24.18.0", "", components.TraceDone)
    })
})`} />

      <DocHeading id="composition">Composition</DocHeading>
      <p>A trace contains lines; a collapsible line contains its own detail. In Go, the line's icon, title, description, and status are passed as arguments.</p>
      <CodeBlock lang="text" code={`Trace
├── TraceLine (icon, title, description, status)
└── TraceCollapsible (open, icon, title, description, status)
    └── content`} />

      <DocHeading id="features">Features</DocHeading>
      <p>Compose rows for reasoning, tool calls, sources, plans and tasks. Use status to show progress or errors, and nest collapsible rows to reveal details.</p>

      {sections.map((section) => (
        <section key={section.id}>
          <DocHeading id={section.id}>{section.title}</DocHeading>
          <p>{section.description}</p>
          <Example id={`${section.id}-example`} demo={`trace/${section.demo}`} source={section.demo === "thinking" || section.demo === "tool-calls" ? conversationSrc : examplesSrc}
            height={section.height ?? 300} preview={<TracePreview lines={section.lines} />}
          />
        </section>
      ))}

      <DocHeading id="accessibility">Accessibility</DocHeading>
      <p>Write titles as sentences that say what happened. Include running or failure state in the title, rather than relying on color alone. Interactive rows should provide the appropriate keyboard behavior and accessible name.</p>

      <DocHeading id="api-reference">API Reference</DocHeading>
      <h3>Trace</h3>
      <p><code>Trace(content)</code> stacks trace rows.</p>
      <h3>TraceLine</h3>
      <p><code>TraceLine(icon, title, desc, status)</code> draws a single row.</p>
      <ApiTable rows={[
        ["icon", "*ui.SVG", "nil"],
        ["title, desc", "string", "—"],
        ["status", "TraceStatus", "TraceDone"],
      ]} />
      <h3>TraceCollapsible</h3>
      <p><code>TraceCollapsible(open, icon, title, desc, status, content)</code> shows or hides nested content using the supplied state.</p>
      <ApiTable rows={[
        ["open", "*ui.Signal[bool]", "—"],
        ["icon", "*ui.SVG", "nil"],
        ["title, desc", "string", "—"],
        ["status", "TraceStatus", "TraceDone"],
        ["content", "func()", "—"],
      ]} />
      <h3>Status</h3>
      <p><code>TraceDone</code>, <code>TraceRunning</code>, <code>TraceError</code> and <code>TracePending</code> describe the step's state. Running titles shimmer unless reduced motion is enabled; a running line without an icon shows a spinner.</p>
    </DocsPage>
  )
}
