import { Link } from "react-router-dom"
import { CodeBlock } from "@/components/code-block"
import { ApiTable } from "@/components/component-page"
import { DocHeading, DocsPage, type TocItem } from "@/components/docs-page"
import { Example } from "@/components/example"
import demoSrc from "@catalog/empty/demos.go?raw"
import variantsSrc from "@catalog/empty/variants.go?raw"

const api = [
  ["Empty", "EmptyRoot(content)", "Wraps the empty state. Use the returned element to set its layout, border, or background.", [["content", "func()", "required"]]],
  ["EmptyHeader", "EmptyHeader(content)", "Groups the media, title, and description.", [["content", "func()", "required"]]],
  ["EmptyMedia", "EmptyMedia(variant, content)", "Use EmptyMediaDefault for an image or avatar, or EmptyMediaIcon for an icon on a muted tile.", [["variant", "EmptyMediaVariant", "required"], ["content", "func()", "required"]]],
  ["EmptyTitle", "EmptyTitle(text)", "Displays the title of the empty state.", [["text", "string", "required"]]],
  ["EmptyDescription", "EmptyDescription(text)", "Displays supporting text in a muted color.", [["text", "string", "required"]]],
  ["EmptyContent", "EmptyContent(content)", "Groups actions, inputs, and links below the header.", [["content", "func()", "required"]]],
] as const

const toc: TocItem[] = [
  ["installation", "Installation"],
  ["usage", "Usage"],
  ["composition", "Composition"],
  ["outline", "Outline"],
  ["background", "Background"],
  ["avatar", "Avatar"],
  ["avatar-group", "Avatar Group"],
  ["input-group", "InputGroup"],
  ["rtl", "RTL"],
  ["api-reference", "API Reference"],
]

export function EmptyPage() {
  return (
    <DocsPage
      title="Empty"
      description="Use the Empty component to display an empty state."
      toc={toc}
      prev={{ title: "Dropdown Menu", to: "/docs/components/dropdown-menu" }}
      next={{ title: "Field", to: "/docs/components/field" }}
    >
      <Example id="demo" demo="empty/demo" source={demoSrc} height={384} />

      <DocHeading id="installation">Installation</DocHeading>
      <CodeBlock lang="bash" code="go get github.com/mingslife/shadcn-mygo" />

      <DocHeading id="usage">Usage</DocHeading>
      <CodeBlock lang="go" code={`import (
    "github.com/egoist/mygo/ui"
    "github.com/mingslife/shadcn-mygo/components"
)

func NoData(icon *ui.SVG) {
    components.EmptyRoot(func() {
        components.EmptyHeader(func() {
            components.EmptyMedia(components.EmptyMediaIcon, func() {
                ui.Icon(icon)
            })
            components.EmptyTitle("No data")
            components.EmptyDescription("No data found")
        })
        components.EmptyContent(func() {
            components.Button("Add data", components.ButtonProps{})
        })
    })
}`} />

      <DocHeading id="composition">Composition</DocHeading>
      <p>Use the following composition to build an empty state:</p>
      <CodeBlock lang="text" code={`EmptyRoot
├── EmptyHeader
│   ├── EmptyMedia
│   ├── EmptyTitle
│   └── EmptyDescription
└── EmptyContent`} />

      <DocHeading id="outline">Outline</DocHeading>
      <p>Add a dashed border to <code>EmptyRoot</code> to create an outline empty state.</p>
      <EmptyExample name="outline" />

      <DocHeading id="background">Background</DocHeading>
      <p>Set a background on <code>EmptyRoot</code> to distinguish it from the surrounding surface.</p>
      <EmptyExample name="background" />

      <DocHeading id="avatar">Avatar</DocHeading>
      <p>Use <code>EmptyMedia</code> to display an avatar in the empty state.</p>
      <EmptyExample name="avatar" />

      <DocHeading id="avatar-group">Avatar Group</DocHeading>
      <p>Use <code>EmptyMedia</code> to display an avatar group in the empty state.</p>
      <EmptyExample name="avatar-group" />

      <DocHeading id="input-group">InputGroup</DocHeading>
      <p>You can add an <code>InputGroup</code> to <code>EmptyContent</code>.</p>
      <EmptyExample name="input-group" />

      <DocHeading id="rtl">RTL</DocHeading>
      <p>Use the <Link to="/docs/components/direction">Direction</Link> provider to render an empty state in a right-to-left language.</p>
      <Example id="example-rtl" demo="empty/rtl" source={demoSrc} height={440} />

      <DocHeading id="api-reference">API Reference</DocHeading>
      <p>Each function returns a <code>ui.Element</code> for further styling. Arguments shown below must be supplied.</p>
      {api.map(([label, signature, description, rows]) => (
        <section key={label}>
          <h3 id={`api-${label.toLowerCase()}`} className="scroll-m-24">{label}</h3>
          <p>{description}</p>
          <p><code>{signature}</code></p>
          <ApiTable rows={rows.map(([name, type, defaultValue]) => [name, type, defaultValue])} />
        </section>
      ))}
      <h3 className="scroll-m-24">EmptyProps</h3>
      <p>The original <code>Empty(props, content)</code> helper remains available for simple states. Its content callback may be nil.</p>
      <ApiTable rows={[
        ["Icon", "*ui.SVG", "nil"],
        ["Title", "string", '""'],
        ["Description", "string", '""'],
      ]} />
    </DocsPage>
  )
}

function EmptyExample({ name }: { name: string }) {
  return <Example id={`example-${name}`} demo={`empty/${name}`} source={variantsSrc} height={384} />
}
