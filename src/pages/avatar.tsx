import { CodeBlock } from "@/components/code-block"
import { ApiTable } from "@/components/component-page"
import { DocsPage, DocHeading, type TocItem } from "@/components/docs-page"
import { Example } from "@/components/example"
import demoSrc from "@catalog/avatar/demos.go?raw"

const toc: TocItem[] = [
  ["installation", "Installation"],
  ["usage", "Usage"],
  ["composition", "Composition"],
  ["basic", "Basic"],
  ["badge", "Badge"],
  ["badge-with-icon", "Badge with Icon"],
  ["avatar-group", "Avatar Group"],
  ["avatar-group-count", "Avatar Group Count"],
  ["avatar-group-with-icon", "Avatar Group with Icon"],
  ["sizes", "Sizes"],
  ["dropdown", "Dropdown"],
  ["rtl", "RTL"],
  ["api-reference", "API Reference"],
]

export function AvatarPage() {
  return (
    <DocsPage
      title="Avatar"
      description="An image element with a fallback for representing the user."
      toc={toc}
      prev={{ title: "Attachment", to: "/docs/components/attachment" }}
      next={{ title: "Badge", to: "/docs/components/badge" }}
    >
      <Example
        id="demo"
        demo="avatar/demo"
        source={demoSrc}
      />

      <DocHeading id="installation">Installation</DocHeading>
      <CodeBlock lang="bash" code="go get github.com/mingslife/shadcn-mygo" />

      <DocHeading id="usage">Usage</DocHeading>
      <CodeBlock
        lang="go"
        code={`import "github.com/mingslife/shadcn-mygo/components"

components.Avatar(components.AvatarProps{Image: bitmap, Fallback: "CN"})`}
      />

      <DocHeading id="composition">Composition</DocHeading>
      <p>Use the following composition to build an Avatar:</p>
      <CodeBlock
        lang="text"
        code={`Avatar
├── Image
├── Fallback
└── Badge`}
      />
      <p>Use the following composition to build an AvatarGroup:</p>
      <CodeBlock
        lang="text"
        code={`AvatarGroup
├── Avatar (Ring: true)
│   ├── Image
│   ├── Fallback
│   └── Badge
├── Avatar (Ring: true)
│   ├── Image
│   ├── Fallback
│   └── Badge
└── AvatarGroupCount`}
      />

      <DocHeading id="basic">Basic</DocHeading>
      <p>A basic avatar component with an image and a fallback.</p>
      <Example
        id="basic-example"
        demo="avatar/basic"
        source={demoSrc}
      />

      <DocHeading id="badge">Badge</DocHeading>
      <p>
        Set <code>Badge: true</code> to add a badge to the avatar, as <code>AvatarBadge</code>. The
        badge is positioned at the bottom right of the avatar.
      </p>
      <Example
        id="badge-example"
        demo="avatar/badge"
        source={demoSrc}
      />
      <p>
        Use <code>BadgeColor</code> to add custom styles to the badge such as custom colors, sizes,
        etc.
      </p>
      <CodeBlock
        lang="go"
        code={`components.Avatar(components.AvatarProps{
	Image: bitmap, Fallback: "CN",
	Badge: true, BadgeColor: s.RGB(22, 163, 74), // green-600, green-800 in dark
})`}
      />

      <DocHeading id="badge-with-icon">Badge with Icon</DocHeading>
      <p>
        You can also use an icon inside the badge via <code>BadgeIcon</code>.
      </p>
      <Example
        id="badge-icon-example"
        demo="avatar/badge-icon"
        source={demoSrc}
      />

      <DocHeading id="avatar-group">Avatar Group</DocHeading>
      <p>
        Use <code>components.AvatarGroup</code> to add a group of avatars. Give the members{" "}
        <code>Ring: true</code> for the background ring the group draws around them.
      </p>
      <Example
        id="group-example"
        demo="avatar/group"
        source={demoSrc}
      />

      <DocHeading id="avatar-group-count">Avatar Group Count</DocHeading>
      <p>
        Use <code>components.AvatarGroupCount</code> to add a count to the group.
      </p>
      <Example
        id="group-count-example"
        demo="avatar/group-count"
        source={demoSrc}
      />

      <DocHeading id="avatar-group-with-icon">Avatar Group with Icon</DocHeading>
      <p>
        You can also use an icon inside <code>AvatarGroupCount</code> via <code>Icon</code>.
      </p>
      <Example
        id="group-count-icon-example"
        demo="avatar/group-count-icon"
        source={demoSrc}
      />

      <DocHeading id="sizes">Sizes</DocHeading>
      <p>
        Use the <code>Size</code> prop to change the size of the avatar.
      </p>
      <Example
        id="sizes-example"
        demo="avatar/sizes"
        source={demoSrc}
      />

      <DocHeading id="dropdown">Dropdown</DocHeading>
      <p>You can use the Avatar component as a trigger for a dropdown menu.</p>
      <Example
        id="dropdown-example"
        demo="avatar/dropdown"
        source={demoSrc}
      />

      <DocHeading id="rtl">RTL</DocHeading>
      <p>
        To enable RTL support, see the <a href="/docs/components/direction">direction guide</a>.
      </p>
      <Example
        id="rtl-example"
        demo="avatar/rtl"
        source={demoSrc}
        height={288}
      />

      <DocHeading id="api-reference">API Reference</DocHeading>
      <h3>Avatar</h3>
      <p>The root circle wrapping the image, fallback and badge.</p>
      <ApiTable
        rows={[
          ["Size", "Default | Small | Large", "Default (32)"],
          ["Image", "ui.ImageSource", "nil"],
          ["Fallback", "string", '""'],
          ["Badge", "bool", "false"],
          ["BadgeIcon", "*ui.SVG", "nil"],
          ["BadgeColor", "s.Color", "primary"],
          ["Ring", "bool", "false"],
        ]}
      />
      <h3>AvatarGroup</h3>
      <p>Overlaps its members by 8 DIP; give the members Ring: true.</p>
      <ApiTable rows={[["content", "func()", "—"]]} />
      <h3>AvatarGroupCount</h3>
      <p>The trailing count circle of a group, ringed like its members.</p>
      <ApiTable
        rows={[
          ["Text", "string", '""'],
          ["Icon", "*ui.SVG", "nil"],
          ["Size", "Default | Small | Large", "Default (32)"],
        ]}
      />
    </DocsPage>
  )
}