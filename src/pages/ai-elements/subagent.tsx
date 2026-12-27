import { CodeBlock } from "@/components/code-block"
import { DocsPage, DocHeading, type TocItem } from "@/components/docs-page"
import { Example } from "@/components/example"
import subagentSrc from "@catalog/aielements/subagent.go?raw"

const toc: TocItem[] = [
  ["installation", "Installation"],
  ["usage", "Usage"],
  ["running", "Running"],
  ["details", "Details"],
  ["api-reference", "API Reference"],
]

export function AISubagentPage() {
  return (
    <DocsPage
      title="Subagent"
      description="Displays a subagent run, with its tool calls and result."
      toc={toc}
      prev={{ title: "Stack Trace", to: "/docs/ai-elements/stack-trace" }}
      next={{ title: "Suggestion", to: "/docs/ai-elements/suggestion" }}
    >
      <Example
        id="demo"
        demo="ai-elements/subagent-demo"
        source={subagentSrc}
        height={560}
      />
      <p>
        Subagent is a line for work the agent hands to a subagent. The run is the title, like "Ran the research
        agent". Open it for the tool calls the subagent made and what it found.
      </p>
      <p>
        Subagent is built with <a href="/docs/components/trace">Trace</a> with a <code>TraceCollapsible</code> for the
        run and a nested <code>Trace</code> for its tool calls.
      </p>

      <DocHeading id="installation">Installation</DocHeading>
      <p>
        Subagent is built with the <a href="/docs/components/trace">Trace</a>,{" "}
        <a href="/docs/components/code-block">Code Block</a> and <a href="/docs/components/badge">Badge</a> components.
      </p>
      <CodeBlock lang="bash" code="go get github.com/mingslife/shadcn-mygo" />

      <DocHeading id="usage">Usage</DocHeading>
      <CodeBlock lang="go" code={`import "github.com/mingslife/shadcn-mygo/components"`} />
      <CodeBlock
        lang="go"
        code={`open := ui.NewSignal(true)

components.Trace(func() {
    components.TraceCollapsible(open, circleCheck, "Ran the research agent", "", components.TraceDone, func() {
        ui.Column().Style(s.Gap(12), s.Width(s.Fill)).Children(func() {
            components.Trace(func() {
                components.TraceLine(circleCheck, "Ran grep -rn cacheKey scripts", "", components.TraceDone)
            })
            paragraph("The cache is keyed on the commit SHA.")
        })
    })
})`}
      />

      <DocHeading id="running">Running</DocHeading>
      <p>
        While the subagent runs, the line has status <code>TraceRunning</code> and its content shows the tool calls so
        far. Add the result when the subagent finishes.
      </p>
      <Example
        id="running-example"
        demo="ai-elements/subagent-running"
        source={subagentSrc}
        height={220}
      />

      <DocHeading id="details">Details</DocHeading>
      <p>
        Put the task the subagent was given at the top of the content, with its model and tools as{" "}
        <a href="/docs/components/badge">Badge</a> items. Show how long it ran in the line's description, after the
        title.
      </p>
      <Example
        id="details-example"
        demo="ai-elements/subagent-details"
        source={subagentSrc}
        height={460}
      />
      <CodeBlock
        lang="go"
        code={`badges(func() {
    components.Badge("anthropic/claude-sonnet-4.5", components.BadgeProps{Variant: components.BadgeSecondary})
    components.Badge("runCommand", components.BadgeProps{Variant: components.BadgeOutline}).
        Style(s.Font("Geist Mono"))
})`}
      />

      <DocHeading id="api-reference">API Reference</DocHeading>
      <p>
        See <a href="/docs/components/trace">Trace</a> for the line, collapsible, description and status API.
      </p>
    </DocsPage>
  )
}
