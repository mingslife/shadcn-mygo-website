import { CodeBlock } from "@/components/code-block"
import { DocsPage, DocHeading, type TocItem } from "@/components/docs-page"
import { Example } from "@/components/example"
import sourcesSrc from "@catalog/aielements/sources.go?raw"

const toc: TocItem[] = [
  ["installation", "Installation"],
  ["usage", "Usage"],
  ["accessibility", "Accessibility"],
  ["api-reference", "API Reference"],
]

export function AISourcesPage() {
  return (
    <DocsPage
      title="Sources"
      description="Displays the links the agent used for a reply."
      toc={toc}
      prev={{ title: "Reasoning", to: "/docs/ai-elements/reasoning" }}
      next={{ title: "Stack Trace", to: "/docs/ai-elements/stack-trace" }}
    >
      <Example id="demo" demo="ai-elements/sources-demo" source={sourcesSrc} height={420} />
      <p>
        Sources is a line that lists the links the agent used for a reply. It says how many there are, like "Used 3
        sources", and opens into a link for each one.
      </p>
      <p>
        Sources is built with <a href="/docs/components/trace">Trace</a> with a <code>TraceCollapsible</code> for the
        list.
      </p>

      <DocHeading id="installation">Installation</DocHeading>
      <p>
        Sources is built with the <a href="/docs/components/trace">Trace</a> component.
      </p>
      <CodeBlock lang="bash" code="go get github.com/mingslife/shadcn-mygo" />

      <DocHeading id="usage">Usage</DocHeading>
      <CodeBlock lang="go" code={`import "github.com/mingslife/shadcn-mygo/components"`} />
      <CodeBlock
        lang="go"
        code={`open := ui.NewSignal(true)

components.Trace(func() {
    components.TraceCollapsible(open, globeIcon, "Used 3 sources", "", components.TraceDone, func() {
        components.Trace(func() {
            for _, source := range sources {
                linkRow(nil, source.Title, "↗", source.URL)
            }
        })
    })
})`}
      />

      <DocHeading id="accessibility">Accessibility</DocHeading>
      <p>Each source is a plain link inside the list.</p>
      <ul>
        <li>
          Links open in a new tab. Add a label like "(opens in a new tab)", so screen readers announce it.
        </li>
        <li>The arrow icon is decorative. The title is the name of the link.</li>
        <li>The count in the trigger, like "Used 3 sources", tells the person what opens before they open it.</li>
      </ul>

      <DocHeading id="api-reference">API Reference</DocHeading>
      <p>
        See <a href="/docs/components/trace">Trace</a> for the line, collapsible, description and status API.
      </p>
    </DocsPage>
  )
}
