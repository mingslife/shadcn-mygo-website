import { CodeBlock } from "@/components/code-block"
import { DocsPage, DocHeading, type TocItem } from "@/components/docs-page"
import { Example } from "@/components/example"
import planSrc from "@catalog/aielements/plan.go?raw"

const toc: TocItem[] = [
  ["installation", "Installation"],
  ["usage", "Usage"],
  ["details", "Details"],
  ["api-reference", "API Reference"],
]

export function AIPlanPage() {
  return (
    <DocsPage
      title="Plan"
      description="Displays the steps the agent plans to take, and how far it has got."
      toc={toc}
      prev={{ title: "Model Selector", to: "/docs/ai-elements/model-selector" }}
      next={{ title: "Prompt Input", to: "/docs/ai-elements/prompt-input" }}
    >
      <Example
        id="demo"
        demo="ai-elements/plan-demo"
        source={planSrc}
        height={460}
      />
      <p>
        Plan is the list of steps the agent decides on before it starts, such as the steps of a migration. Each step
        is done, running or pending, and the title counts how many are done.
      </p>
      <p>
        Plan is built with <a href="/docs/components/trace">Trace</a> with a <code>TraceCollapsible</code> for the
        plan.
      </p>
      <p>
        When the steps are not known up front, use <a href="/docs/ai-elements/task#task-or-plan">Task</a> instead.
      </p>

      <DocHeading id="installation">Installation</DocHeading>
      <p>
        Plan is built with the <a href="/docs/components/trace">Trace</a> component.
      </p>
      <CodeBlock lang="bash" code="go get github.com/mingslife/shadcn-mygo" />

      <DocHeading id="usage">Usage</DocHeading>
      <CodeBlock lang="go" code={`import "github.com/mingslife/shadcn-mygo/components"`} />
      <CodeBlock
        lang="go"
        code={`open := ui.NewSignal(true)

components.Trace(func() {
    components.TraceCollapsible(open, routeIcon, "Plan: migrate to Base UI", "2 of 5 done", components.TraceRunning, func() {
        components.Trace(func() {
            components.TraceLine(circleCheck, "Replace the Radix imports", "", components.TraceDone)
            components.TraceLine(circleDot, "Rename asChild to render", "", components.TraceRunning)
            components.TraceLine(circleIcon, "Run the type checker", "", components.TracePending)
        })
    })
})`}
      />

      <DocHeading id="details">Details</DocHeading>
      <p>
        Put a description above the steps, inside <code>TraceCollapsible</code>'s content.
      </p>
      <Example
        id="description-example"
        demo="ai-elements/plan-description"
        source={planSrc}
        height={300}
      />
      <CodeBlock
        lang="go"
        code={`open := ui.NewSignal(true)

components.Trace(func() {
    components.TraceCollapsible(open, routeIcon, "Plan: add dark mode", "1 of 4 done", components.TraceDone, func() {
        ui.Column().Style(s.Gap(12), s.Width(s.Fill)).Children(func() {
            paragraph("Store the theme in a cookie so the server renders the right one.")
            components.Trace(func() {
                components.TraceLine(circleCheck, "Add a dark variant to the theme tokens", "", components.TraceDone)
                components.TraceLine(circleIcon, "Read the theme from a cookie on the server", "", components.TracePending)
            })
        })
    })
})`}
      />

      <DocHeading id="api-reference">API Reference</DocHeading>
      <p>
        See <a href="/docs/components/trace">Trace</a> for the line, collapsible, description and status API.
      </p>
    </DocsPage>
  )
}
