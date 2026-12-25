import { CodeBlock } from "@/components/code-block"
import { ApiTable } from "@/components/component-page"
import { DocsPage, DocHeading, type TocItem } from "@/components/docs-page"
import { Example } from "@/components/example"
import conversationSrc from "@catalog/trace/conversation.go?raw"
import examplesSrc from "@catalog/trace/examples.go?raw"

type Section = {
  id: string
  title: string
  description: string
  demo: string
  height?: number
}

const sections: Section[] = [
  { id: "trace-line", title: "Trace Line", demo: "static", description: "Use a line on its own for a step with no detail to show." },
  { id: "status", title: "Status", demo: "status", description: "Use a status for work that is running, failed, or pending." },
  { id: "description", title: "Description", demo: "description", description: "Add secondary text such as a diff stat, a duration, or a count after the title." },
  { id: "collapsible", title: "Collapsible", demo: "collapsible", description: "Expand a line to show more detail." },
  { id: "open-state", title: "Open State", demo: "open", description: "Start a row open or control its state from another action." },
  { id: "link", title: "Link", demo: "link", description: "Use a line as a link to a file or an external page. This catalog shows the internal file reference in a dialog." },
  { id: "dialog", title: "Dialog", demo: "dialog", description: "Open a dialog from a line to show related detail.", height: 420 },
  { id: "sheet", title: "Sheet", demo: "sheet", description: "Use the same line as the trigger for a sheet.", height: 420 },
  { id: "group", title: "Group", demo: "group", description: "Group adjacent steps in a trace." },
  { id: "sources", title: "Sources", demo: "sources", description: "Show source links inside an expandable row." },
  { id: "chain-of-thought", title: "Chain of Thought", demo: "steps", description: "Compose a summary with nested step rows." },
  { id: "commit", title: "Commit", demo: "commit", description: "Show changed files and their line counts under a commit.", height: 420 },
  { id: "whole-turn", title: "Whole Turn", demo: "turn", description: "Combine a turn summary, nested rows, and text between steps.", height: 420 },
  { id: "reasoning", title: "Reasoning", demo: "thinking", description: "Represent an assistant's reasoning as a trace row. This example simulates the response locally.", height: 420 },
  { id: "tool", title: "Tool", demo: "tool-calls", description: "Represent tool calls and their results as trace rows. This example simulates the results without running commands.", height: 420 },
]

const toc: TocItem[] = [
  ["built-with-trace", "Built with Trace"], ["installation", "Installation"], ["usage", "Usage"],
  ["composition", "Composition"], ["features", "Features"],
  ...sections.map((s): TocItem => [s.id, s.title]),
  ["accessibility", "Accessibility"], ["api-reference", "API Reference"],
]

export function TracePage() {
  return (
    <DocsPage
      title="Trace"
      description="The building block for reasoning, tool calls, sources and more."
      toc={toc}
      prev={{ title: "Tooltip", to: "/docs/components/tooltip" }}
      next={{ title: "Typography", to: "/docs/components/typography" }}
    >
      <Example id="demo" demo="trace/demo" source={conversationSrc} height={520} />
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
            height={section.height ?? 300}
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
