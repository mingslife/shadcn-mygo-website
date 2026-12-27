import { CodeBlock } from "@/components/code-block"
import { DocsPage, DocHeading, type TocItem } from "@/components/docs-page"
import { Example } from "@/components/example"
import stackTraceSrc from "@catalog/aielements/stacktrace.go?raw"

const toc: TocItem[] = [
  ["installation", "Installation"],
  ["usage", "Usage"],
  ["frame-links", "Frame Links"],
  ["api-reference", "API Reference"],
]

export function AIStackTracePage() {
  return (
    <DocsPage
      title="Stack Trace"
      description="Displays a failed tool call and its stack frames."
      toc={toc}
      prev={{ title: "Sources", to: "/docs/ai-elements/sources" }}
      next={{ title: "Subagent", to: "/docs/ai-elements/subagent" }}
    >
      <Example
        id="demo"
        demo="ai-elements/stack-trace-demo"
        source={stackTraceSrc}
        height={560}
      />
      <p>
        Stack Trace is a line for a tool call that failed. The error is the title, like "Failed: TypeError". Open it
        for the stack frames, which can link to the file and line.
      </p>
      <p>
        Stack Trace is built with <a href="/docs/components/trace">Trace</a> with a <code>TraceCollapsible</code> for
        the frames.
      </p>

      <DocHeading id="installation">Installation</DocHeading>
      <p>
        Stack Trace is built with the <a href="/docs/components/trace">Trace</a> and{" "}
        <a href="/docs/components/code-block">Code Block</a> components.
      </p>
      <CodeBlock lang="bash" code="go get github.com/mingslife/shadcn-mygo" />

      <DocHeading id="usage">Usage</DocHeading>
      <CodeBlock lang="go" code={`import "github.com/mingslife/shadcn-mygo/components"`} />
      <CodeBlock
        lang="go"
        code={`lines := strings.Split(strings.TrimSpace(stack), "\\n")
errorLine, frames := lines[0], lines[1:]

open := ui.NewSignal(false)

components.Trace(func() {
    components.TraceCollapsible(open, terminalIcon, "Failed: "+errorLine, "", components.TraceError, func() {
        ui.Column().Style(s.Gap(8), s.Width(s.Fill)).Children(func() {
            ui.Text(errorLine).Style(
                s.Font("Geist Mono"), s.FontSize(12), s.TextColor(theme.TokensOf().Destructive),
            )
            components.Trace(func() {
                for _, frame := range frames {
                    components.TraceLine(nil, frame, "", components.TraceDone)
                }
            })
        })
    })
})`}
      />
      <p>
        The title truncates, so repeat the full error at the top of the content. Frames from node_modules stay muted,
        so your own frames stand out.
      </p>

      <DocHeading id="frame-links">Frame Links</DocHeading>
      <p>
        Turn your own frames into links that open the file at the line. Fold the framework frames into a collapsible
        line of their own, so the frames you can fix come first. In shadcn-mygo, clicking a frame copies its
        file:line so it can be pasted into an editor.
      </p>
      <Example
        id="frames-example"
        demo="ai-elements/stack-trace-frames"
        source={stackTraceSrc}
        height={460}
      />
      <CodeBlock
        lang="go"
        code={`components.TraceCollapsible(frameworkOpen, layersIcon, "4 framework frames", "", components.TraceDone, func() {
    descriptionCode(internalLines, nil)
})`}
      />

      <DocHeading id="api-reference">API Reference</DocHeading>
      <p>
        See <a href="/docs/components/trace">Trace</a> for the line, collapsible, description and status API.
      </p>
    </DocsPage>
  )
}
