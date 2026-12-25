import { CodeBlock } from "@/components/code-block"
import { ApiTable } from "@/components/component-page"
import { DocsPage, DocHeading, type TocItem } from "@/components/docs-page"
import { Example } from "@/components/example"
import demoSrc from "@catalog/attachment/demos.go?raw"

const toc: TocItem[] = [
  ["installation", "Installation"],
  ["usage", "Usage"],
  ["composition", "Composition"],
  ["image", "Image"],
  ["states", "States"],
  ["sizes", "Sizes"],
  ["group", "Group"],
  ["trigger", "Trigger"],
  ["api-reference", "API Reference"],
]

export function AttachmentPage() {
  return (
    <DocsPage
      title="Attachment"
      description="Displays a file or image attachment with media, metadata, upload state, and actions."
      toc={toc}
      prev={{ title: "Aspect Ratio", to: "/docs/components/aspect-ratio" }}
      next={{ title: "Avatar", to: "/docs/components/avatar" }}
    >
      <Example
        id="demo"
        demo="attachment/demo"
        source={demoSrc}
        height={430}
        align="start"
      />

      <DocHeading id="installation">Installation</DocHeading>
      <CodeBlock lang="bash" code="go get github.com/mingslife/shadcn-mygo" />

      <DocHeading id="usage">Usage</DocHeading>
      <CodeBlock
        lang="go"
        code={`import "github.com/mingslife/shadcn-mygo/components"`}
      />
      <CodeBlock
        lang="go"
        code={`components.Attachment(components.AttachmentProps{
    Title:       "sales-dashboard.pdf",
    Description: "PDF · 2.4 MB",
    Removable:   true,
    OnRemove: func() {
        // drop the file from the app's list
    },
})`}
      />

      <DocHeading id="composition">Composition</DocHeading>
      <p>
        Use the following composition to build an attachment:
      </p>
      <CodeBlock
        lang="text"
        code={`components.Attachment
├── Media (Props.Icon)
├── Content
│   ├── Title (Props.Title)
│   └── Description (Props.Description)
├── Actions (Props.Actions → AttachmentAction; Props.Removable adds the ×)
└── Trigger (the returned element's OnClick)`}
      />
      <p>
        Use <code>components.AttachmentGroup</code> to lay out multiple attachments in a
        scrollable row:
      </p>
      <CodeBlock
        lang="text"
        code={`components.AttachmentGroup
├── components.Attachment
└── components.Attachment`}
      />

      <DocHeading id="image">Image</DocHeading>
      <p>
        Set <code>Image</code> to a decoded photo (as <code>variant=&quot;image&quot;</code>) and{" "}
        <code>Vertical: true</code> to stack the media above the content, as{" "}
        <code>orientation=&quot;vertical&quot;</code> with image media.
      </p>
      <Example
        id="image-example"
        demo="attachment/image"
        source={demoSrc}
        height={240}
        align="start"
      />

      <DocHeading id="states">States</DocHeading>
      <p>
        Set <code>State</code> to reflect the upload lifecycle:{" "}
        <code>AttachmentIdle</code> draws a dashed edge, <code>Uploading</code> spins in the
        media box and shimmers the title, <code>Processing</code> shimmers the title while the
        file is read, and <code>Error</code> switches to a destructive treatment.
      </p>
      <Example
        id="states-example"
        demo="attachment/states"
        source={demoSrc}
        height={420}
        align="start"
        scroll
      />

      <DocHeading id="sizes">Sizes</DocHeading>
      <p>
        Use <code>Size</code> to switch between <code>AttachmentSizeDefault</code>,{" "}
        <code>AttachmentSizeSM</code> and <code>AttachmentSizeXS</code>.
      </p>
      <Example
        id="sizes-example"
        demo="attachment/sizes"
        source={demoSrc}
        height={280}
        align="start"
      />

      <DocHeading id="group">Group</DocHeading>
      <p>
        Wrap attachments in <code>components.AttachmentGroup</code> to lay them out in a
        horizontally scrollable, snapping row with an edge fade. Pass a{" "}
        <code>*ui.ScrollState</code> to keep the row's scroll place across frames.
      </p>
      <Example
        id="group-example"
        demo="attachment/group"
        source={demoSrc}
        height={180}
        align="start"
        scroll
      />

      <DocHeading id="trigger">Trigger</DocHeading>
      <p>
        The returned element&apos;s <code>OnClick</code> is the full-card trigger: it opens
        a link or dialog while the actions stay independently clickable.
      </p>
      <Example
        id="trigger-example"
        demo="attachment/trigger"
        source={demoSrc}
        height={180}
        align="start"
      />

      <DocHeading id="api-reference">API Reference</DocHeading>
      <h3>Attachment</h3>
      <p>
        The file card; the × button calls <code>OnRemove</code> and the returned element&apos;s{" "}
        <code>OnClick</code> is the full-card trigger.
      </p>
      <ApiTable
        rows={[
          ["Title", "string", "—"],
          ["Description", "string", '""'],
          ["Icon", "*ui.SVG", "nil (file glyph)"],
          ["Image", "ui.ImageSource", "nil (icon media)"],
          ["State", "Done | Idle | Uploading | Processing | Error", "Done"],
          ["Size", "Default | SM | XS", "Default"],
          ["Vertical", "bool", "false"],
          ["Removable", "bool", "false"],
          ["Actions", "func()", "nil"],
          ["OnClick", "func()", "nil"],
          ["OnRemove", "func()", "nil"],
        ]}
      />
      <h3>AttachmentAction</h3>
      <p>An icon-only action button; returns whether it was clicked.</p>
      <ApiTable
        rows={[
          ["icon", "*ui.SVG", "—"],
          ["label", "string", "—"],
        ]}
      />
      <h3>AttachmentGroup</h3>
      <p>Lays the cards out in a horizontally scrollable row, 12 apart.</p>
      <ApiTable rows={[["content", "func()", "—"]]} />
    </DocsPage>
  )
}
