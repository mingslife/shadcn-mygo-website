import { CodeBlock } from "@/components/code-block"
import { ApiTable } from "@/components/component-page"
import { DocsPage, DocHeading, type TocItem } from "@/components/docs-page"
import { Example } from "@/components/example"
import { Copy, Download, FileText, RefreshCcw, ThumbsDown, ThumbsUp } from "lucide-react"
import demoSrc from "@catalog/message/demos.go?raw"
import avatar02 from "@catalog/internal/chattheme/avatars/02.png"
import avatar03 from "@catalog/internal/chattheme/avatars/03.png"
import avatar10 from "@catalog/internal/chattheme/avatars/10.png"
import workspacePhoto from "@catalog/attachment/photos/workspace.jpg"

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

function Row({ end = false, children }: { end?: boolean; children: React.ReactNode }) {
  return <div className={`flex w-full gap-2 ${end ? "flex-row-reverse" : ""}`}>{children}</div>
}

function Cap({ children, image, footer = false }: { children: React.ReactNode; image?: string; footer?: boolean }) {
  return (
    <span className={`flex size-8 shrink-0 items-center justify-center self-end overflow-hidden rounded-full bg-muted text-xs font-medium text-muted-foreground ${footer ? "-translate-y-8" : ""}`}>
      {image ? <img src={image} alt="" className="size-full object-cover grayscale" /> : children}
    </span>
  )
}

function Balloon({ muted = false, end = false, children }: { muted?: boolean; end?: boolean; children: React.ReactNode }) {
  return (
    <div
      className={`max-w-[80%] rounded-2xl px-3 py-2 text-sm ${
        muted ? "bg-muted text-foreground" : "bg-primary text-primary-foreground"
      } ${end ? "self-end" : "self-start"}`}
    >
      {children}
    </div>
  )
}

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
        preview={
          <div className="flex w-full max-w-sm flex-col gap-6 py-12">
            <Row end><Cap image={avatar10}>ME</Cap><div className="flex grow flex-col gap-2.5"><Balloon end>Deploying to prod real quick.</Balloon></div></Row>
            <Row><Cap image={avatar02}>R</Cap><div className="flex grow flex-col gap-2.5"><Balloon muted>It's 4:55 PM. On a Friday.</Balloon></div></Row>
            <Row end><Cap image={avatar10} footer>ME</Cap><div className="flex grow flex-col gap-2.5"><Balloon end>It's a one-line change.</Balloon><span className="self-end px-3 text-xs font-medium text-muted-foreground">Delivered</span></div></Row>
            <Row><Cap image={avatar02}>R</Cap><div className="flex grow flex-col gap-2"><Balloon muted>It's always a one-line change 😭.</Balloon><div className="relative self-start"><Balloon muted>Alright, let me take a look.</Balloon><span aria-label="Reactions: thumbs up" className="absolute -bottom-3 right-2 rounded-full border bg-background px-1 text-xs">👍</span></div></div></Row>
            <p className="text-sm text-muted-foreground"><span className="font-medium">Oliver</span> is typing...</p>
          </div>
        }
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
        preview={
          <div className="flex w-full max-w-sm flex-col gap-6 py-12">
            <Row><Cap image={avatar03}>R</Cap><div className="flex grow flex-col"><Balloon muted>The build failed during dependency installation.</Balloon></div></Row>
            <Row end><Cap image={avatar10}>R</Cap><div className="flex grow flex-col"><Balloon end>Can you share the exact error?</Balloon></div></Row>
            <Row><Cap image={avatar03}>R</Cap><div className="flex grow flex-col gap-2"><Balloon muted>Here's the error from the logs</Balloon><Balloon muted>Something went wrong with the build. The libraries are not installed correctly. Try running the build again.</Balloon></div></Row>
          </div>
        }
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
        preview={
          <div className="flex w-full max-w-sm flex-col gap-2 py-12">
            <Row><span className="size-8 shrink-0" /><div className="flex grow flex-col"><Balloon muted>I checked the registry addresses.</Balloon></div></Row>
            <Row><Cap image={avatar02}>CN</Cap><div className="flex grow flex-col"><Balloon muted>The component and example JSON now live under the UI registry.</Balloon></div></Row>
          </div>
        }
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
        preview={
          <div className="flex w-full max-w-sm flex-col gap-8 py-12">
            <div className="flex flex-col gap-2.5">
              <span className="px-3 text-xs font-medium text-muted-foreground">Olivia</span>
              <Balloon muted>I already checked the logs.</Balloon>
            </div>
            <div className="flex flex-col gap-2.5">
              <Balloon end>Send the report to the team. Ping @shadcn if you need help.</Balloon>
              <span className="self-end px-3 text-xs font-medium text-muted-foreground">Read <span className="font-normal">Yesterday</span></span>
            </div>
          </div>
        }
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
        preview={
          <div className="flex w-full max-w-sm flex-col gap-8 py-12">
            <div className="flex flex-col gap-2.5">
              <Balloon muted>The install failure is coming from the workspace package.</Balloon>
              <div className="flex gap-1 px-3 text-muted-foreground">
                {[["Copy", Copy], ["Like", ThumbsUp], ["Dislike", ThumbsDown]].map(([label, Icon]) => {
                  const ActionIcon = Icon as typeof Copy
                  return <button key={label as string} type="button" aria-label={label as string} title={label as string} className="flex size-8 items-center justify-center rounded-lg hover:bg-muted"><ActionIcon className="size-4" /></button>
                })}
              </div>
            </div>
            <div className="flex flex-col gap-2.5">
              <Balloon end>Okay drop me a link. Taking a look...</Balloon>
              <div className="flex items-center gap-2 self-end px-3 text-xs">
                <span className="text-destructive">Failed to send</span>
                <button type="button" aria-label="Retry" title="Retry" className="rounded-full p-1 text-muted-foreground hover:bg-muted"><RefreshCcw className="size-3" /></button>
              </div>
            </div>
          </div>
        }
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
        preview={
          <div className="flex w-full max-w-sm flex-col gap-8 py-12">
            <div className="flex flex-col items-end gap-2.5">
              <img src={workspacePhoto} alt="Workspace" className="size-24 rounded-xl object-cover" />
              <Balloon end>Here's the image. Can you add it to the PDF? Use it for the cover page.</Balloon>
            </div>
            <div className="flex flex-col gap-2.5">
              <Balloon muted>Done. Here's the PDF with the image added as the cover page.</Balloon>
              <div className="flex w-fit min-w-40 items-center gap-3 rounded-xl border p-2 text-sm">
                <span className="flex size-8 items-center justify-center rounded-md bg-muted"><FileText className="size-4" /></span>
                <span className="flex flex-col">
                  <span className="font-medium">sales-dashboard.pdf</span>
                  <span className="text-xs text-muted-foreground">PDF · 2.4 MB</span>
                </span>
                <button type="button" aria-label="Download" title="Download" className="rounded-md bg-secondary p-2 text-secondary-foreground"><Download className="size-4" /></button>
              </div>
            </div>
            <div className="flex flex-col items-end"><Balloon end>Thanks. Looks good.</Balloon></div>
          </div>
        }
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