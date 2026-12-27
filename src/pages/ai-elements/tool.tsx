import { CodeBlock } from "@/components/code-block"
import { DocsPage, DocHeading, type TocItem } from "@/components/docs-page"
import { Example } from "@/components/example"
import toolSrc from "@catalog/aielements/tool.go?raw"

const toc: TocItem[] = [
  ["installation", "Installation"],
  ["usage", "Usage"],
  ["states", "States"],
  ["output-in-a-sheet", "Output in a Sheet"],
  ["approval", "Approval"],
  ["api-reference", "API Reference"],
]

export function AIToolPage() {
  return (
    <DocsPage
      title="Tool"
      description="Displays a tool call the agent makes, from input to output."
      toc={toc}
      prev={{ title: "Test Results", to: "/docs/ai-elements/test-results" }}
    >
      <Example
        id="demo"
        demo="ai-elements/tool-demo"
        source={toolSrc}
        height={460}
      />
      <p>
        Tool is a tool call the agent makes, such as running a command or reading a file. The line follows the call
        from input to output, including errors and calls that wait for approval.
      </p>
      <p>
        Tool is built with <a href="/docs/components/trace">Trace</a> with a{" "}
        <code>TraceCollapsible</code> for each call that has output.
      </p>

      <DocHeading id="installation">Installation</DocHeading>
      <p>
        Tool is built with the <a href="/docs/components/trace">Trace</a> and{" "}
        <a href="/docs/components/code-block">Code Block</a> components.
      </p>
      <CodeBlock lang="bash" code="go get github.com/mingslife/shadcn-mygo" />

      <DocHeading id="usage">Usage</DocHeading>
      <CodeBlock lang="go" code={`import "github.com/mingslife/shadcn-mygo/components"`} />
      <CodeBlock
        lang="go"
        code={`open := ui.NewSignal(false)

components.Trace(func() {
    components.TraceCollapsible(open, terminalIcon, "Ran git status --short", "", components.TraceDone, func() {
        components.CodeBlockWith(components.CodeBlockProps{Small: true}, func() {
            components.CodeBlockContent(" M app/api/chat/route.ts\\n M components/chat.tsx", components.CodeBlockContentProps{
                Wrap:      true,
                MaxHeight: 256,
            })
        })
    })
})`}
      />
      <p>Pass a signal for the open state to each collapsible row.</p>

      <DocHeading id="states">States</DocHeading>
      <p>Map each call to a status and a title.</p>
      <Example
        id="states-example"
        demo="ai-elements/tool-states"
        source={toolSrc}
        height={300}
      />
      <div className="not-typeset overflow-x-auto" data-not-typeset>
        <table className="w-full text-sm">
          <thead>
            <tr className="border-b text-left">
              <th className="py-2 pe-4 font-medium">Call state</th>
              <th className="py-2 pe-4 font-medium">Status</th>
              <th className="py-2 font-medium">Title</th>
            </tr>
          </thead>
          <tbody>
            <tr className="border-b">
              <td className="py-2 pe-4 font-mono text-[13px]">running</td>
              <td className="py-2 pe-4 font-mono text-[13px]">TraceRunning</td>
              <td className="py-2 text-muted-foreground">Running …</td>
            </tr>
            <tr className="border-b">
              <td className="py-2 pe-4 font-mono text-[13px]">done</td>
              <td className="py-2 pe-4 font-mono text-[13px]">TraceDone</td>
              <td className="py-2 text-muted-foreground">Ran …</td>
            </tr>
            <tr className="border-b">
              <td className="py-2 pe-4 font-mono text-[13px]">failed</td>
              <td className="py-2 pe-4 font-mono text-[13px]">TraceError</td>
              <td className="py-2 text-muted-foreground">Failed to run …</td>
            </tr>
            <tr className="border-b">
              <td className="py-2 pe-4 font-mono text-[13px]">denied</td>
              <td className="py-2 pe-4 font-mono text-[13px]">TraceDone</td>
              <td className="py-2 text-muted-foreground">Denied …</td>
            </tr>
            <tr>
              <td className="py-2 pe-4 font-mono text-[13px]">approval requested</td>
              <td className="py-2 pe-4 font-mono text-[13px]">—</td>
              <td className="py-2 text-muted-foreground">
                Not a line. An <code>Item</code> outside <code>Trace</code> with Approve and Deny buttons.
              </td>
            </tr>
          </tbody>
        </table>
      </div>
      <p>
        A tool is a plain <code>TraceLine</code> while it runs, and a <code>TraceCollapsible</code> once its output
        arrives.
      </p>
      <CodeBlock
        lang="go"
        code={`if denied {
    components.TraceLine(terminalIcon, "Denied "+command, "", components.TraceDone)
} else if ran || failed {
    status, title := components.TraceDone, "Ran "+command
    if failed {
        status, title = components.TraceError, "Failed to run "+command
    }
    components.TraceCollapsible(open, terminalIcon, title, "", status, func() {
        components.CodeBlockWith(components.CodeBlockProps{Small: true}, func() {
            components.CodeBlockContent(output, components.CodeBlockContentProps{
                Wrap:      true,
                MaxHeight: 256,
            })
        })
    })
} else {
    status, title := components.TraceRunning, "Running "+command
    if !streaming {
        status, title = components.TraceError, "Failed to run "+command
    }
    components.TraceLine(terminalIcon, title, "", status)
}`}
      />
      <DocHeading id="output-in-a-sheet">Output in a Sheet</DocHeading>
      <p>
        For long output, use the trace line as the trigger for a <a href="/docs/components/sheet">Sheet</a> and show
        the output inside it.
      </p>
      <Example
        id="sheet-example"
        demo="ai-elements/tool-sheet"
        source={toolSrc}
        height={460}
      />
      <p>
        See <a href="/docs/components/trace">Trace</a>.
      </p>

      <DocHeading id="approval">Approval</DocHeading>
      <p>
        A pending approval is a question for the person, not a step the agent took, so it sits outside{" "}
        <code>Trace</code> as an <a href="/docs/components/item">Item</a>. Once the person answers, the tool goes back
        to being a line. See <a href="/docs/ai-elements/confirmation">Confirmation</a>.
      </p>
      <Example
        id="approval-example"
        demo="ai-elements/tool-approval"
        source={toolSrc}
        height={460}
      />

      <DocHeading id="api-reference">API Reference</DocHeading>
      <p>
        See <a href="/docs/components/trace">Trace</a> for the line, collapsible and status API.
      </p>
    </DocsPage>
  )
}
