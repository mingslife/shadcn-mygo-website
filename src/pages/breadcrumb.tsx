import type * as React from "react"
import { ChevronDown, ChevronRight, Dot, MoreHorizontal } from "lucide-react"
import { CodeBlock } from "@/components/code-block"
import { ApiTable } from "@/components/component-page"
import { DocsPage, DocHeading, type TocItem } from "@/components/docs-page"
import { Example } from "@/components/example"
import { cn } from "@/lib/utils"
import demoSrc from "@catalog/breadcrumb/demos.go?raw"

const toc: TocItem[] = [
  ["installation", "Installation"],
  ["usage", "Usage"],
  ["composition", "Composition"],
  ["basic", "Basic"],
  ["custom-separator", "Custom separator"],
  ["dropdown", "Dropdown"],
  ["collapsed", "Collapsed"],
  ["link-component", "Link component"],
  ["rtl", "RTL"],
  ["api-reference", "API Reference"],
]

function Sep({ dot, rtl }: { dot?: boolean; rtl?: boolean }) {
  if (dot) return <Dot className="size-3.5" />
  return <ChevronRight className={cn("size-3.5", rtl && "-scale-x-100")} />
}

function L({ children, href }: { children: React.ReactNode; href?: string }) {
  const cls = "cursor-pointer transition-colors hover:text-foreground"
  if (href) {
    return (
      <a href={href} className={cls}>
        {children}
      </a>
    )
  }
  return <span className={cls}>{children}</span>
}

function P({ children }: { children: React.ReactNode }) {
  return <span className="font-normal text-foreground">{children}</span>
}

function Ellipsis() {
  return (
    <span className="flex size-5 items-center justify-center">
      <MoreHorizontal className="size-4" />
    </span>
  )
}

function Trail({
  children,
  rtl,
  className,
}: {
  children: React.ReactNode
  rtl?: boolean
  className?: string
}) {
  return (
    <nav aria-label="breadcrumb" dir={rtl ? "rtl" : undefined} className={className}>
      <ol className="flex flex-wrap items-center gap-1.5 text-sm text-muted-foreground">{children}</ol>
    </nav>
  )
}

function Item({ children }: { children: React.ReactNode }) {
  return <li className="inline-flex items-center gap-1">{children}</li>
}

