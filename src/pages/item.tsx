import { CodeBlock } from "@/components/code-block"
import { ApiTable } from "@/components/component-page"
import { DocsPage, DocHeading, type TocItem } from "@/components/docs-page"
import { Example } from "@/components/example"
import demoSrc from "@catalog/item/demos.go?raw"

const toc: TocItem[] = [
  ["installation", "Installation"],
  ["usage", "Usage"],
  ["composition", "Composition"],
  ["item-vs-field", "Item vs Field"],
  ["variant", "Variant"],
  ["size", "Size"],
  ["icon", "Icon"],
  ["avatar", "Avatar"],
  ["image", "Image"],
  ["group", "Group"],
  ["header", "Header"],
  ["link", "Link"],
  ["dropdown", "Dropdown"],
  ["rtl", "RTL"],
  ["api-reference", "API Reference"],
]

function ItemShell({
  variant = "default",
  children,
}: {
  variant?: "default" | "outline" | "muted"
  children: React.ReactNode
}) {
  const cls =
    variant === "outline" ? "border-border" : variant === "muted" ? "border-transparent bg-muted/50" : "border-transparent"
  return <div className={`flex w-full items-center gap-2.5 rounded-lg border px-3 py-2.5 text-sm ${cls}`}>{children}</div>
}

function InboxGlyph() {
  return (
    <svg className="size-4 shrink-0" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
      <polyline points="22 12 16 12 14 15 10 15 8 12 2 12" />
      <path d="M5.45 5.11 2 12v6a2 2 0 0 0 2 2h16a2 2 0 0 0 2-2v-6l-3.45-6.89A2 2 0 0 0 16.76 4H7.24a2 2 0 0 0-1.79 1.11z" />
    </svg>
  )
}

function Text({ title, desc }: { title: string; desc: string }) {
  return (
    <div className="flex grow flex-col gap-1">
      <span className="font-medium">{title}</span>
      <span className="text-muted-foreground">{desc}</span>
    </div>
  )
}

