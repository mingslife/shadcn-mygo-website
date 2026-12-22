import { CodeBlock } from "@/components/code-block"
import { ApiTable } from "@/components/component-page"
import { DocsPage, DocHeading, type TocItem } from "@/components/docs-page"
import { Example } from "@/components/example"
import demoSrc from "@catalog/navigationmenu/demos.go?raw"
import rtlSrc from "@catalog/navigationmenu/rtl.go?raw"

const toc: TocItem[] = [
  ["installation", "Installation"],
  ["usage", "Usage"],
  ["composition", "Composition"],
  ["link-component", "Link Component"],
  ["rtl", "RTL"],
  ["api-reference", "API Reference"],
]

function MenuPreview({ rtl = false }: { rtl?: boolean }) {
  const labels = rtl
    ? ["البدء", "المكونات", "مع أيقونة", "الوثائق"]
    : ["Getting started", "Components", "With Icon", "Docs"]
  return (
    <div dir={rtl ? "rtl" : "ltr"} className="flex items-center gap-1 text-sm">
      {labels.map((label, index) => (
        <span key={label} className="flex items-center gap-1 rounded-lg px-2.5 py-1.5 font-medium">
          {label}
          {index < 3 && <svg viewBox="0 0 24 24" className="size-3" fill="none" stroke="currentColor" strokeWidth="2"><path d="m6 9 6 6 6-6" /></svg>}
        </span>
      ))}
    </div>
  )
}

export function NavigationMenuPage() {
  return (
    <DocsPage
      title="Navigation Menu"
      description="A collection of links for navigating websites."
      toc={toc}
      prev={{ title: "Message Scroller", to: "/docs/components/message-scroller" }}
      next={{ title: "Pagination", to: "/docs/components/pagination" }}
    >
      <Example id="demo" demo="navigation-menu/demo" source={demoSrc} height={384} scroll preview={<MenuPreview />} />

      <DocHeading id="installation">Installation</DocHeading>
      <CodeBlock lang="bash" code="go get github.com/mingslife/shadcn-mygo" />

      <DocHeading id="usage">Usage</DocHeading>
      <CodeBlock lang="go" code={`import "github.com/mingslife/shadcn-mygo/components"

open := ui.NewSignal(false)

components.NavigationMenu([]components.NavigationMenuItem{
    {Label: "Getting started", Open: open, Panel: func() {
        components.NavigationMenuLink(nil, "Introduction", "Learn more.")
    }},
    {Label: "Docs", OnClick: func() { /* navigate */ }},
})`} />

      <DocHeading id="composition">Composition</DocHeading>
      <p>Use menu items with a panel for grouped links, or without one for a direct link:</p>
      <CodeBlock lang="text" code={`NavigationMenu
├── NavigationMenuItem (with Panel and Open)
│   └── Panel
│       ├── NavigationMenuLink
│       └── NavigationMenuLink
└── NavigationMenuItem (direct link)`} />

      <DocHeading id="link-component">Link Component</DocHeading>
      <p>
        A direct menu item runs its <code>OnClick</code> callback when clicked. A panel link reports
        its click; handle navigation using your application&apos;s router.
      </p>
      <CodeBlock lang="go" code={`components.NavigationMenu([]components.NavigationMenuItem{
    {Label: "Docs", OnClick: func() {
        // Navigate to the documentation.
    }},
})`} />

      <DocHeading id="rtl">RTL</DocHeading>
      <p>Wrap the menu in <code>DirectionProvider</code> for right-to-left layouts.</p>
      <Example id="rtl-example" demo="navigation-menu/rtl" source={rtlSrc} height={384} scroll preview={<MenuPreview rtl />} />

      <DocHeading id="api-reference">API Reference</DocHeading>
      <h3>NavigationMenuItem</h3>
      <ApiTable rows={[
        ["Label", "string", '""'],
        ["Open", "*ui.Signal[bool]", "nil"],
        ["Panel", "func()", "nil"],
        ["Active", "bool", "false"],
        ["OnClick", "func()", "nil"],
      ]} />
      <h3>NavigationMenuLink</h3>
      <ApiTable rows={[
        ["icon", "*ui.SVG", "nil"],
        ["title, description", "string", "—"],
      ]} />
      <h3>NavigationMenuColumn</h3>
      <ApiTable rows={[
        ["title", "string", "—"],
        ["content", "func()", "—"],
      ]} />
    </DocsPage>
  )
}
