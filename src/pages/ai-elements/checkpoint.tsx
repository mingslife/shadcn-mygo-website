import { CodeBlock } from "@/components/code-block"
import { DocsPage, DocHeading, type TocItem } from "@/components/docs-page"
import { Example } from "@/components/example"
import checkpointSrc from "@catalog/aielements/checkpoint.go?raw"

const toc: TocItem[] = [
  ["installation", "Installation"],
  ["usage", "Usage"],
]

export function AICheckpointPage() {
  return (
    <DocsPage
      title="Checkpoint"
      description="Marks a point in the conversation you can return to."
      toc={toc}
      prev={{ title: "Chat", to: "/docs/ai-elements/chat" }}
      next={{ title: "Confirmation", to: "/docs/ai-elements/confirmation" }}
    >
      <Example id="demo" demo="ai-elements/checkpoint-demo" source={checkpointSrc} height={340} />
      <p>
        Checkpoint is a point in the conversation you can return to. It is a <a href="/docs/components/marker">Marker</a>{" "}
        after a turn, with a Restore button. Restore keeps that turn and drops every message after it.
      </p>

      <DocHeading id="installation">Installation</DocHeading>
      <p>
        Checkpoint is built with the <a href="/docs/components/marker">Marker</a> and{" "}
        <a href="/docs/components/button">Button</a> components.
      </p>
      <CodeBlock lang="bash" code="go get github.com/mingslife/shadcn-mygo" />

      <DocHeading id="usage">Usage</DocHeading>
      <CodeBlock lang="go" code={`import "github.com/mingslife/shadcn-mygo/components"`} />
      <CodeBlock
        lang="go"
        code={`components.Marker(components.MarkerSeparator, func() {
    ui.Text(label).Style(s.FontSize(14), s.Shrink(0), s.TextColor(tk.MutedForeground))
    components.Button("Restore", components.ButtonProps{
        Variant: components.ButtonOutline, Size: components.ButtonSizeXS,
        Title: "Restore to " + label,
    }).OnClick(restore)
})`}
      />
      <p>
        Restore replaces the thread with the messages up to and including that turn. Every later turn is removed. Send a
        new message to continue from there.
      </p>
      <p>
        See <a href="/docs/components/marker#separator">Marker</a> for the separator layout.
      </p>
    </DocsPage>
  )
}