export function ItemPage() {
  return (
    <DocsPage
      title="Item"
      description="A versatile component for displaying content with media, title, description, and actions."
      toc={toc}
      prev={{ title: "Input OTP", to: "/docs/components/input-otp" }}
      next={{ title: "Kbd", to: "/docs/components/kbd" }}
    >
      <Example
        id="demo"
        demo="item/demo"
        source={demoSrc}
        height={260}
        preview={
          <div className="flex w-full max-w-md flex-col gap-6">
            <ItemShell variant="outline">
              <Text title="Basic Item" desc="A simple item with title and description." />
              <button className="h-7 shrink-0 rounded-lg border border-input px-2.5 text-[0.8rem] font-medium">Action</button>
            </ItemShell>
            <ItemShell variant="outline">
              <span className="shrink-0">✓</span>
              <span className="grow font-medium">Your profile has been verified.</span>
              <span className="shrink-0 text-muted-foreground">›</span>
            </ItemShell>
          </div>
        }
      />
      <p>
        The <code>Item</code> component is a straightforward flex container that can house nearly any type of content.
        Use it to display a title, description, and actions. Group it with the <code>ItemGroup</code> component to
        create a list of items.
      </p>

      <DocHeading id="installation">Installation</DocHeading>
      <CodeBlock lang="bash" code="go get github.com/mingslife/shadcn-mygo" />

      <DocHeading id="usage">Usage</DocHeading>
      <CodeBlock lang="go" code={`import "github.com/mingslife/shadcn-mygo/components"`} />
      <CodeBlock
        lang="go"
        code={`components.Item(c, components.ItemProps{}, func() {
    components.ItemMediaWith(c, components.ItemMediaProps{Variant: components.ItemMediaIcon}, func() {
        ui.Icon(c, icon).FontSize(16)
    })
    components.ItemContent(c, func() {
        components.ItemTitle(c, "Title")
        components.ItemDescription(c, "Description")
    })
    components.ItemActions(c, func() {
        components.Button(c, "Action", components.ButtonProps{})
    })
})`}
      />

      <DocHeading id="composition">Composition</DocHeading>
      <p>
        Use the following composition to build an <code>Item</code>:
      </p>
      <CodeBlock
        lang="text"
        code={`components.ItemGroup
└── components.Item
    ├── components.ItemHeader
    ├── components.ItemMedia / ItemMediaWith
    ├── components.ItemContent
    │   ├── components.ItemTitle
    │   └── components.ItemDescription
    ├── components.ItemActions
    └── components.ItemFooter`}
      />

      <DocHeading id="item-vs-field">Item vs Field</DocHeading>
      <p>
        Use <code>Field</code> if you need to display a form input such as a checkbox, input, radio, or select.
      </p>
      <p>
        If you only need to display content such as a title, description, and actions, use <code>Item</code>.
      </p>

      <DocHeading id="variant">Variant</DocHeading>
      <p>
        Use the <code>Variant</code> prop to change the visual style of the item.
      </p>
      <Example
        id="variant-example"
        demo="item/variant"
        source={demoSrc}
        height={330}
        scroll
        preview={
          <div className="flex w-full max-w-md flex-col gap-6">
            <ItemShell><InboxGlyph /><Text title="Default Variant" desc="Transparent background with no border." /></ItemShell>
            <ItemShell variant="outline"><InboxGlyph /><Text title="Outline Variant" desc="Outlined style with a visible border." /></ItemShell>
            <ItemShell variant="muted"><InboxGlyph /><Text title="Muted Variant" desc="Muted background for secondary content." /></ItemShell>
          </div>
        }
      />

      <DocHeading id="size">Size</DocHeading>
      <p>
        Use the <code>Size</code> prop to change the size of the item. Available sizes are <code>ItemSizeDefault</code>,{" "}
        <code>ItemSizeSM</code>, and <code>ItemSizeXS</code>.
      </p>
      <Example
        id="size-example"
        demo="item/size"
        source={demoSrc}
        height={330}
        scroll
        preview={
          <div className="flex w-full max-w-md flex-col gap-6">
            <ItemShell variant="outline"><InboxGlyph /><Text title="Default Size" desc="The standard size for most use cases." /></ItemShell>
            <ItemShell variant="outline"><InboxGlyph /><Text title="Small Size" desc="A compact size for dense layouts." /></ItemShell>
            <div className="flex w-full items-center gap-2 rounded-lg border border-border px-2.5 py-2 text-sm">
              <InboxGlyph />
              <div className="flex grow flex-col">
                <span className="font-medium">Extra Small Size</span>
                <span className="text-xs text-muted-foreground">The most compact size available.</span>
              </div>
            </div>
          </div>
        }
      />

      <DocHeading id="icon">Icon</DocHeading>
      <p>
        Use <code>ItemMediaWith</code> with <code>ItemMediaIcon</code> to display an icon.
      </p>
      <Example
        id="icon-example"
        demo="item/icon"
        source={demoSrc}
        height={180}
        preview={
          <div className="w-full max-w-lg">
            <ItemShell variant="outline">
              <InboxGlyph />
              <Text title="Security Alert" desc="New login detected from unknown device." />
              <button className="h-7 shrink-0 rounded-lg border border-input px-2.5 text-[0.8rem] font-medium">Review</button>
            </ItemShell>
          </div>
        }
      />

      <DocHeading id="avatar">Avatar</DocHeading>
      <p>
        Place an <code>Avatar</code> or <code>AvatarGroup</code> inside <code>ItemMedia</code> to show people.
      </p>
      <Example
        id="avatar-example"
        demo="item/avatar"
        source={demoSrc}
        height={280}
        scroll
        preview={
          <div className="flex w-full max-w-lg flex-col gap-6">
            <ItemShell variant="outline">
              <span className="flex size-10 shrink-0 items-center justify-center rounded-full bg-muted text-xs font-medium">ER</span>
              <Text title="Evil Rabbit" desc="Last seen 5 months ago" />
              <button className="flex size-8 shrink-0 items-center justify-center rounded-full border border-input">+</button>
            </ItemShell>
            <ItemShell variant="outline">
              <span className="flex -space-x-2 shrink-0">
                {["CN", "LR", "ER"].map((s) => (
                  <span key={s} className="flex size-8 items-center justify-center rounded-full bg-muted text-xs font-medium ring-2 ring-background">{s}</span>
                ))}
              </span>
              <Text title="No Team Members" desc="Invite your team to collaborate on this project." />
              <button className="h-7 shrink-0 rounded-lg border border-input px-2.5 text-[0.8rem] font-medium">Invite</button>
            </ItemShell>
          </div>
        }
      />

      <DocHeading id="image">Image</DocHeading>
      <p>
        Use <code>ItemMediaWith</code> with <code>ItemMediaImage</code> to display a clipped picture.
      </p>
      <Example
        id="image-example"
        demo="item/image"
        source={demoSrc}
        height={320}
        scroll
        preview={
          <div className="flex w-full max-w-md flex-col gap-4">
            {[
              ["Midnight City Lights", "Electric Nights", "Neon Dreams", "3:45"],
              ["Coffee Shop Conversations", "Urban Stories", "The Morning Brew", "4:05"],
              ["Digital Rain", "Binary Beats", "Cyber Symphony", "3:30"],
            ].map(([title, album, artist, duration]) => (
              <ItemShell key={title} variant="outline">
                <span className="size-10 shrink-0 rounded-sm bg-muted" />
                <div className="flex grow flex-col gap-1">
                  <span className="font-medium">
                    {title} - <span className="text-muted-foreground">{album}</span>
                  </span>
                  <span className="text-muted-foreground">{artist}</span>
                </div>
                <span className="shrink-0 text-muted-foreground">{duration}</span>
              </ItemShell>
            ))}
          </div>
        }
      />

      <DocHeading id="group">Group</DocHeading>
      <p>
        Use <code>ItemGroup</code> to group related items together.
      </p>
      <Example
        id="group-example"
        demo="item/group"
        source={demoSrc}
        height={330}
        scroll
        preview={
          <div className="flex w-full max-w-sm flex-col gap-4">
            {["shadcn", "maxleiter", "evilrabbit"].map((name) => (
              <ItemShell key={name} variant="outline">
                <span className="flex size-8 shrink-0 items-center justify-center rounded-full bg-muted text-xs font-medium">
                  {name[0].toUpperCase()}
                </span>
                <Text title={name} desc={`${name}@vercel.com`} />
                <button className="flex size-8 shrink-0 items-center justify-center rounded-full">+</button>
              </ItemShell>
            ))}
          </div>
        }
      />

      <DocHeading id="header">Header</DocHeading>
      <p>
        Use <code>ItemHeader</code> to add a header above the item content.
      </p>
      <Example
        id="header-example"
        demo="item/header"
        source={demoSrc}
        height={360}
        scroll
        preview={
          <div className="grid w-full max-w-xl grid-cols-3 gap-4">
            {[
              ["v0-1.5-sm", "Everyday tasks and UI generation."],
              ["v0-1.5-lg", "Advanced thinking or reasoning."],
              ["v0-2.0-mini", "Open Source model for everyone."],
            ].map(([name, desc]) => (
              <div key={name} className="flex flex-col gap-2.5 rounded-lg border border-border p-3 text-sm">
                <div className="aspect-square w-full rounded-sm bg-muted" />
                <div className="flex flex-col gap-1">
                  <span className="font-medium">{name}</span>
                  <span className="text-muted-foreground">{desc}</span>
                </div>
              </div>
            ))}
          </div>
        }
      />

      <DocHeading id="link">Link</DocHeading>
      <p>
        Set <code>Href</code> to render the item as a link: a pointer cursor, the muted hover wash and the url opened on
        click.
      </p>
      <Example
        id="link-example"
        demo="item/link"
        source={demoSrc}
        height={240}
        preview={
          <div className="flex w-full max-w-md flex-col gap-4">
            <ItemShell>
              <Text title="Visit our documentation" desc="Learn how to get started with our components." />
              <span className="shrink-0 text-muted-foreground">›</span>
            </ItemShell>
            <ItemShell variant="outline">
              <Text title="External resource" desc="Opens in a new tab with security attributes." />
              <span className="shrink-0 text-muted-foreground">↗</span>
            </ItemShell>
          </div>
        }
      />
      <CodeBlock
        lang="go"
        code={`components.Item(c, components.ItemProps{Href: "/dashboard"}, func() {
    components.ItemContent(c, func() {
        components.ItemTitle(c, "Dashboard")
        components.ItemDescription(c, "Overview of your account and activity.")
    })
})`}
      />

      <DocHeading id="dropdown">Dropdown</DocHeading>
      <p>Compose items inside a dropdown menu for rich selection rows.</p>
      <Example
        id="dropdown-example"
        demo="item/dropdown"
        source={demoSrc}
        height={280}
        scroll
        preview={
          <button className="h-8 rounded-lg border border-input px-3 text-sm font-medium">Select ▾</button>
        }
      />

      <DocHeading id="rtl">RTL</DocHeading>
      <p>
        Wrap the items in <code>DirectionProvider</code> with <code>DirectionRightToLeft</code> for RTL support.
      </p>
      <Example
        id="rtl-example"
        demo="item/rtl"
        source={demoSrc}
        height={260}
        preview={
          <div dir="rtl" className="flex w-full max-w-md flex-col gap-6">
            <ItemShell variant="outline">
              <Text title="عنصر أساسي" desc="عنصر بسيط يحتوي على عنوان ووصف." />
              <button className="h-7 shrink-0 rounded-lg border border-input px-2.5 text-[0.8rem] font-medium">إجراء</button>
            </ItemShell>
            <ItemShell variant="outline">
              <span className="shrink-0">✓</span>
              <span className="grow font-medium">تم التحقق من ملفك الشخصي.</span>
              <span className="shrink-0 text-muted-foreground">‹</span>
            </ItemShell>
          </div>
        }
      />

      <DocHeading id="api-reference">API Reference</DocHeading>
      <h3>Item</h3>
      <p>
        <code>Item(c, p ItemProps, content func()) ui.Element</code> draws the box; build the parts inside{" "}
        <code>content</code>.
      </p>
      <ApiTable
        rows={[
          ["Variant", "ItemDefault | ItemOutline | ItemMuted", "ItemDefault"],
          ["Group", "ItemRow | ItemColumn", "ItemRow"],
          ["Size", "ItemSizeDefault | ItemSizeSM | ItemSizeXS", "ItemSizeDefault"],
          ["Title", "string", `""`],
          ["Href", "string", `""`],
        ]}
      />
      <h3>ItemGroup</h3>
      <p>
        <code>ItemGroup(c, size ItemSize, content func()) ui.Element</code> stacks related items; the gap tightens
        around smaller items.
      </p>
      <h3>ItemMedia / ItemMediaWith</h3>
      <p>
        <code>ItemMedia(c, content)</code> is a bare media container. <code>ItemMediaWith(c, ItemMediaProps, content)</code>{" "}
        adds a variant: <code>ItemMediaIcon</code> frames a glyph, <code>ItemMediaImage</code> clips a picture to a
        rounded square that follows the item's size.
      </p>
      <ApiTable rows={[["Variant", "ItemMediaDefault | ItemMediaIcon | ItemMediaImage", "ItemMediaDefault"]]} />
      <h3>ItemContent / ItemTitle / ItemDescription</h3>
      <p>
        <code>ItemContent(c, content)</code> wraps the text; <code>ItemTitle(c, text)</code> and{" "}
        <code>ItemDescription(c, text)</code> draw the heading and the muted line.
      </p>
      <h3>ItemActions / ItemHeader / ItemFooter</h3>
      <p>
        <code>ItemActions(c, content)</code>, <code>ItemHeader(c, content)</code> and <code>ItemFooter(c, content)</code>{" "}
        lay out trailing buttons, a header and a footer.
      </p>
      <h3>ItemSeparator</h3>
      <p>
        <code>ItemSeparator(c) ui.Element</code> draws the hairline between items or parts.
      </p>
    </DocsPage>
  )
}