export function BreadcrumbPage() {
  return (
    <DocsPage
      title="Breadcrumb"
      description="Displays the path to the current resource using a hierarchy of links."
      toc={toc}
      prev={{ title: "Badge", to: "/docs/components/badge" }}
      next={{ title: "Bubble", to: "/docs/components/bubble" }}
    >
      <Example
        id="demo"
        demo="breadcrumb/demo"
        source={demoSrc}
        height={220}
        preview={
          <Trail>
            <Item>
              <L>Home</L>
            </Item>
            <Sep />
            <Item>
              <span className="flex size-7 cursor-pointer items-center justify-center rounded-lg hover:bg-muted">
                <MoreHorizontal className="size-4" />
              </span>
            </Item>
            <Sep />
            <Item>
              <L>Components</L>
            </Item>
            <Sep />
            <Item>
              <P>Breadcrumb</P>
            </Item>
          </Trail>
        }
      />

      <DocHeading id="installation">Installation</DocHeading>
      <CodeBlock lang="bash" code="go get github.com/mingslife/shadcn-mygo" />

      <DocHeading id="usage">Usage</DocHeading>
      <CodeBlock
        lang="go"
        code={`import "github.com/mingslife/shadcn-mygo/components"

components.Breadcrumb(c, components.BreadcrumbProps{Items: []components.BreadcrumbItem{
	{Label: "Home", Link: true},
	{Label: "Components", Link: true},
	{Label: "Breadcrumb"},
}}) // reports the step clicked, or -1`}
      />

      <DocHeading id="composition">Composition</DocHeading>
      <p>Use the following composition to build a Breadcrumb:</p>
      <CodeBlock
        lang="text"
        code={`Breadcrumb
└── Items
    ├── Item (Link)
    ├── Separator
    ├── Item (Link)
    ├── Separator
    └── Item (page)`}
      />

      <DocHeading id="basic">Basic</DocHeading>
      <p>A basic breadcrumb with a home link and a components link.</p>
      <Example
        id="basic-example"
        demo="breadcrumb/basic"
        source={demoSrc}
        height={140}
        preview={
          <Trail>
            <Item>
              <L>Home</L>
            </Item>
            <Sep />
            <Item>
              <L>Components</L>
            </Item>
            <Sep />
            <Item>
              <P>Breadcrumb</P>
            </Item>
          </Trail>
        }
      />

      <DocHeading id="custom-separator">Custom separator</DocHeading>
      <p>
        Set <code>Separator</code> to a custom SVG in place of the chevron, as custom children of{" "}
        <code>BreadcrumbSeparator</code>.
      </p>
      <Example
        id="separator-example"
        demo="breadcrumb/separator"
        source={demoSrc}
        height={140}
        preview={
          <Trail>
            <Item>
              <L>Home</L>
            </Item>
            <Sep dot />
            <Item>
              <L>Components</L>
            </Item>
            <Sep dot />
            <Item>
              <P>Breadcrumb</P>
            </Item>
          </Trail>
        }
      />

      <DocHeading id="dropdown">Dropdown</DocHeading>
      <p>
        Compose an item's <code>Content</code> with a <code>DropdownMenu</code> to create a dropdown
        in the breadcrumb.
      </p>
      <Example
        id="dropdown-example"
        demo="breadcrumb/dropdown"
        source={demoSrc}
        height={220}
        preview={
          <Trail>
            <Item>
              <L>Home</L>
            </Item>
            <Sep dot />
            <Item>
              <span className="flex cursor-pointer items-center gap-1 transition-colors hover:text-foreground">
                Components
                <ChevronDown className="size-3.5" />
              </span>
            </Item>
            <Sep dot />
            <Item>
              <P>Breadcrumb</P>
            </Item>
          </Trail>
        }
      />

      <DocHeading id="collapsed">Collapsed</DocHeading>
      <p>
        Set <code>Ellipsis: true</code> on an item to show a collapsed state when the breadcrumb is
        too long, as <code>BreadcrumbEllipsis</code>.
      </p>
      <Example
        id="collapsed-example"
        demo="breadcrumb/collapsed"
        source={demoSrc}
        height={140}
        preview={
          <Trail>
            <Item>
              <L>Home</L>
            </Item>
            <Sep />
            <Item>
              <Ellipsis />
            </Item>
            <Sep />
            <Item>
              <L>Components</L>
            </Item>
            <Sep />
            <Item>
              <P>Breadcrumb</P>
            </Item>
          </Trail>
        }
      />

      <DocHeading id="link-component">Link component</DocHeading>
      <p>
        Set <code>Href</code> on an item to open a url from your routing library, as the{" "}
        <code>render</code> prop on <code>BreadcrumbLink</code>.
      </p>
      <Example
        id="link-example"
        demo="breadcrumb/link"
        source={demoSrc}
        height={140}
        preview={
          <Trail>
            <Item>
              <L href="#link-component">Home</L>
            </Item>
            <Sep />
            <Item>
              <L href="#link-component">Components</L>
            </Item>
            <Sep />
            <Item>
              <P>Breadcrumb</P>
            </Item>
          </Trail>
        }
      />

      <DocHeading id="rtl">RTL</DocHeading>
      <p>
        To enable RTL support, see the <a href="/docs/components/direction">direction guide</a>. The
        chevron separator mirrors itself in RTL.
      </p>
      <Example
        id="rtl-example"
        demo="breadcrumb/rtl"
        source={demoSrc}
        height={220}
        preview={
          <Trail rtl>
            <Item>
              <L>الرئيسية</L>
            </Item>
            <Sep dot />
            <Item>
              <span className="flex cursor-pointer items-center gap-1 transition-colors hover:text-foreground">
                المكونات
                <ChevronDown className="size-3.5" />
              </span>
            </Item>
            <Sep dot />
            <Item>
              <P>مسار التنقل</P>
            </Item>
          </Trail>
        }
      />

      <DocHeading id="api-reference">API Reference</DocHeading>
      <h3>Breadcrumb</h3>
      <p>
        Draws the trail and reports the step clicked, or -1. The last step is the page, drawn as
        text even when its Link is set.
      </p>
      <ApiTable
        rows={[
          ["Items", "[]Item", "—"],
          ["Separator", "*ui.SVG", "chevron (mirrored in RTL)"],
        ]}
      />
      <h3>Item</h3>
      <ApiTable
        rows={[
          ["Label", "string", "—"],
          ["Link", "bool", "false"],
          ["Ellipsis", "bool", "false"],
          ["Href", "string", '""'],
          ["Content", "func()", "nil"],
        ]}
      />
    </DocsPage>
  )
}