import type * as React from "react"
import { Plus } from "lucide-react"
import { CodeBlock } from "@/components/code-block"
import { ApiTable } from "@/components/component-page"
import { DocsPage, DocHeading, type TocItem } from "@/components/docs-page"
import { Example } from "@/components/example"
import { cn } from "@/lib/utils"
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

const gh = (user: string) => `https://github.com/${user}.png?size=80`

type AvSize = "sm" | "default" | "lg"

function Av({
  size = "default",
  src,
  fallback,
  badge,
  badgeIcon,
  ring,
  gray,
}: {
  size?: AvSize
  src?: string
  fallback?: string
  badge?: "green" | "primary"
  badgeIcon?: boolean
  ring?: boolean
  gray?: boolean
}) {
  return (
    <span
      className={cn(
        "relative flex shrink-0 items-center justify-center rounded-full bg-muted",
        size === "sm" ? "size-6" : size === "lg" ? "size-10" : "size-8",
        ring && "ring-2 ring-background"
      )}
    >
      {src ? (
        <img src={src} alt="" className={cn("size-full rounded-full object-cover", gray && "grayscale")} />
      ) : (
        <span className={cn("text-muted-foreground", size === "sm" ? "text-xs" : "text-sm")}>{fallback}</span>
      )}
      <span className="pointer-events-none absolute inset-0 rounded-full border border-border mix-blend-darken dark:mix-blend-lighten" />
      {badge && (
        <span
          className={cn(
            "absolute right-0 bottom-0 z-10 flex items-center justify-center rounded-full ring-2 ring-background",
            size === "sm" ? "size-2" : size === "lg" ? "size-3" : "size-2.5",
            badge === "green" ? "bg-green-600 dark:bg-green-800" : "bg-primary text-primary-foreground"
          )}
        >
          {badgeIcon && size !== "sm" && <Plus className="size-2" />}
        </span>
      )}
    </span>
  )
}

function AvGroup({ children }: { children: React.ReactNode }) {
  return <div className="flex -space-x-2">{children}</div>
}

function AvCount({ size = "default", icon }: { size?: AvSize; icon?: boolean }) {
  return (
    <span
      className={cn(
        "flex shrink-0 items-center justify-center rounded-full bg-muted text-sm text-muted-foreground ring-2 ring-background",
        size === "sm" ? "size-6" : size === "lg" ? "size-10" : "size-8"
      )}
    >
      {icon ? <Plus className={size === "sm" ? "size-3" : size === "lg" ? "size-5" : "size-4"} /> : "+3"}
    </span>
  )
}

function Trio() {
  return (
    <>
      <Av src={gh("shadcn")} fallback="CN" ring gray />
      <Av src={gh("maxleiter")} fallback="LR" ring gray />
      <Av src={gh("evilrabbit")} fallback="ER" ring gray />
    </>
  )
}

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
        preview={
          <div className="flex flex-row flex-wrap items-center gap-6 md:gap-12">
            <Av src={gh("shadcn")} fallback="CN" gray />
            <Av src={gh("evilrabbit")} fallback="ER" badge="green" />
            <AvGroup>
              <Trio />
              <AvCount />
            </AvGroup>
          </div>
        }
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
        preview={<Av src={gh("shadcn")} fallback="CN" gray />}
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
        preview={<Av src={gh("shadcn")} fallback="CN" badge="green" />}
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
        preview={<Av src={gh("pranathip")} fallback="PP" badge="primary" badgeIcon gray />}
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
        preview={
          <AvGroup>
            <Trio />
          </AvGroup>
        }
      />

      <DocHeading id="avatar-group-count">Avatar Group Count</DocHeading>
      <p>
        Use <code>components.AvatarGroupCount</code> to add a count to the group.
      </p>
      <Example
        id="group-count-example"
        demo="avatar/group-count"
        source={demoSrc}
        preview={
          <AvGroup>
            <Trio />
            <AvCount />
          </AvGroup>
        }
      />

      <DocHeading id="avatar-group-with-icon">Avatar Group with Icon</DocHeading>
      <p>
        You can also use an icon inside <code>AvatarGroupCount</code> via <code>Icon</code>.
      </p>
      <Example
        id="group-count-icon-example"
        demo="avatar/group-count-icon"
        source={demoSrc}
        preview={
          <AvGroup>
            <Trio />
            <AvCount icon />
          </AvGroup>
        }
      />

      <DocHeading id="sizes">Sizes</DocHeading>
      <p>
        Use the <code>Size</code> prop to change the size of the avatar.
      </p>
      <Example
        id="sizes-example"
        demo="avatar/sizes"
        source={demoSrc}
        preview={
          <div className="flex flex-wrap items-center gap-2">
            <Av size="sm" src={gh("shadcn")} fallback="CN" gray />
            <Av src={gh("shadcn")} fallback="CN" gray />
            <Av size="lg" src={gh("shadcn")} fallback="CN" gray />
          </div>
        }
      />

      <DocHeading id="dropdown">Dropdown</DocHeading>
      <p>You can use the Avatar component as a trigger for a dropdown menu.</p>
      <Example
        id="dropdown-example"
        demo="avatar/dropdown"
        source={demoSrc}
        preview={<Av src={gh("shadcn")} fallback="CN" />}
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
        preview={
          <div dir="rtl" className="flex flex-row flex-wrap items-center gap-6 md:gap-12">
            <Av src={gh("shadcn")} fallback="CN" gray />
            <Av src={gh("evilrabbit")} fallback="ER" badge="green" />
            <AvGroup>
              <Trio />
              <AvCount />
            </AvGroup>
          </div>
        }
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