import { CodeBlock } from "@/components/code-block"
import { ApiTable } from "@/components/component-page"
import { DocsPage, DocHeading, type TocItem } from "@/components/docs-page"
import { Example } from "@/components/example"
import demoSrc from "@catalog/separator/demo.go?raw"

const toc: TocItem[] = [
  ["installation", "Installation"],
  ["usage", "Usage"],
  ["vertical", "Vertical"],
  ["menu", "Menu"],
  ["list", "List"],
  ["rtl", "RTL"],
  ["api-reference", "API Reference"],
]

const HRule = () => <div className="h-px w-full shrink-0 bg-border" />
const VRule = () => <div className="h-full w-px shrink-0 bg-border" />

function Hero({ rtl = false }: { rtl?: boolean }) {
  return (
    <div dir={rtl ? "rtl" : undefined} className="flex w-full max-w-sm flex-col gap-4 text-sm">
      <div className="flex flex-col gap-1.5">
        <div className="font-medium leading-none">shadcn/ui</div>
        <div className="text-muted-foreground">
          {rtl ? "الأساس لنظام التصميم الخاص بك" : "The Foundation for your Design System"}
        </div>
      </div>
      <HRule />
      <div>
        {rtl
          ? "مجموعة من المكونات المصممة بشكل جميل يمكنك تخصيصها وتوسيعها والبناء عليها."
          : "A set of beautifully designed components that you can customize, extend, and build on."}
      </div>
    </div>
  )
}

function MenuColumn({ title, description }: { title: string; description: string }) {
  return (
    <div className="flex flex-col gap-1">
      <span className="font-medium">{title}</span>
      <span className="text-xs text-muted-foreground">{description}</span>
    </div>
  )
}

function ListRow({ term, value }: { term: string; value: string }) {
  return (
    <div className="flex items-center justify-between">
      <span>{term}</span>
      <span className="text-muted-foreground">{value}</span>
    </div>
  )
}

export function SeparatorPage() {
  return (
    <DocsPage
      title="Separator"
      description="Visually or semantically separates content."
      toc={toc}
      prev={{ title: "Select", to: "/docs/components/select" }}
      next={{ title: "Sheet", to: "/docs/components/sheet" }}
    >
      <Example id="demo" demo="separator/demo" source={demoSrc} preview={<Hero />} />

      <DocHeading id="installation">Installation</DocHeading>
      <CodeBlock lang="bash" code="go get github.com/mingslife/shadcn-mygo" />

      <DocHeading id="usage">Usage</DocHeading>
      <CodeBlock lang="go" code={`import "github.com/mingslife/shadcn-mygo/components"`} />
      <CodeBlock
        lang="go"
        code={`components.Separator(c, components.SeparatorHorizontal)
components.Separator(c, components.SeparatorVertical)`}
      />

      <DocHeading id="vertical">Vertical</DocHeading>
      <p>
        Use <code>SeparatorVertical</code> for a vertical separator.
      </p>
      <Example
        id="vertical-example"
        demo="separator/vertical"
        source={demoSrc}
        preview={
          <div className="flex h-5 items-center gap-4 text-sm">
            <div>Blog</div>
            <VRule />
            <div>Docs</div>
            <VRule />
            <div>Source</div>
          </div>
        }
      />

      <DocHeading id="menu">Menu</DocHeading>
      <p>Vertical separators between menu items with descriptions.</p>
      <Example
        id="menu-example"
        demo="separator/menu"
        source={demoSrc}
        preview={
          <div className="flex items-center gap-4 text-sm">
            <MenuColumn title="Settings" description="Manage preferences" />
            <VRule />
            <MenuColumn title="Account" description="Profile & security" />
            <VRule />
            <MenuColumn title="Help" description="Support & docs" />
          </div>
        }
      />

      <DocHeading id="list">List</DocHeading>
      <p>Horizontal separators between list items.</p>
      <Example
        id="list-example"
        demo="separator/list"
        source={demoSrc}
        preview={
          <div className="flex w-full max-w-sm flex-col gap-2 text-sm">
            <ListRow term="Item 1" value="Value 1" />
            <HRule />
            <ListRow term="Item 2" value="Value 2" />
            <HRule />
            <ListRow term="Item 3" value="Value 3" />
          </div>
        }
      />

      <DocHeading id="rtl">RTL</DocHeading>
      <p>
        Wrap the content in <code>DirectionProvider</code> with <code>DirectionRightToLeft</code> for RTL support.
      </p>
      <Example id="rtl-example" demo="separator/rtl" source={demoSrc} preview={<Hero rtl />} />

      <DocHeading id="api-reference">API Reference</DocHeading>
      <h3>Separator</h3>
      <p>
        <code>Separator(c, orientation) ui.Element</code> draws a 1px border-colored rule: horizontal fills the width,
        vertical stretches to the row's height.
      </p>
      <ApiTable rows={[["orientation", "Horizontal | Vertical", "Horizontal"]]} />
    </DocsPage>
  )
}