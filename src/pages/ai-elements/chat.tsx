import { CodeBlock } from "@/components/code-block"
import { DocsPage, DocHeading, type TocItem } from "@/components/docs-page"
import { Example } from "@/components/example"
import chatSrc from "@catalog/aielements/chat.go?raw"

const toc: TocItem[] = [
  ["installation", "Installation"],
  ["usage", "Usage"],
]

export function AIChatPage() {
  return (
    <DocsPage
      title="Chat"
      description="The thread. Message Scroller keeps your place while the reply streams."
      toc={toc}
      prev={{ title: "Chain of Thought", to: "/docs/ai-elements/chain-of-thought" }}
      next={{ title: "Checkpoint", to: "/docs/ai-elements/checkpoint" }}
    >
      <Example
        id="demo"
        demo="ai-elements/chat-demo"
        source={chatSrc}
        height={800}
        scroll
      />
      <p>
        Chat is the thread of a conversation with the agent. Each turn is a <a href="/docs/ai-elements/message">Message</a>{" "}
        inside a <a href="/docs/components/message-scroller">Message Scroller</a>. The person's message is the scroll
        anchor, so a new question settles near the top and the reply streams in under it. The field is a{" "}
        <a href="/docs/ai-elements/prompt-input">Prompt Input</a>.
      </p>

      <DocHeading id="installation">Installation</DocHeading>
      <p>
        Chat is built with the <a href="/docs/components/message-scroller">Message Scroller</a>,{" "}
        <a href="/docs/components/message">Message</a>, <a href="/docs/components/bubble">Bubble</a>, and{" "}
        <a href="/docs/components/input-group">Input Group</a> components.
      </p>
      <CodeBlock lang="bash" code="go get github.com/mingslife/shadcn-mygo" />

      <DocHeading id="usage">Usage</DocHeading>
      <CodeBlock lang="go" code={`import "github.com/mingslife/shadcn-mygo/components"`} />
      <CodeBlock
        lang="go"
        code={`feed := ui.NewScrollState()
count := ui.NewSignal(0)

components.MessageScrollerWith(feed, components.MessageScrollerProps{
    Count:      count,
    AutoScroll: true,
}, func() {
    components.MessageScrollerItem("turn-1", true, func() {
        components.Message(components.MessageEnd, nil, func() {
            components.MessageContent(components.MessageEnd, func() {
                components.Bubble(components.BubbleProps{
                    Align:   components.BubbleEnd,
                    Variant: components.BubbleMuted,
                }, text)
            })
        })
    })
})`}
      />
      <p>
        The anchor goes on the person's turn. <code>AutoScroll</code> follows the reply while the person stays at the
        live edge.
      </p>
      <p>
        See <a href="/docs/components/message-scroller">Message Scroller</a>.
      </p>
    </DocsPage>
  )
}
