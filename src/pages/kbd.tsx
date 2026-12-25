import { CodeBlock } from "@/components/code-block"
import { ApiTable } from "@/components/component-page"
import { DocsPage, DocHeading, type TocItem } from "@/components/docs-page"
import { Example } from "@/components/example"
import { Search } from "lucide-react"
import demoSrc from "@catalog/kbd/demos.go?raw"

const toc: TocItem[] = [
  ["installation", "Installation"],
  ["usage", "Usage"],
  ["composition", "Composition"],
  ["group", "Group"],
  ["button", "Button"],
  ["tooltip", "Tooltip"],
  ["input-group", "Input Group"],
  ["rtl", "RTL"],
  ["api-reference", "API Reference"],
]

function Cap({ children, tooltip = false }: { children: React.ReactNode; tooltip?: boolean }) {
  const cls = tooltip
    ? "bg-background/20 text-background dark:bg-background/10"
    : "bg-muted text-muted-foreground"
  return (
    <kbd className={`inline-flex h-5 min-w-5 items-center justify-center gap-1 rounded-sm px-1 font-sans text-xs font-medium ${cls}`}>
      {children}
    </kbd>
  )
}

function Modifiers() {
  return (
    <span className="flex items-center gap-1">
      {["⌘", "⇧", "⌥", "⌃"].map((k) => (
        <Cap key={k}>{k}</Cap>
      ))}
    </span>
  )
}

function CtrlB() {
  return (
    <span className="flex items-center gap-1">
      <Cap>Ctrl</Cap>
      <span>+</span>
      <Cap>B</Cap>
    </span>
  )
}

export function KbdPage() {
  return (
    <DocsPage
      title="Kbd"
      description="Used to display textual user input from keyboard."
      toc={toc}
      prev={{ title: "Item", to: "/docs/components/item" }}
      next={{ title: "Label", to: "/docs/components/label" }}
    >
      <Example
        id="demo"
        demo="kbd/demo"
        source={demoSrc}
        height={160}
        preview={
          <div className="flex flex-col items-center gap-4">
            <Modifiers />
            <CtrlB />
          </div>
        }
      />

      <DocHeading id="installation">Installation</DocHeading>
      <CodeBlock lang="bash" code="go get github.com/mingslife/shadcn-mygo" />

      <DocHeading id="usage">Usage</DocHeading>
      <CodeBlock lang="go" code={`import "github.com/mingslife/shadcn-mygo/components"`} />
      <CodeBlock lang="go" code={`components.Kbd("Ctrl")`} />

      <DocHeading id="composition">Composition</DocHeading>
      <p>
        Use the following composition to build <code>Kbd</code> and <code>KbdGroup</code>:
      </p>
      <CodeBlock
        lang="text"
        code={`components.Kbd
components.KbdGroup
├── components.Kbd
└── components.Kbd`}
      />

      <DocHeading id="group">Group</DocHeading>
      <p>
        Use <code>KbdGroup</code> to group keyboard keys together.
      </p>
      <Example
        id="group-example"
        demo="kbd/group"
        source={demoSrc}
        height={140}
        preview={
          <p className="flex flex-wrap items-center justify-center gap-1.5 text-sm text-muted-foreground">
            Use
            <span className="flex items-center gap-1">
              <Cap>Ctrl + B</Cap>
              <Cap>Ctrl + K</Cap>
            </span>
            to open the command palette
          </p>
        }
      />

      <DocHeading id="button">Button</DocHeading>
      <p>
        Use <code>Kbd</code> inside a <code>Button</code> to display a keyboard key inside a button.
      </p>
      <Example
        id="button-example"
        demo="kbd/button"
        source={demoSrc}
        height={140}
        preview={
          <button className="inline-flex h-8 items-center gap-1.5 rounded-lg border border-input px-2.5 pe-2 text-sm font-medium">
            Accept <span className="translate-x-0.5"><Cap>⏎</Cap></span>
          </button>
        }
      />

      <DocHeading id="tooltip">Tooltip</DocHeading>
      <p>
        Use <code>Kbd</code> inside a <code>Tooltip</code> to display a tooltip with a keyboard key.
      </p>
      <Example
        id="tooltip-example"
        demo="kbd/tooltip"
        source={demoSrc}
        height={180}
        scroll
        preview={
          <div className="flex">
            <button className="h-8 rounded-s-lg border border-input px-2.5 text-sm font-medium">Save</button>
            <button className="h-8 rounded-e-lg border border-s-0 border-input px-2.5 text-sm font-medium">Print</button>
          </div>
        }
      />

      <DocHeading id="input-group">Input Group</DocHeading>
      <p>
        Use <code>Kbd</code> inside an <code>InputGroupAddon</code> to display a keyboard key inside an input group.
      </p>
      <Example
        id="input-group-example"
        demo="kbd/input-group"
        source={demoSrc}
        height={150}
        preview={
          <div className="flex h-8 w-full max-w-xs items-center rounded-lg border border-input text-sm">
            <Search className="ms-2.5 size-4 shrink-0 text-muted-foreground" />
            <input placeholder="Search..." className="min-w-0 grow bg-transparent px-1.5 outline-none placeholder:text-muted-foreground" />
            <span className="flex items-center gap-1 pe-2.5">
              <Cap>⌘</Cap>
              <Cap>K</Cap>
            </span>
          </div>
        }
      />

      <DocHeading id="rtl">RTL</DocHeading>
      <p>
        Wrap the keys in <code>DirectionProvider</code> with <code>DirectionRightToLeft</code> for RTL support.
      </p>
      <Example
        id="rtl-example"
        demo="kbd/rtl"
        source={demoSrc}
        height={160}
        preview={
          <div dir="rtl" className="flex flex-col items-center gap-4">
            <Modifiers />
            <CtrlB />
          </div>
        }
      />

      <DocHeading id="api-reference">API Reference</DocHeading>
      <h3>Kbd</h3>
      <p>
        <code>Kbd(label string) ui.Element</code> draws a key cap. <code>KbdWith(label, KbdProps)</code> adds{" "}
        <code>InTooltip</code> to dress the cap for a tooltip's surface.
      </p>
      <ApiTable
        rows={[
          ["label", "string", "—"],
          ["InTooltip", "bool", "false"],
        ]}
      />
      <h3>KbdGroup</h3>
      <p>
        <code>KbdGroup(content func()) ui.Element</code> groups key caps on a row with 4 between them; build{" "}
        <code>Kbd</code> and any separators inside <code>content</code>.
      </p>
    </DocsPage>
  )
}