import { CodeBlock } from "@/components/code-block"
import { DocsPage, DocHeading, type TocItem } from "@/components/docs-page"
import { Example } from "@/components/example"
import reasoningSrc from "@catalog/aielements/reasoning.go?raw"

const toc: TocItem[] = [
  ["installation", "Installation"],
  ["usage", "Usage"],
  ["duration", "Duration"],
  ["api-reference", "API Reference"],
]

export function AIReasoningPage() {
  return (
    <DocsPage
      title="Reasoning"
      description="Displays the agent's thinking as it streams."
      toc={toc}
      prev={{ title: "Queue", to: "/docs/ai-elements/queue" }}
      next={{ title: "Sources", to: "/docs/ai-elements/sources" }}
    >
      <Example
        id="demo"
        demo="ai-elements/reasoning-demo"
        source={reasoningSrc}
        height={520}
      />
      <p>
        Reasoning is a line for the agent's thinking. It reads "Thinking" and opens while the model thinks, then reads
        "Thought" and closes when it is done. The thinking itself sits inside, and the line can show how long it took.
      </p>
      <p>
        Reasoning is built with <a href="/docs/components/trace">Trace</a> with a <code>TraceCollapsible</code> for the
        thinking.
      </p>

      <DocHeading id="installation">Installation</DocHeading>
      <p>Reasoning is built with the <a href="/docs/components/trace">Trace</a> component.</p>
      <CodeBlock lang="bash" code="go get github.com/mingslife/shadcn-mygo" />

      <DocHeading id="usage">Usage</DocHeading>
      <CodeBlock lang="go" code={`import "github.com/mingslife/shadcn-mygo/components"`} />
      <CodeBlock
        lang="go"
        code={`open := ui.NewSignal(false)

components.Trace(func() {
    components.TraceCollapsible(open, circleCheck, "Thought", "", components.TraceDone, func() {
        ui.Text(text).Style(s.FontSize(14), s.LineHeight(1.625))
    })
})`}
      />

      <DocHeading id="duration">Duration</DocHeading>
      <p>
        Timing is not part of the reasoning text. Measure it in your app and pass it as the line's description, after
        the title.
      </p>
      <Example
        id="duration-example"
        demo="ai-elements/reasoning-duration"
        source={reasoningSrc}
        height={240}
      />
      <CodeBlock
        lang="go"
        code={`open := ui.NewSignal(false)
components.Trace(func() {
    components.TraceCollapsible(open, circleCheck, "Thought", "12s", components.TraceDone, func() {
        paragraph(reasoningText)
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
