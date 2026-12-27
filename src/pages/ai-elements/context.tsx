import { CodeBlock } from "@/components/code-block"
import { DocsPage, DocHeading, type TocItem } from "@/components/docs-page"
import { Example } from "@/components/example"
import contextSrc from "@catalog/aielements/context.go?raw"

const toc: TocItem[] = [
  ["installation", "Installation"],
  ["usage", "Usage"],
]

export function AIContextPage() {
  return (
    <DocsPage
      title="Context"
      description="How much of the context window the conversation has used."
      toc={toc}
      prev={{ title: "Confirmation", to: "/docs/ai-elements/confirmation" }}
      next={{ title: "File Tree", to: "/docs/ai-elements/file-tree" }}
    >
      <Example id="demo" demo="ai-elements/context-demo" source={contextSrc} height={300} />
      <p>
        Context shows how much of the model's context window the conversation has used. It is a{" "}
        <a href="/docs/components/hover-card">Hover Card</a> with a{" "}
        <a href="/docs/components/progress">Progress</a> bar.
      </p>

      <DocHeading id="installation">Installation</DocHeading>
      <p>
        Context is built with the <a href="/docs/components/hover-card">Hover Card</a> and{" "}
        <a href="/docs/components/progress">Progress</a> components.
      </p>
      <CodeBlock lang="bash" code="go get github.com/mingslife/shadcn-mygo" />

      <DocHeading id="usage">Usage</DocHeading>
      <CodeBlock lang="go" code={`import "github.com/mingslife/shadcn-mygo/components"`} />
      <CodeBlock
        lang="go"
        code={`open := ui.NewSignal(false)
trigger := components.Button(fmt.Sprintf("%d%% context", percent), components.ButtonProps{
    Variant: components.ButtonOutline, Size: components.ButtonSizeSM,
})

components.HoverCard(trigger, open, components.HoverCardProps{
    Delay: 10 * time.Millisecond, CloseDelay: 100 * time.Millisecond,
}, func() {
    ui.Column().Style(s.Gap(12), s.Width(s.Fill)).Children(func() {
        ui.Row().Style(s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(12), s.Width(s.Fill)).Children(func() {
            ui.Text("Context").Style(s.FontSize(14), s.FontWeight(500))
            ui.Text("10.7k / 128k").Style(s.FontSize(14), s.TextColor(tk.MutedForeground))
        })
        components.Progress(float64(percent)).Style(s.Width(s.Fill))
    })
})`}
      />
      <p>
        <code>percent</code> is the used tokens over the model's limit, rounded. Set the limit from the model you use.
      </p>
      <CodeBlock
        lang="go"
        code={`ui.Column().Style(s.Gap(4), s.Width(s.Fill)).Children(func() {
    for _, row := range []struct {
        label string
        value int
    }{{"Input", input}, {"Output", output}, {"Reasoning", reasoning}} {
        ui.Row().Style(s.Justify(s.SpaceBetween), s.Gap(12), s.Width(s.Fill)).Children(func() {
            ui.Text(row.label).Style(s.FontSize(14), s.TextColor(tk.MutedForeground))
            ui.Text(formatTokens(row.value)).Style(s.FontSize(14), s.TextColor(tk.Foreground))
        })
    }
})`}
      />
    </DocsPage>
  )
}
