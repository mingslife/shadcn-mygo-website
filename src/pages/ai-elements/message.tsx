import { CodeBlock } from "@/components/code-block"
import { DocsPage, DocHeading, type TocItem } from "@/components/docs-page"
import { Example } from "@/components/example"
import messageSrc from "@catalog/aielements/message.go?raw"

const toc: TocItem[] = [
  ["installation", "Installation"],
  ["usage", "Usage"],
  ["actions", "Actions"],
  ["markdown", "Markdown"],
]

export function AIMessagePage() {
  return (
    <DocsPage
      title="Message"
      description="One turn. The person's message, and the agent's reply with its actions."
      toc={toc}
      prev={{ title: "Inline Citation", to: "/docs/ai-elements/inline-citation" }}
      next={{ title: "Model Selector", to: "/docs/ai-elements/model-selector" }}
    >
      <Example
        id="demo"
        demo="ai-elements/message-pattern"
        source={messageSrc}
        height={460}
      />
      <p>
        Use Message for one turn in a thread. The person's text is a <a href="/docs/components/bubble">Bubble</a> on a{" "}
        <a href="/docs/components/message">Message</a> aligned to the end. The agent's reply is markdown on a Message,
        with actions under it. A thread of these turns is <a href="/docs/ai-elements/chat">Chat</a>.
      </p>

      <DocHeading id="installation">Installation</DocHeading>
      <p>
        Message is built with the <a href="/docs/components/message">Message</a>,{" "}
        <a href="/docs/components/bubble">Bubble</a>, and <a href="/docs/components/tooltip">Tooltip</a>{" "}
        components.
      </p>
      <CodeBlock lang="bash" code="go get github.com/mingslife/shadcn-mygo" />

      <DocHeading id="usage">Usage</DocHeading>
      <CodeBlock lang="go" code={`import "github.com/mingslife/shadcn-mygo/components"`} />
      <CodeBlock
        lang="go"
        code={`components.Message(components.MessageEnd, nil, func() {
    components.MessageContent(components.MessageEnd, func() {
        components.Bubble(components.BubbleProps{
            Align:   components.BubbleEnd,
            Variant: components.BubbleMuted,
        }, "How do I add a settings dialog?")
    })
})

components.Message(components.MessageStart, nil, func() {
    components.MessageContent(components.MessageStart, func() {
        ui.Text("Install Dialog, then open it from the gear button.")
        components.MessageFooterWith(func() {
            components.Button("", components.ButtonProps{
                Variant: components.ButtonGhost, Size: components.ButtonSizeIconSM,
                Icon: copyIcon, Title: "Copy",
            })
        })
    })
})`}
      />
      <p>
        See <a href="/docs/components/message">Message</a>.
      </p>

      <DocHeading id="actions">Actions</DocHeading>
      <p>
        Put actions in <code>MessageFooterWith</code>. It follows the message alignment, so on the person's turn the
        actions sit on the right. Use ghost icon buttons with a tooltip for each.
      </p>
      <ul>
        <li>
          <strong>Copy</strong> writes the reply to the clipboard and swaps to a check for two seconds.
        </li>
        <li>
          <strong>Good response</strong> and <strong>Bad response</strong> are toggles. Toggle their pressed state
          so screen readers announce it.
        </li>
        <li>
          <strong>Retry</strong> runs the turn again.
        </li>
        <li>
          <strong>Edit</strong> on the person's turn puts the text back in the field.
        </li>
      </ul>

      <DocHeading id="markdown">Markdown</DocHeading>
      <p>
        The reply streams as markdown. Render paragraphs and inline runs with <code>ui.RichText</code>, and route
        fenced code to <a href="/docs/components/code-block">Code Block</a> so code in the reply gets line numbers and
        a copy button.
      </p>
      <CodeBlock
        lang="go"
        code={`ui.RichText(func() {
    ui.Text("Install Dialog, then open it from the gear button in ")
    ui.Text("site-header.tsx").Style(s.Font("Geist Mono"), s.Background(tk.Muted), s.Padding(2, 4))
    ui.Text(".")
})

components.CodeBlock(func() {
    components.CodeBlockContent("npx shadcn@latest add dialog", components.CodeBlockContentProps{})
})`}
      />

    </DocsPage>
  )
}
