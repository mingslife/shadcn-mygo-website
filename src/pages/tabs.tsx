import { CodeBlock } from "@/components/code-block"
import { ApiTable } from "@/components/component-page"
import { DocsPage, DocHeading, type TocItem } from "@/components/docs-page"
import { Example } from "@/components/example"
import demoSrc from "@catalog/tabs/demos.go?raw"

const toc: TocItem[] = [
  ["installation", "Installation"],
  ["usage", "Usage"],
  ["composition", "Composition"],
  ["line", "Line"],
  ["vertical", "Vertical"],
  ["disabled", "Disabled"],
  ["icons", "Icons"],
  ["rtl", "RTL"],
  ["api-reference", "API Reference"],
]

export function TabsPage() {
  return (
    <DocsPage
      title="Tabs"
      description="A set of layered sections of content, known as tab panels, that are displayed one at a time."
      toc={toc}
      prev={{ title: "Table", to: "/docs/components/table" }}
      next={{ title: "Textarea", to: "/docs/components/textarea" }}
    >
      <Example id="demo" demo="tabs/demo" source={demoSrc} height={384} />

      <DocHeading id="installation">Installation</DocHeading>
      <CodeBlock lang="bash" code="go get github.com/mingslife/shadcn-mygo" />

      <DocHeading id="usage">Usage</DocHeading>
      <CodeBlock lang="go" code={`import "github.com/mingslife/shadcn-mygo/components/tabs"`} />
      <CodeBlock lang="go" code={`selected := ui.NewSignal(0)

tabs.WithProps(selected, []tabs.Item{
    {Label: "Account"},
    {Label: "Password"},
}, tabs.Props{})
if selected.Get() == 0 {
    // Render the account panel.
} else {
    // Render the password panel.
}`} />

      <DocHeading id="composition">Composition</DocHeading>
      <p>The tab list updates the selected index; render the corresponding content panel separately.</p>
      <CodeBlock lang="text" code={`Tabs
├── Tab list
│   ├── Tab
│   └── Tab
└── Selected content panel`} />

      <DocHeading id="line">Line</DocHeading>
      <p>Set <code>Line: true</code> in <code>tabs.Props</code> for a line style.</p>
      <Example id="line-example" demo="tabs/line" source={demoSrc} />

      <DocHeading id="vertical">Vertical</DocHeading>
      <p>Set <code>Vertical: true</code> in <code>tabs.Props</code> for a vertical list.</p>
      <Example id="vertical-example" demo="tabs/vertical" source={demoSrc} />

      <DocHeading id="disabled">Disabled</DocHeading>
      <p>Set <code>Disabled: true</code> on an individual <code>tabs.Item</code>.</p>
      <Example id="disabled-example" demo="tabs/disabled" source={demoSrc} />

      <DocHeading id="icons">Icons</DocHeading>
      <p>Set <code>Icon</code> on a <code>tabs.Item</code> to display an icon alongside its label.</p>
      <Example id="icons-example" demo="tabs/icons" source={demoSrc} />

      <DocHeading id="rtl">RTL</DocHeading>
      <p>Use a right-to-left direction provider for RTL layouts.</p>
      <Example id="rtl-example" demo="tabs/rtl" source={demoSrc} height={384} />

      <DocHeading id="api-reference">API Reference</DocHeading>
      <p>See the <a href="https://base-ui.com/react/components/tabs#api-reference">Base UI Tabs API reference</a> for the upstream component.</p>
      <h3>tabs.WithProps</h3>
      <p><code>tabs.WithProps(selected, items, props)</code> draws the tab list and updates the caller-owned selected
        signal.</p>
      <ApiTable rows={[
        ["selected", "*ui.Signal[int]", "—"],
        ["items", "[]tabs.Item", "—"],
        ["Label", "string", '""'],
        ["Disabled", "bool", "false"],
        ["Icon", "*ui.SVG", "nil"],
        ["Line", "bool", "false"],
        ["Vertical", "bool", "false"],
      ]} />
      <h3>components.Tabs</h3>
      <p>The existing <code>components.Tabs(selected, labels)</code> remains available for a simple list of labels. Arrows, Home and End move the choice while the list has keyboard focus.</p>
      <ApiTable rows={[
        ["selected", "*ui.Signal[int]", "—"],
        ["labels", "[]string", "—"],
      ]} />
    </DocsPage>
  )
}