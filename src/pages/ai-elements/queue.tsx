import { CodeBlock } from "@/components/code-block"
import { DocsPage, DocHeading, type TocItem } from "@/components/docs-page"
import { Example } from "@/components/example"
import queueSrc from "@catalog/aielements/queue.go?raw"

const toc: TocItem[] = [
  ["installation", "Installation"],
  ["usage", "Usage"],
  ["descriptions", "Descriptions"],
  ["api-reference", "API Reference"],
]

export function AIQueuePage() {
  return (
    <DocsPage
      title="Queue"
      description="Displays the agent's todo list, split into what is left and what is done."
      toc={toc}
      prev={{ title: "Prompt Input", to: "/docs/ai-elements/prompt-input" }}
      next={{ title: "Reasoning", to: "/docs/ai-elements/reasoning" }}
    >
      <Example
        id="demo"
        demo="ai-elements/queue-demo"
        source={queueSrc}
        height={480}
      />
      <p>
        Queue is the agent's todo list. Todos sit in two sections, To do and Completed, and the icon on each todo shows
        its status. The agent updates the list as it works, so a todo moves from one section to the other when it is
        done.
      </p>
      <p>
        Queue is built with <a href="/docs/components/trace">Trace</a> with a <code>TraceCollapsible</code> for each
        section.
      </p>

      <DocHeading id="installation">Installation</DocHeading>
      <p>
        Queue is built with the <a href="/docs/components/trace">Trace</a> component.
      </p>
      <CodeBlock lang="bash" code="go get github.com/mingslife/shadcn-mygo" />

      <DocHeading id="usage">Usage</DocHeading>
      <CodeBlock lang="go" code={`import "github.com/mingslife/shadcn-mygo/components"`} />
      <CodeBlock
        lang="go"
        code={`pendingOpen := ui.NewSignal(true)
completedOpen := ui.NewSignal(false)

components.Trace(func() {
    components.TraceCollapsible(pendingOpen, listTodoIcon, "2 to do", "", components.TraceDone, func() {
        components.Trace(func() {
            components.TraceLine(circleIcon, "Update the registry snapshots", "", components.TraceDone)
            components.TraceLine(circleIcon, "Add tests for the combobox", "", components.TraceDone)
        })
    })
    components.TraceCollapsible(completedOpen, listChecks, "1 completed", "", components.TraceDone, func() {
        components.Trace(func() {
            components.TraceLine(circleCheck, "Add a changeset", "", components.TraceDone)
        })
    })
})`}
      />

      <DocHeading id="descriptions">Descriptions</DocHeading>
      <p>
        A todo with a description is a <code>TraceCollapsible</code> that opens to show it. A todo without one stays a{" "}
        <code>TraceLine</code>.
      </p>
      <Example
        id="descriptions-example"
        demo="ai-elements/queue-descriptions"
        source={queueSrc}
        height={320}
      />
      <CodeBlock
        lang="go"
        code={`open := ui.NewSignal(false)

components.TraceCollapsible(open, circleIcon, "Fix the focus ring on the select trigger", "", components.TraceDone, func() {
    paragraph("It is clipped by overflow-hidden on the field.")
})`}
      />

      <DocHeading id="api-reference">API Reference</DocHeading>
      <p>
        See <a href="/docs/components/trace">Trace</a> for the line, collapsible, description and status API.
      </p>
    </DocsPage>
  )
}
