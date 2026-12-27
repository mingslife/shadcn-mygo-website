import { CodeBlock } from "@/components/code-block"
import { DocsPage, DocHeading, type TocItem } from "@/components/docs-page"
import { Example } from "@/components/example"
import terminalSrc from "@catalog/aielements/terminal.go?raw"

const toc: TocItem[] = [
  ["installation", "Installation"],
  ["usage", "Usage"],
  ["exit-code", "Exit Code"],
  ["open-while-running", "Open While Running"],
  ["api-reference", "API Reference"],
]

export function AITerminalPage() {
  return (
    <DocsPage
      title="Terminal"
      description="Displays a command the agent runs, with its output as it streams."
      toc={toc}
      prev={{ title: "Task", to: "/docs/ai-elements/task" }}
      next={{ title: "Test Results", to: "/docs/ai-elements/test-results" }}
    >
      <Example
        id="demo"
        demo="ai-elements/terminal-demo"
        source={terminalSrc}
        height={680}
      />
      <p>
        Terminal is a shell command the agent runs, such as a lint, a test run or a build. The line shows the command,
        and its output streams in underneath while it runs.
      </p>
      <p>
        Terminal is built with <a href="/docs/components/trace">Trace</a> with a <code>TraceCollapsible</code> for each
        command.
      </p>

      <DocHeading id="installation">Installation</DocHeading>
      <p>
        Terminal is built with the <a href="/docs/components/trace">Trace</a> and{" "}
        <a href="/docs/components/code-block">Code Block</a> components.
      </p>
      <CodeBlock lang="bash" code="go get github.com/mingslife/shadcn-mygo" />

      <DocHeading id="usage">Usage</DocHeading>
      <CodeBlock lang="go" code={`import "github.com/mingslife/shadcn-mygo/components"`} />
      <CodeBlock
        lang="go"
        code={`open := ui.NewSignal(false)

components.Trace(func() {
    components.TraceCollapsible(open, terminalIcon, "Ran pnpm build", "", components.TraceDone, func() {
        components.CodeBlockWith(components.CodeBlockProps{Small: true}, func() {
            components.CodeBlockContent(output, components.CodeBlockContentProps{
                Wrap:      true,
                MaxHeight: 256,
            })
        })
    })
})`}
      />

      <DocHeading id="exit-code">Exit Code</DocHeading>
      <p>
        A command that exits with any code other than <code>0</code> failed. Set the status to{" "}
        <code>TraceError</code>.
      </p>
      <Example
        id="error-example"
        demo="ai-elements/terminal-error"
        source={terminalSrc}
        scroll
        height={400}
      />
      <div className="not-typeset overflow-x-auto" data-not-typeset>
        <table className="w-full text-sm">
          <thead>
            <tr className="border-b text-left">
              <th className="py-2 pe-4 font-medium">Command</th>
              <th className="py-2 pe-4 font-medium">Status</th>
              <th className="py-2 font-medium">Title</th>
            </tr>
          </thead>
          <tbody>
            <tr className="border-b">
              <td className="py-2 pe-4">Running</td>
              <td className="py-2 pe-4 font-mono text-[13px]">TraceRunning</td>
              <td className="py-2 text-muted-foreground">Running pnpm build</td>
            </tr>
            <tr className="border-b">
              <td className="py-2 pe-4">Exited with 0</td>
              <td className="py-2 pe-4 font-mono text-[13px]">TraceDone</td>
              <td className="py-2 text-muted-foreground">Ran pnpm build</td>
            </tr>
            <tr>
              <td className="py-2 pe-4">Exited with another code</td>
              <td className="py-2 pe-4 font-mono text-[13px]">TraceError</td>
              <td className="py-2 text-muted-foreground">pnpm lint exited with code 1</td>
            </tr>
          </tbody>
        </table>
      </div>
      <p>
        The command is a tool call, so its states map the same way as in{" "}
        <a href="/docs/ai-elements/tool#states">Tool</a>.
      </p>

      <DocHeading id="open-while-running">Open While Running</DocHeading>
      <p>
        Open the line once the first output arrives, so the output is visible while the command runs. Leave it open or
        closed after that, as in <a href="/docs/components/trace#open-state">Trace</a>.
      </p>

      <DocHeading id="api-reference">API Reference</DocHeading>
      <p>
        See <a href="/docs/components/trace">Trace</a> for the line, collapsible, description and status API.
      </p>
    </DocsPage>
  )
}
