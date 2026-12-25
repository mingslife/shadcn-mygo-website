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

export function ResizablePage() {
  return (
    <DocsPage
      title="Resizable"
      description="Accessible resizable panel groups and layouts with keyboard support."
      toc={toc}
      prev={{ title: "Radio Group", to: "/docs/components/radio-group" }}
      next={{ title: "Scroll Area", to: "/docs/components/scroll-area" }}
    >
      <Example id="demo" demo="resizable/demo" source={demoSrc} height={320} />

      <DocHeading id="about">About</DocHeading>
      <p>The MyGo implementation uses MyGo split views; it does not depend on <code>react-resizable-panels</code>.</p>

      <DocHeading id="installation">Installation</DocHeading>
      <CodeBlock lang="bash" code="go get github.com/mingslife/shadcn-mygo" />

      <DocHeading id="usage">Usage</DocHeading>
      <CodeBlock lang="go" code={`import (
    "github.com/egoist/mygo/ui"
    "github.com/mingslife/shadcn-mygo/components"
)

// Keep this signal in application state across frames.
var percent = ui.NewSignal(float32(50))

func Example() {
    components.ResizableGroup(percent, components.ResizableHorizontal, func() {
        components.ResizablePane(func() { ui.Text("One") })
    }, func() {
        components.ResizablePane(func() { ui.Text("Two") })
    })
}`} />

      <DocHeading id="composition">Composition</DocHeading>
      <p>Pass two pane builders to the group; nest another group to create more complex layouts.</p>
      <CodeBlock lang="text" code={`ResizableGroup
├── ResizablePane
├── divider
└── ResizablePane`} />

      <DocHeading id="vertical">Vertical</DocHeading>
      <p>Use <code>ResizableVertical</code> for vertical resizing.</p>
      <Example id="vertical-example" demo="resizable/vertical" source={demoSrc} height={288} />

      <DocHeading id="handle">Handle</DocHeading>
      <p>Use <code>ResizableGroupWithHandle</code> to show a visible grip on the divider.</p>
      <Example id="handle-example" demo="resizable/handle" source={demoSrc} height={288} />

      <DocHeading id="rtl">RTL</DocHeading>
      <p>Use <code>DirectionProvider</code> for right-to-left layouts.</p>
      <Example id="rtl-example" demo="resizable/rtl" source={demoSrc} height={360} scroll />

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
