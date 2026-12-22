import { CodeBlock } from "@/components/code-block"
import { ApiTable } from "@/components/component-page"
import { DocsPage, DocHeading, type TocItem } from "@/components/docs-page"
import { Example } from "@/components/example"
import demoSrc from "@catalog/collapsible/demos.go?raw"

const toc: TocItem[] = [
  ["installation", "Installation"],
  ["usage", "Usage"],
  ["composition", "Composition"],
  ["controlled-state", "Controlled State"],
  ["basic", "Basic"],
  ["settings-panel", "Settings Panel"],
  ["file-tree", "File Tree"],
  ["rtl", "RTL"],
  ["api-reference", "API Reference"],
]

function ChevronsUpDown() {
  return (
    <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
      <path d="m7 15 5 5 5-5" /><path d="m7 9 5-5 5 5" />
    </svg>
  )
}

function OrderPreview({ rtl = false }: { rtl?: boolean }) {
  const t = rtl
    ? { order: "الطلب #4189", status: "الحالة", shipped: "تم الشحن" }
    : { order: "Order #4189", status: "Status", shipped: "Shipped" }
  return (
    <div dir={rtl ? "rtl" : undefined} className="flex w-[350px] flex-col gap-2 text-sm">
      <div className="flex items-center justify-between gap-4 px-4">
        <h4 className="font-semibold">{t.order}</h4>
        <span className="flex size-8 items-center justify-center rounded-md text-muted-foreground hover:bg-muted">
          <ChevronsUpDown />
        </span>
      </div>
      <div className="flex items-center justify-between rounded-md border px-4 py-2">
        <span className="text-muted-foreground">{t.status}</span>
        <span className="font-medium">{t.shipped}</span>
      </div>
    </div>
  )
}

