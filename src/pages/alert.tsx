import { CodeBlock } from "@/components/code-block"
import { ApiTable } from "@/components/component-page"
import { DocsPage, DocHeading, type TocItem } from "@/components/docs-page"
import { Example } from "@/components/example"
import demoSrc from "@catalog/alert/demos.go?raw"

const toc: TocItem[] = [
  ["installation", "Installation"],
  ["usage", "Usage"],
  ["composition", "Composition"],
  ["basic", "Basic"],
  ["destructive", "Destructive"],
  ["action", "Action"],
  ["custom-colors", "Custom Colors"],
  ["rtl", "RTL"],
  ["api-reference", "API Reference"],
]

export function AlertPage() {
  return (
    <DocsPage
      title="Alert"
      description="Displays a callout for user attention."
      toc={toc}
      prev={{ title: "Accordion", to: "/docs/components/accordion" }}
      next={{ title: "Alert Dialog", to: "/docs/components/alert-dialog" }}
    >
      <Example
        id="demo"
        demo="alert/demo"
        source={demoSrc}
        height={288}
      />

      <DocHeading id="installation">Installation</DocHeading>
      <CodeBlock lang="bash" code="go get github.com/mingslife/shadcn-mygo" />

      <DocHeading id="usage">Usage</DocHeading>
      <CodeBlock
        lang="go"
        code={`import "github.com/mingslife/shadcn-mygo/components"`}
      />
      <CodeBlock
        lang="go"
        code={`components.Alert("Heads up!",
    "You can add components and dependencies to your app using the cli.",
    components.AlertProps{
        Icon: infoIcon,
        Action: func() {
            components.Button("Enable", components.ButtonProps{Variant: components.ButtonOutline})
        },
    })`}
      />

      <DocHeading id="composition">Composition</DocHeading>
      <p>
        Use the following composition to build an <code>Alert</code>:
      </p>
      <CodeBlock
        lang="text"
        code={`components.Alert
├── Icon (Props.Icon)
├── Title
├── Description
└── Action (Props.Action)`}
      />

      <DocHeading id="basic">Basic</DocHeading>
      <p>A basic alert with an icon, title and description.</p>
      <Example
        id="basic-example"
        demo="alert/basic"
        source={demoSrc}
        height={200}
      />

      <DocHeading id="destructive">Destructive</DocHeading>
      <p>
        Use <code>Variant: components.AlertDestructive</code> to create a destructive alert.
      </p>
      <Example
        id="destructive-example"
        demo="alert/destructive"
        source={demoSrc}
        height={200}
      />

      <DocHeading id="action">Action</DocHeading>
      <p>
        Use <code>Props.Action</code> to add a button or other action element to the alert.
      </p>
      <Example
        id="action-example"
        demo="alert/action"
        source={demoSrc}
        height={200}
      />

      <DocHeading id="custom-colors">Custom Colors</DocHeading>
      <p>
        Customize the alert colors by restyling the returned element —{" "}
        <code>Background</code>, <code>BorderColor</code>, <code>TextColor</code> — with custom colors
        such as the docs&apos; amber-50 / dark:amber-950 classes.
      </p>
      <Example
        id="custom-colors-example"
        demo="alert/colors"
        source={demoSrc}
        height={200}
      />

      <DocHeading id="rtl">RTL</DocHeading>
      <p>
        Wrap the alerts in <code>components.DirectionProvider</code> with{" "}
        <code>components.DirectionRightToLeft</code> to lay them out right to left.
      </p>
      <Example
        id="rtl-example"
        demo="alert/rtl"
        source={demoSrc}
        height={288}
      />

      <DocHeading id="api-reference">API Reference</DocHeading>
      <h3>Alert</h3>
      <p>The alert takes the title and description as arguments; the rest is props.</p>
      <ApiTable
        rows={[
          ["title", "string", '""'],
          ["description", "string", '""'],
          ["Variant", "Default | Destructive", "Default"],
          ["Icon", "*ui.SVG", "nil"],
          ["Action", "func()", "nil"],
        ]}
      />
      <h3>Action</h3>
      <p>
        The <code>Action</code> closure builds an element (like a button) positioned at the
        top-right corner of the alert.
      </p>
    </DocsPage>
  )
}
