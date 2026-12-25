import { CodeBlock } from "@/components/code-block"
import { ApiTable } from "@/components/component-page"
import { DocsPage, DocHeading, type TocItem } from "@/components/docs-page"
import { Example } from "@/components/example"
import demoSrc from "@catalog/message/demos.go?raw"

const toc: TocItem[] = [
  ["installation", "Installation"],
  ["usage", "Usage"],
  ["composition", "Composition"],
  ["features", "Features"],
  ["avatar", "Avatar"],
  ["group", "Group"],
  ["header-and-footer", "Header and Footer"],
  ["actions", "Actions"],
  ["attachment", "Attachment"],
  ["accessibility", "Accessibility"],
  ["api-reference", "API Reference"],
]

export function MessagePage() {
  return (
    <DocsPage
      title="Message"
      description="Displays a message in a conversation, with optional avatar, header, footer, and alignment."
      toc={toc}
      prev={{ title: "Menubar", to: "/docs/components/menubar" }}
      next={{ title: "Message Scroller", to: "/docs/components/message-scroller" }}
    >
      <Example
        id="demo"
        demo="message/demo"
        source={demoSrc}
        height={480}
        scroll
      />

      <p>The <code>Message</code> component lays out a single message in a conversation. It handles the avatar, alignment, header, and footer around the message surface.</p>
      <p>For AI apps, you can render reasoning steps, tool calls and assistant messages using the <code>Message</code> component.</p>

      <DocHeading id="installation">Installation</DocHeading>
      <CodeBlock lang="bash" code="go get github.com/mingslife/shadcn-mygo" />

      <DocHeading id="usage">Usage</DocHeading>
      <CodeBlock lang="go" code={`import "github.com/mingslife/shadcn-mygo/components"`} />
      <CodeBlock
        lang="go"
        code={`components.Message(components.MessageStart,
    func() { components.MessageAvatar("CN") },
    func() {
        components.MessageContent(components.MessageStart, func() {
            components.Bubble(components.BubbleProps{Variant: components.BubbleMuted}, "How can I help you today?")
        })
    })`}
      />
      <p>
        <strong>Note:</strong> <code>Message</code> owns the row layout — avatar, alignment, header, and footer. Render
        the visible message surface inside it with <a href="/docs/components/bubble">Bubble</a>. For the scroll container
        around a conversation, use <a href="/docs/components/message-scroller">MessageScroller</a>.
      </p>

      <DocHeading id="composition">Composition</DocHeading>
      <p>Use the following composition to build a message:</p>
      <CodeBlock
        lang="text"
        code={`components.Message
├── components.MessageAvatar
└── components.MessageContent
    ├── components.MessageHeader
    ├── components.Bubble
    └── components.MessageFooter / MessageFooterWith`}
      />
      <p>
        Use <code>MessageGroup</code> to stack consecutive messages from the same sender:
      </p>
      <CodeBlock lang="text" code={`components.MessageGroup\n├── components.Message\n└── components.Message`} />

      <DocHeading id="features">Features</DocHeading>
      <ul>
        <li>Start and end alignment for sender and receiver rows</li>
        <li>Avatar slot that anchors to the bottom of the message</li>
        <li>Header and footer slots for sender names, status, and message actions</li>
        <li>Footer follows the message side; actions stay aligned on end rows</li>
        <li>Group wrapper for stacking consecutive messages from the same sender</li>
      </ul>

      <DocHeading id="avatar">Avatar</DocHeading>
      <p>
        Use <code>MessageAvatar</code> to render an avatar next to the message. Pass <code>MessageEnd</code> to align the
        row to the end of the conversation.
      </p>
      <Example
        id="avatar-example"
        demo="message/avatar"
        source={demoSrc}
        height={420}
        scroll
      />
      <ApiTable
        rows={[
          ["MessageStart", "Align", "Align the message to the start of the conversation."],
          ["MessageEnd", "Align", "Align the message to the end of the conversation."],
        ]}
      />

      <DocHeading id="group">Group</DocHeading>
      <p>
        Use <code>MessageGroup</code> to stack consecutive messages from the same sender. Render an empty{" "}
        <code>MessageAvatar</code> on the earlier messages to keep them aligned with the avatar on the last one.
      </p>
      <Example
        id="group-example"
        demo="message/group"
        source={demoSrc}
        height={300}
        scroll
      />

      <DocHeading id="header-and-footer">Header and Footer</DocHeading>
      <p>
        Use <code>MessageHeader</code> for a sender name and <code>MessageFooter</code> for metadata such as a delivery or
        read status.
      </p>
      <Example
        id="header-footer-example"
        demo="message/header-footer"
        source={demoSrc}
        height={320}
        scroll
      />

      <DocHeading id="actions">Actions</DocHeading>
      <p>
        Place message-level actions in <code>MessageFooterWith</code>, such as copy, retry, or feedback buttons.
      </p>
      <Example
        id="actions-example"
        demo="message/actions"
        source={demoSrc}
        height={320}
        scroll
      />

      <DocHeading id="attachment">Attachment</DocHeading>
      <p>
        Compose <code>Attachment</code> inside the message content for files and images.
      </p>
      <Example
        id="attachment-example"
        demo="message/attachment"
        source={demoSrc}
        height={520}
        scroll
      />

      <DocHeading id="accessibility">Accessibility</DocHeading>
      <p>
        <code>Message</code> is a presentational layout wrapper. Accessibility comes from the content you place inside it.
      </p>
      <h3>Label icon-only actions</h3>
      <p>
        Action buttons in the footer are usually icon-only, so give each one a <code>Title</code>.
      </p>
      <CodeBlock
        lang="go"
        code={`components.MessageFooterWith(func() {
    components.Button("", components.ButtonProps{
        Variant: components.ButtonGhost, Size: components.ButtonSizeIcon,
        Icon: copyIcon, Title: "Copy",
    })
})`}
      />
      <h3>Status updates</h3>
      <p>
        For in-progress messages, use a <a href="/docs/components/marker">Marker</a> with <code>Status</code> so assistive
        tech announces the update as it appears.
      </p>
      <CodeBlock
        lang="go"
        code={`components.MarkerWith(components.MarkerProps{Status: true}, func() {
    components.Spinner()
    components.MarkerContent("Checking the logs...")
})`}
      />

      <DocHeading id="api-reference">API Reference</DocHeading>
      <h3>Message</h3>
      <p>
        <code>Message(a MessageAlign, avatar func(), content func()) ui.Element</code> draws the row; a nil avatar
        leaves no slot, while an empty <code>MessageAvatar("")</code> reserves the space for group alignment.
      </p>
      <ApiTable
        rows={[
          ["a", "MessageStart | MessageEnd", "MessageStart"],
          ["avatar", "func()", "nil"],
          ["content", "func()", "—"],
        ]}
      />
      <h3>MessageGroup</h3>
      <p>
        <code>MessageGroup(content func()) ui.Element</code> stacks consecutive rows with 8 between them.
      </p>
      <h3>MessageAvatar</h3>
      <p>
        <code>MessageAvatar(initials string) ui.Element</code> draws the round 32px avatar, aligned to the row's foot.
      </p>
      <h3>MessageContent</h3>
      <p>
        <code>MessageContent(a MessageAlign, content func()) ui.Element</code> wraps the header, surface, and footer,
        aligned to the row's side.
      </p>
      <h3>MessageHeader / MessageFooter / MessageFooterWith</h3>
      <p>
        <code>MessageHeader(text)</code> and <code>MessageFooter(text)</code> draw the small muted lines above and
        below the surface; <code>MessageFooterWith(content)</code> builds a footer of actions and status.
      </p>
    </DocsPage>
  )
}