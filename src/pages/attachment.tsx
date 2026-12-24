import type * as React from "react"
import {
  Check,
  Clock,
  Copy,
  FileCode,
  FileSearch,
  FileText,
  FileWarning,
  RefreshCw,
  Table,
  X,
} from "lucide-react"
import { CodeBlock } from "@/components/code-block"
import { ApiTable } from "@/components/component-page"
import { DocsPage, DocHeading, type TocItem } from "@/components/docs-page"
import { Example } from "@/components/example"
import { cn } from "@/lib/utils"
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
        preview={
          <div className="flex w-96 flex-col gap-3">
            <div className="flex gap-3">
              {photos.map((p) => (
                <PreviewCard key={p.name} vertical title={p.name} description={p.meta} media={<img src={p.src} alt="" className="aspect-square w-full object-cover" />} />
              ))}
            </div>
            <PreviewCard title="sales-dashboard.pdf" description="Uploading · 64%" media={<Spinner />} removable />
            <PreviewCard title="message-renderer.tsx" description="TypeScript · 12 KB" media={<FileCode />} removable />
          </div>
        }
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
        preview={
          <div className="flex w-96 gap-3">
            {photos.map((p) => (
              <PreviewCard key={p.name} vertical title={p.name} description={p.meta} media={<img src={p.src} alt="" className="aspect-square w-full object-cover" />} removable />
            ))}
          </div>
        }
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
        preview={
          <div className="flex w-96 flex-col gap-2">
            <PreviewCard dashed title="selected-file.pdf" description="Ready to upload" media={<Clock />} removable />
            <PreviewCard title="design-system.zip" description="Uploading · 64%" media={<Spinner />} removable />
            <PreviewCard title="market-research.pdf" description="Processing document" media={<FileText />} removable />
            <PreviewCard
              error
              title="financial-model.xlsx"
              description="Upload failed. Try again."
              media={<FileWarning />}
              actions={<><RefreshCw className="size-3.5" /><X className="size-3.5" /></>}
            />
            <PreviewCard title="uploaded-report.pdf" description="Uploaded · 1.8 MB" media={<Check />} removable />
          </div>
        }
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
        preview={
          <div className="flex w-96 flex-col gap-3">
            <PreviewCard title="Default attachment" description="PDF · 2.4 MB" media={<FileText />} />
            <PreviewCard small title="Small attachment" description="PDF · 2.4 MB" media={<FileText />} />
            <PreviewCard xs title="Extra small attachment" media={<FileText />} />
          </div>
        }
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
        preview={
          <div className="scroll-fade-x scrollbar-none flex w-96 snap-x snap-mandatory gap-3 overflow-x-auto overscroll-x-contain scroll-px-1 py-1">
            <PreviewCard className="w-64 shrink-0 snap-start" title="briefing-notes.pdf" description="PDF · 1.4 MB" media={<FileText />} removable />
            <PreviewCard className="w-64 shrink-0 snap-start" title="workspace.png" description="PNG · 820 KB" media={<img src={photos[0].src} alt="" className="size-full object-cover" />} removable />
            <PreviewCard className="w-64 shrink-0 snap-start" title="customers.csv" description="CSV · 18 KB" media={<Table />} removable />
            <PreviewCard className="w-64 shrink-0 snap-start" title="renderer.tsx" description="TSX · 12 KB" media={<FileCode />} removable />
          </div>
        }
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
        preview={
          <PreviewCard
            className="w-96"
            title="research-summary.pdf"
            description="Open preview dialog"
            media={<FileSearch />}
            actions={<><Copy className="size-3.5" /><X className="size-3.5" /></>}
          />
        }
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

const photos = [
  {
    name: "workspace.png",
    meta: "PNG · 820 KB",
    src: "https://images.unsplash.com/photo-1497366754035-f200968a6e72?w=240&h=240&fit=crop&q=70&auto=format",
  },
  {
    name: "desk-reference.jpg",
    meta: "JPG · 1.1 MB",
    src: "https://images.unsplash.com/photo-1497215728101-856f4ea42174?w=240&h=240&fit=crop&q=70&auto=format",
  },
  {
    name: "office-reference.jpg",
    meta: "JPG · 940 KB",
    src: "https://images.unsplash.com/photo-1497366811353-6870744d04b2?w=240&h=240&fit=crop&q=70&auto=format",
  },
]

function Spinner() {
  return (
    <span className="size-4 animate-spin rounded-full border-[1.5px] border-current border-t-transparent text-muted-foreground" />
  )
}

function PreviewCard({
  title,
  description,
  media,
  removable,
  actions,
  vertical,
  small,
  xs,
  dashed,
  error,
  className,
}: {
  title: string
  description?: string
  media?: React.ReactNode
  removable?: boolean
  actions?: React.ReactNode
  vertical?: boolean
  small?: boolean
  xs?: boolean
  dashed?: boolean
  error?: boolean
  className?: string
}) {
  return (
    <div
      className={cn(
        "group flex min-w-40 items-center gap-2 rounded-2xl border bg-background p-2 text-sm",
        vertical && "relative w-30 min-w-0 flex-col items-start p-2",
        small && "gap-2.5 p-1.5 text-xs",
        xs && "gap-1.5 rounded-xl p-1 text-xs",
        dashed && "border-dashed",
        error && "border-destructive/30",
        className
      )}
    >
      {media && (
        <span
          className={cn(
            "flex size-10 shrink-0 items-center justify-center overflow-hidden rounded-lg bg-muted [&_svg]:size-4",
            vertical && "aspect-square h-auto w-full [&_svg]:size-6",
            small && "size-8",
            xs && "size-7 rounded-md",
            error && "bg-destructive/10 text-destructive"
          )}
        >
          {media}
        </span>
      )}
      <span className={cn("min-w-0 flex-1 leading-tight", vertical && "w-full px-1")}>
        <b className="block truncate font-medium">{title}</b>
        {description && !xs && (
          <span className={cn("mt-0.5 block truncate text-xs text-muted-foreground", error && "text-destructive/80")}>
            {description}
          </span>
        )}
      </span>
      {(removable || actions) && (
        <span className={cn("flex shrink-0 items-center gap-1 text-muted-foreground", vertical && "absolute top-3 right-3")}>
          {actions}
          {removable && (
            <span className="flex size-6 items-center justify-center rounded-full hover:bg-muted">
              <X className="size-3" />
            </span>
          )}
        </span>
      )}
    </div>
  )
}
