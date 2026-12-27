import { CodeBlock } from "@/components/code-block"
import { DocsPage, DocHeading, type TocItem } from "@/components/docs-page"
import { Example } from "@/components/example"
import chainOfThoughtSrc from "@catalog/aielements/chainofthought.go?raw"

const toc: TocItem[] = [
  ["installation", "Installation"],
  ["usage", "Usage"],
  ["steps", "Steps"],
  ["search-results", "Search Results"],
  ["api-reference", "API Reference"],
]

export function AIChainOfThoughtPage() {
  return (
    <DocsPage
      title="Chain of Thought"
      description="Displays a summary that expands into the steps an agent took."
      toc={toc}
      prev={{ title: "Introduction", to: "/docs/ai-elements" }}
      next={{ title: "Chat", to: "/docs/ai-elements/chat" }}
    >
      <Example
        id="demo"
        demo="ai-elements/chain-of-thought-demo"
        source={chainOfThoughtSrc}
        height={460}
      />
      <p>
        Chain of Thought is a summary line that expands into the steps an agent took. The summary says what happened,
        like "Researched in 3 steps". The steps sit inside it, each one a line of its own.
      </p>
      <p>
        Chain of Thought is built with <a href="/docs/components/trace">Trace</a> with a{" "}
        <code>TraceCollapsible</code> for the summary.
      </p>

      <DocHeading id="installation">Installation</DocHeading>
      <p>
        Chain of Thought is built with the <a href="/docs/components/trace">Trace</a>,{" "}
        <a href="/docs/components/code-block">Code Block</a> and <a href="/docs/components/badge">Badge</a> components.
      </p>
      <CodeBlock lang="bash" code="go get github.com/mingslife/shadcn-mygo" />

      <DocHeading id="usage">Usage</DocHeading>
      <CodeBlock lang="go" code={`import "github.com/mingslife/shadcn-mygo/components"`} />
      <CodeBlock
        lang="go"
        code={`open := ui.NewSignal(true)

components.Trace(func() {
    components.TraceCollapsible(open, circleCheck, "Researched in 3 steps", "", components.TraceDone, func() {
        components.Trace(func() {
            components.TraceLine(circleCheck, "Read the build log for dpl_8Kx2", "", components.TraceDone)
            components.TraceLine(circleCheck, "Searched the web for next.js image cache key", "", components.TraceDone)
            components.TraceLine(circleCheck, "Searched the code for cacheKey", "", components.TraceDone)
        })
    })
})`}
      />

      <DocHeading id="steps">Steps</DocHeading>
      <p>Each step is a `TraceLine`. Set its status and write the title in the matching tense.</p>
      <div className="not-typeset overflow-x-auto" data-not-typeset>
        <table className="w-full text-sm">
          <thead>
            <tr className="border-b text-left">
              <th className="py-2 pe-4 font-medium">Step</th>
              <th className="py-2 pe-4 font-medium">Status</th>
              <th className="py-2 font-medium">Title</th>
            </tr>
          </thead>
          <tbody>
            <tr className="border-b">
              <td className="py-2 pe-4">Running</td>
              <td className="py-2 pe-4 font-mono text-[13px]">TraceRunning</td>
              <td className="py-2 text-muted-foreground">Searching for …</td>
            </tr>
            <tr className="border-b">
              <td className="py-2 pe-4">Done, with detail</td>
              <td className="py-2 pe-4 font-mono text-[13px]">TraceDone</td>
              <td className="py-2 text-muted-foreground">Searched for …</td>
            </tr>
            <tr className="border-b">
              <td className="py-2 pe-4">Done, links out</td>
              <td className="py-2 pe-4 font-mono text-[13px]">TraceDone</td>
              <td className="py-2 text-muted-foreground">Read the Image component docs</td>
            </tr>
            <tr>
              <td className="py-2 pe-4">Failed</td>
              <td className="py-2 pe-4 font-mono text-[13px]">TraceError</td>
              <td className="py-2 text-muted-foreground">Failed to search for …</td>
            </tr>
          </tbody>
        </table>
      </div>
      <p>
        Keep each step's open signal outside the content closure so the steps keep their open state when the summary
        closes.
      </p>

      <DocHeading id="search-results">Search Results</DocHeading>
      <p>
        When a step runs a web search, show the results as a <a href="/docs/components/badge">Badge</a> for each
        hostname, or each file, in the step's content.
      </p>
      <CodeBlock
        lang="go"
        code={`badges(func() {
    for _, file := range files {
        components.Badge(file, components.BadgeProps{Variant: components.BadgeSecondary}).
            Style(s.Font("Geist Mono"))
    }
})`}
      />

      <DocHeading id="api-reference">API Reference</DocHeading>
      <p>
        See <a href="/docs/components/trace">Trace</a> for the line, collapsible, description and status API.
      </p>
    </DocsPage>
  )
}
