import { CodeBlock } from "@/components/code-block"
import { ApiTable } from "@/components/component-page"
import { DocsPage, DocHeading, type TocItem } from "@/components/docs-page"
import { Example } from "@/components/example"
import demoSrc from "@catalog/popover/demos.go?raw"

const toc: TocItem[] = [
  ["installation", "Installation"],
  ["usage", "Usage"],
  ["composition", "Composition"],
  ["basic", "Basic"],
  ["align", "Align"],
  ["with-form", "With Form"],
  ["rtl", "RTL"],
  ["api-reference", "API Reference"],
]

export function PopoverPage() {
  return (
    <DocsPage
      title="Popover"
      description="Displays rich content in a portal, triggered by a button."
      toc={toc}
      prev={{ title: "Pagination", to: "/docs/components/pagination" }}
      next={{ title: "Progress", to: "/docs/components/progress" }}
    >
      <Example id="demo" demo="popover/demo" source={demoSrc} height={560} scroll />

      <DocHeading id="installation">Installation</DocHeading>
      <CodeBlock lang="bash" code="go get github.com/mingslife/shadcn-mygo" />

      <DocHeading id="usage">Usage</DocHeading>
      <CodeBlock lang="go" code={`import (
    "github.com/egoist/mygo/ui"
    "github.com/mingslife/shadcn-mygo/components"
)

open := ui.NewSignal(false)

trigger := components.Button("Open Popover", components.ButtonProps{Variant: components.ButtonOutline})
components.Popover(trigger, open, components.PopoverProps{Width: 256}, func() {
    ui.Text("Dimensions")
    ui.Text("Set the dimensions for the layer.")
})`} />

      <DocHeading id="composition">Composition</DocHeading>
      <p>Pass the trigger and content to <code>Popover</code>:</p>
      <CodeBlock lang="text" code={`Popover
├── trigger (ui.Element)
└── content (func())`} />

      <DocHeading id="basic">Basic</DocHeading>
      <p>A simple popover with a header, title, and description.</p>
      <Example id="basic-example" demo="popover/basic" source={demoSrc} height={320} scroll />

      <DocHeading id="align">Align</DocHeading>
      <p>Use <code>Align</code> to control the panel's alignment with its trigger.</p>
      <Example id="align-example" demo="popover/alignments" source={demoSrc} height={320} scroll />

      <DocHeading id="with-form">With Form</DocHeading>
      <p>A popover with form fields inside.</p>
      <Example id="with-form-example" demo="popover/form" source={demoSrc} height={360} scroll />

      <DocHeading id="rtl">RTL</DocHeading>
      <p>Use <code>DirectionProvider</code> to support right-to-left layouts.</p>
      <Example id="rtl-example" demo="popover/rtl" source={demoSrc} height={360} scroll />

      <DocHeading id="api-reference">API Reference</DocHeading>
      <p>Clicking the trigger toggles the <code>open</code> signal; clicking outside or pressing Escape closes it.</p>
      <p>Use <code>popover.Header</code>, <code>popover.Title</code>, and <code>popover.Description</code> to compose a header.</p>
      <ApiTable rows={[
        ["Width", "float32", "0 (fits content)"],
        ["Side", "popover.Side", "SideBottom"],
        ["Align", "ui.Align", "Start"],
        ["SideOffset", "float32", "4"],
        ["Radius", "float32", "0 (theme radius)"],
        ["Padding", "float32", "0 (default)"],
      ]} />
    </DocsPage>
  )
}