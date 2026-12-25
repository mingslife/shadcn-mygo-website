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
        code={`components.Item(components.ItemProps{}, func() {
    components.ItemMediaWith(components.ItemMediaProps{Variant: components.ItemMediaIcon}, func() {
        ui.Icon(icon).Style(s.FontSize(16))
    })
    components.ItemContent(func() {
        components.ItemTitle("Title")
        components.ItemDescription("Description")
    })
    components.ItemActions(func() {
        components.Button("Action", components.ButtonProps{})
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
        height={384}
        scroll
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
        height={384}
        scroll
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
      />

      <DocHeading id="group">Group</DocHeading>
      <p>
        Use <code>ItemGroup</code> to group related items together.
      </p>
      <Example
        id="group-example"
        demo="item/group"
        source={demoSrc}
        height={384}
        scroll
      />

      <DocHeading id="header">Header</DocHeading>
      <p>
        Use <code>ItemHeader</code> to add a header above the item content.
      </p>
      <Example
        id="header-example"
        demo="item/header"
        source={demoSrc}
        height={384}
        scroll
      />

      <DocHeading id="link">Link</DocHeading>
      <p>
        Set <code>Href</code> to make the item clickable, with a pointer cursor and muted hover state.
        The host opens the URL. In WASM, MyGo requests a new tab with <code>noopener</code>, but not{" "}
        <code>noreferrer</code>. Native platforms defer to the system browser and do not guarantee a new tab.
      </p>
      <Example
        id="link-example"
        demo="item/link"
        source={demoSrc}
        height={240}
      />
      <CodeBlock
        lang="go"
        code={`components.Item(components.ItemProps{Href: "/dashboard"}, func() {
    components.ItemMediaWith(components.ItemMediaProps{Variant: components.ItemMediaIcon}, func() {
        ui.Icon(homeIcon).Style(s.FontSize(16))
    })
    components.ItemContent(func() {
        components.ItemTitle("Dashboard")
        components.ItemDescription("Overview of your account and activity.")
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
      />

      <DocHeading id="api-reference">API Reference</DocHeading>
      <h3>Item</h3>
      <p>
        <code>Item(p ItemProps, content func()) ui.Element</code> draws the box; build the parts inside{" "}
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
        <code>ItemGroup(size ItemSize, content func()) ui.Element</code> stacks related items; the gap tightens
        around smaller items.
      </p>
      <h3>ItemMedia / ItemMediaWith</h3>
      <p>
        <code>ItemMedia(content)</code> is a bare media container. <code>ItemMediaWith(ItemMediaProps, content)</code>{" "}
        adds a variant: <code>ItemMediaIcon</code> frames a glyph, <code>ItemMediaImage</code> clips a picture to a
        rounded square that follows the item's size.
      </p>
      <ApiTable rows={[["Variant", "ItemMediaDefault | ItemMediaIcon | ItemMediaImage", "ItemMediaDefault"]]} />
      <h3>ItemContent / ItemTitle / ItemDescription</h3>
      <p>
        <code>ItemContent(content)</code> wraps the text; <code>ItemTitle(text)</code> and{" "}
        <code>ItemDescription(text)</code> draw the heading and the muted line.
      </p>
      <h3>ItemActions / ItemHeader / ItemFooter</h3>
      <p>
        <code>ItemActions(content)</code>, <code>ItemHeader(content)</code> and <code>ItemFooter(content)</code>{" "}
        lay out trailing buttons, a header and a footer.
      </p>
      <h3>ItemSeparator</h3>
      <p>
        <code>ItemSeparator() ui.Element</code> draws the hairline between items or parts.
      </p>
    </DocsPage>
  )
}