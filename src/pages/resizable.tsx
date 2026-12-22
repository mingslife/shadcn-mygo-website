import { CodeBlock } from "@/components/code-block"
import { ApiTable } from "@/components/component-page"
import { DocsPage, DocHeading, type TocItem } from "@/components/docs-page"
import { Example } from "@/components/example"
import demoSrc from "@catalog/resizable/demos.go?raw"

const toc: TocItem[] = [
  ["about", "About"],
  ["installation", "Installation"],
  ["usage", "Usage"],
  ["composition", "Composition"],
  ["vertical", "Vertical"],
  ["handle", "Handle"],
  ["rtl", "RTL"],
  ["api-reference", "API Reference"],
]

function Grip({ horizontal = false }: { horizontal?: boolean }) {
  return <span className={`absolute left-1/2 top-1/2 z-10 -translate-x-1/2 -translate-y-1/2 rounded-lg bg-border ${horizontal ? "h-1 w-6" : "h-6 w-1"}`} />
}

function GroupPreview({ kind = "demo" }: { kind?: "demo" | "vertical" | "handle" | "rtl" }) {
  const rtl = kind === "rtl"
  const label = rtl ? ["واحد", "اثنان", "ثلاثة"] : ["One", "Two", "Three"]
  const pane = "flex items-center justify-center text-sm font-semibold"
  if (kind === "vertical") {
    return <div className="flex h-[200px] w-full max-w-96 flex-col overflow-hidden rounded-lg border"><div className={`${pane} h-1/4`}>Header</div><div className="h-px bg-border" /><div className={`${pane} flex-1`}>Content</div></div>
  }
  if (kind === "handle") {
    return <div className="flex h-[200px] w-full max-w-96 overflow-hidden rounded-lg border"><div className={`${pane} w-1/4`}>Sidebar</div><div className="relative w-px bg-border"><Grip /></div><div className={`${pane} flex-1`}>Content</div></div>
  }
  return (
    <div dir={rtl ? "rtl" : "ltr"} className="flex h-[200px] w-full max-w-96 overflow-hidden rounded-lg border">
      <div className={`${pane} w-1/2`}>{label[0]}</div>
      <div className="relative w-px bg-border"><Grip /></div>
      <div className="flex flex-1 flex-col">
        <div className={`${pane} h-1/4`}>{label[1]}</div>
        <div className="relative h-px bg-border"><Grip horizontal /></div>
        <div className={`${pane} flex-1`}>{label[2]}</div>
      </div>
    </div>
  )
}

export function ResizablePage() {
  return (
    <DocsPage
      title="Resizable"
      description="Accessible resizable panel groups and layouts with keyboard support."
      toc={toc}
      prev={{ title: "Radio Group", to: "/docs/components/radio-group" }}
      next={{ title: "Scroll Area", to: "/docs/components/scroll-area" }}
    >
      <Example id="demo" demo="resizable/demo" source={demoSrc} height={320} preview={<GroupPreview />} />

      <DocHeading id="about">About</DocHeading>
      <p>The MyGo implementation uses MyGo split views; it does not depend on <code>react-resizable-panels</code>.</p>

      <DocHeading id="installation">Installation</DocHeading>
      <CodeBlock lang="bash" code="go get github.com/mingslife/shadcn-mygo" />

      <DocHeading id="usage">Usage</DocHeading>
      <CodeBlock lang="go" code={`import "github.com/mingslife/shadcn-mygo/components"

// Keep the percentage in application state across frames.
percent := ui.NewSignal(float32(50))

components.ResizableGroup(percent, components.ResizableHorizontal, func() {
    components.ResizablePane(func() { /* first pane */ })
}, func() {
    components.ResizablePane(func() { /* second pane */ })
})`} />

      <DocHeading id="composition">Composition</DocHeading>
      <p>Pass two pane builders to the group; nest another group to create more complex layouts.</p>
      <CodeBlock lang="text" code={`ResizableGroup
├── ResizablePane
├── divider
└── ResizablePane`} />

      <DocHeading id="vertical">Vertical</DocHeading>
      <p>Use <code>ResizableVertical</code> for vertical resizing.</p>
      <Example id="vertical-example" demo="resizable/vertical" source={demoSrc} height={288} preview={<GroupPreview kind="vertical" />} />

      <DocHeading id="handle">Handle</DocHeading>
      <p>Use <code>ResizableGroupWithHandle</code> to show a visible grip on the divider.</p>
      <Example id="handle-example" demo="resizable/handle" source={demoSrc} height={288} preview={<GroupPreview kind="handle" />} />

      <DocHeading id="rtl">RTL</DocHeading>
      <p>Use <code>DirectionProvider</code> for right-to-left layouts.</p>
      <Example id="rtl-example" demo="resizable/rtl" source={demoSrc} height={360} scroll preview={<GroupPreview kind="rtl" />} />

      <DocHeading id="api-reference">API Reference</DocHeading>
      <h3>ResizableGroup</h3>
      <ApiTable rows={[
        ["percent", "*ui.Signal[float32]", "—"],
        ["orientation", "ResizableOrientation", "ResizableHorizontal"],
        ["first, second", "func()", "—"],
      ]} />
      <p><code>ResizableGroupWithHandle</code> takes the same arguments and adds a visible grip.</p>
      <h3>ResizablePane</h3>
      <ApiTable rows={[["content", "func()", "—"]]} />
      <p>Both groups use MyGo&apos;s split view: panes have a 40 DIP minimum, double-click resets to 50%, and arrow keys resize the focused divider.</p>
    </DocsPage>
  )
}