export function CollapsiblePage() {
  return (
    <DocsPage
      title="Collapsible"
      description="An interactive component which expands/collapses a panel."
      toc={toc}
      prev={{ title: "Code Block", to: "/docs/components/code-block" }}
      next={{ title: "Combobox", to: "/docs/components/combobox" }}
    >
      <Example
        id="demo"
        demo="collapsible/demo"
        source={demoSrc}
        height={320}
        align="start"
        preview={<OrderPreview />}
      />

      <DocHeading id="installation">Installation</DocHeading>
      <CodeBlock lang="bash" code="go get github.com/mingslife/shadcn-mygo" />

      <DocHeading id="usage">Usage</DocHeading>
      <CodeBlock lang="go" code={`import "github.com/mingslife/shadcn-mygo/components"`} />
      <CodeBlock
        lang="go"
        code={`open := ui.NewSignal(false)
p := components.CollapsibleNew(open)
components.StyleButton(p.Trigger(), "Can I use this in my project?",
    components.ButtonProps{Variant: components.ButtonGhost})
p.Content(func() {
    ui.Text("Yes. Free to use for personal and commercial projects.")
})`}
      />

      <DocHeading id="composition">Composition</DocHeading>
      <p>
        Use the following composition to build a <code>Collapsible</code>:
      </p>
      <CodeBlock
        lang="text"
        code={`components.CollapsibleNew(open)
├── p.Trigger()  (style with components.StyleButton, as render={<Button/>})
└── p.Content(fn) (the panel, growing and clipping with p.Progress())`}
      />

      <DocHeading id="controlled-state">Controlled State</DocHeading>
      <p>
        The collapsible binds to your <code>*ui.Signal[bool]</code> — the signal is the controlled
        state: the trigger flips it, and writing it opens or closes the panel.
      </p>
      <CodeBlock
        lang="go"
        code={`open := ui.NewSignal(false)
p := components.CollapsibleNew(open)
// Write to control the state from elsewhere.
open.Set(true)`}
      />

      <DocHeading id="basic">Basic</DocHeading>
      <Example
        id="basic-example"
        demo="collapsible/basic"
        source={demoSrc}
        height={280}
        align="start"
        preview={
          <div className="w-full max-w-sm rounded-xl border p-4">
            <div className="flex w-full items-center rounded-md px-2.5 py-1.5 text-sm font-medium hover:bg-muted">
              Product details
              <svg className="ml-auto" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round"><path d="m6 9 6 6 6-6" /></svg>
            </div>
          </div>
        }
      />

      <DocHeading id="settings-panel">Settings Panel</DocHeading>
      <p>Use a trigger button to reveal additional settings.</p>
      <Example
        id="settings-example"
        demo="collapsible/settings"
        source={demoSrc}
        height={320}
        preview={
          <div className="w-full max-w-xs rounded-xl border p-4 text-sm">
            <p className="font-medium">Radius</p>
            <p className="mb-3 text-muted-foreground">Set the corner radius of the element.</p>
            <div className="flex items-start gap-2">
              <div className="grid flex-1 grid-cols-2 gap-2">
                <span className="rounded-md border px-3 py-1.5">0</span>
                <span className="rounded-md border px-3 py-1.5">0</span>
              </div>
              <span className="flex size-8 items-center justify-center rounded-md border">
                <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round"><path d="M8 3H5a2 2 0 0 0-2 2v3" /><path d="M21 8V5a2 2 0 0 0-2-2h-3" /><path d="M3 16v3a2 2 0 0 0 2 2h3" /><path d="M16 21h3a2 2 0 0 0 2-2v-3" /></svg>
              </span>
            </div>
          </div>
        }
      />

      <DocHeading id="file-tree">File Tree</DocHeading>
      <p>
        Use nested collapsibles to build a file tree. In a conversation, this is the
        File Tree pattern.
      </p>
      <Example
        id="file-tree-example"
        demo="collapsible/file-tree"
        source={demoSrc}
        height={660}
        align="start"
        preview={
          <div className="w-64 rounded-xl border p-3 text-sm">
            <div className="mb-2 flex rounded-lg bg-muted p-1 text-xs">
              <span className="flex-1 rounded-md bg-background py-1 text-center font-medium shadow-sm">Explorer</span>
              <span className="flex-1 py-1 text-center text-muted-foreground">Outline</span>
            </div>
            <div className="flex flex-col gap-1">
              <span className="font-medium">▾ components</span>
              <span className="pl-5 font-medium">▾ ui</span>
              <span className="pl-10 text-muted-foreground">button.tsx</span>
              <span className="pl-10 text-muted-foreground">card.tsx</span>
              <span className="pl-5 text-muted-foreground">login-form.tsx</span>
              <span className="font-medium">▸ lib</span>
              <span className="font-medium">▸ hooks</span>
              <span className="text-muted-foreground">app.tsx</span>
              <span className="text-muted-foreground">package.json</span>
            </div>
          </div>
        }
      />

      <DocHeading id="rtl">RTL</DocHeading>
      <p>
        Wrap the collapsible in <code>components.DirectionProvider</code> with{" "}
        <code>components.DirectionRightToLeft</code>; the trigger leads from the right.
      </p>
      <Example
        id="rtl-example"
        demo="collapsible/rtl"
        source={demoSrc}
        height={320}
        align="start"
        preview={<OrderPreview rtl />}
      />

      <DocHeading id="api-reference">API Reference</DocHeading>
      <h3>CollapsibleNew</h3>
      <p>
        Creates the parts bound to your <code>*ui.Signal[bool]</code>; the trigger toggles it by
        click, Enter or Space.
      </p>
      <ApiTable
        rows={[
          ["open", "*ui.Signal[bool]", "—"],
          ["p.Trigger()", "ui.Element", "—"],
          ["p.Content(fn)", "ui.Element", "—"],
          ["p.Progress()", "float32", "0–1"],
        ]}
      />
      <h3>Collapsible</h3>
      <p>The simple disclosure: a label row with a turning chevron and the panel below.</p>
      <ApiTable
        rows={[
          ["open", "*ui.Signal[bool]", "—"],
          ["label", "string", "—"],
          ["content", "func()", "—"],
        ]}
      />
    </DocsPage>
  )
}
