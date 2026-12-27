import { CodeBlock } from "@/components/code-block"
import { DocsPage, DocHeading, type TocItem } from "@/components/docs-page"
import { Example } from "@/components/example"
import testResultsSrc from "@catalog/aielements/testresults.go?raw"

const toc: TocItem[] = [
  ["installation", "Installation"],
  ["usage", "Usage"],
  ["suites", "Suites"],
  ["api-reference", "API Reference"],
]

export function AITestResultsPage() {
  return (
    <DocsPage
      title="Test Results"
      description="Displays a test run by the agent, with its suites and failures."
      toc={toc}
      prev={{ title: "Terminal", to: "/docs/ai-elements/terminal" }}
      next={{ title: "Tool", to: "/docs/ai-elements/tool" }}
    >
      <Example
        id="demo"
        demo="ai-elements/test-results-demo"
        source={testResultsSrc}
        height={620}
      />
      <p>
        Test Results is a test run by the agent. The summary line counts what passed and failed. Open it to see each
        suite, its tests, and the error for each failure.
      </p>
      <p>
        Test Results is built with <a href="/docs/components/trace">Trace</a> with a <code>TraceCollapsible</code> for
        the run and for each suite.
      </p>

      <DocHeading id="installation">Installation</DocHeading>
      <p>
        Test Results is built with the <a href="/docs/components/trace">Trace</a> and{" "}
        <a href="/docs/components/code-block">Code Block</a> components.
      </p>
      <CodeBlock lang="bash" code="go get github.com/mingslife/shadcn-mygo" />

      <DocHeading id="usage">Usage</DocHeading>
      <CodeBlock lang="go" code={`import "github.com/mingslife/shadcn-mygo/components"`} />
      <CodeBlock
        lang="go"
        code={`open := ui.NewSignal(false)

components.Trace(func() {
    components.TraceCollapsible(open, flaskIcon, "Ran 2 tests, 1 failed", "", components.TraceError, func() {
        components.Trace(func() {
            components.TraceLine(checkIcon, "creates a user", "", components.TraceDone)
            components.TraceCollapsible(failedOpen, xIcon, "updates a user profile", "", components.TraceError, func() {
                components.CodeBlockWith(components.CodeBlockProps{Small: true}, func() {
                    components.CodeBlockContent("Expected status 200, received 500", components.CodeBlockContentProps{
                        Wrap:      true,
                        MaxHeight: 256,
                    })
                })
            })
        })
    })
})`}
      />

      <DocHeading id="suites">Suites</DocHeading>
      <p>
        Group tests by file. Each suite is a collapsible line with a <code>Trace</code> of its tests. Open the suites
        that have a failure.
      </p>
      <Example
        id="suites-example"
        demo="ai-elements/test-results-suites"
        source={testResultsSrc}
        height={560}
      />
      <CodeBlock
        lang="go"
        code={`suiteOpen := ui.NewSignal(failed > 0)

components.TraceCollapsible(suiteOpen, fileCodeIcon, "user-api.test.ts, 3 tests, 1 failed", "", components.TraceError, func() {
    components.Trace(func() {
        // each test: a TraceLine, or a TraceCollapsible when it failed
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
