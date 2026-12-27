import { CodeBlock } from "@/components/code-block"
import { DocsPage, DocHeading, type TocItem } from "@/components/docs-page"
import { Example } from "@/components/example"
import inlineCitationSrc from "@catalog/aielements/inlinecitation.go?raw"

const toc: TocItem[] = [
  ["installation", "Installation"],
  ["usage", "Usage"],
]

export function AIInlineCitationPage() {
  return (
    <DocsPage
      title="Inline Citation"
      description="Links a sentence to the page it came from."
      toc={toc}
      prev={{ title: "File Tree", to: "/docs/ai-elements/file-tree" }}
      next={{ title: "Message", to: "/docs/ai-elements/message" }}
    >
      <Example id="demo" demo="ai-elements/inline-citation-demo" source={inlineCitationSrc} height={480} />
      <p>
        Inline Citation marks a sentence with the page it came from. The marker sits in the sentence, and a{" "}
        <a href="/docs/components/hover-card">Hover Card</a> previews the page's title, description and link.
      </p>

      <DocHeading id="installation">Installation</DocHeading>
      <p>
        Inline Citation is built with the <a href="/docs/components/hover-card">Hover Card</a> and{" "}
        <a href="/docs/components/button">Button</a> components.
      </p>
      <CodeBlock lang="bash" code="go get github.com/mingslife/shadcn-mygo" />

      <DocHeading id="usage">Usage</DocHeading>
      <CodeBlock lang="go" code={`import "github.com/mingslife/shadcn-mygo/components"`} />
      <CodeBlock
        lang="go"
        code={`open := ui.NewSignal(false)
trigger := components.Button(host, components.ButtonProps{
    Variant: components.ButtonSecondary, Size: components.ButtonSizeXS,
}).Style(s.Radius(999))

components.HoverCard(trigger, open, components.HoverCardProps{
    Delay: 10 * time.Millisecond, CloseDelay: 100 * time.Millisecond,
}, func() {
    ui.Column().Style(s.Gap(4), s.Width(s.Fill)).Children(func() {
        ui.Text(title).Style(s.FontSize(14), s.FontWeight(500), s.TextColor(tk.Foreground))
        ui.Text(description).Style(s.FontSize(14), s.TextColor(tk.MutedForeground))
        ui.Link(host, url).Style(s.FontSize(12), s.TextColor(tk.MutedForeground), s.UnderlineOffset(4))
    })
})`}
      />
      <p>
        Put a citation in a sentence with <code>ui.RichText</code>, so the pill and the words wrap together in one
        paragraph.
      </p>
      <CodeBlock
        lang="go"
        code={`ui.RichText(func() {
    ui.Text("Next.js streams a route in chunks, so the page shows up before every request finishes. ")
    citation(srcStreaming)
}).Style(s.FontSize(14), s.LineHeight(1.625))`}
      />
      <p>
        The label is the url's host without <code>www.</code>. Fall back to it when a source has no title.
      </p>
    </DocsPage>
  )
}
