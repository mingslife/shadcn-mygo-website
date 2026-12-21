import { CodeBlock } from "@/components/code-block"
import { ApiTable } from "@/components/component-page"
import { DocsPage, DocHeading, type TocItem } from "@/components/docs-page"
import { Example } from "@/components/example"
import { Button } from "@/components/ui/button"
import demoSrc from "@catalog/dialog/demos.go?raw"
import closeSrc from "@catalog/dialog/close.go?raw"
import scrollSrc from "@catalog/dialog/scroll.go?raw"

const toc: TocItem[] = [
  ["installation", "Installation"],
  ["usage", "Usage"],
  ["composition", "Composition"],
  ["custom-close-button", "Custom Close Button"],
  ["no-close-button", "No Close Button"],
  ["sticky-footer", "Sticky Footer"],
  ["scrollable-content", "Scrollable Content"],
  ["rtl", "RTL"],
  ["api-reference", "API Reference"],
]

export function DialogPage() {
  return (
    <DocsPage
      title="Dialog"
      description="A window overlaid on either the primary window or another dialog window, rendering the content underneath inert."
      toc={toc}
      prev={{ title: "Date Picker", to: "/docs/components/date-picker" }}
      next={{ title: "Direction", to: "/docs/components/direction" }}
    >
      <Example
        id="demo"
        demo="dialog/demo"
        source={demoSrc}
        height={440}
        preview={<Button variant="outline">Open Dialog</Button>}
      />

      <DocHeading id="installation">Installation</DocHeading>
      <CodeBlock lang="bash" code="go get github.com/mingslife/shadcn-mygo" />

      <DocHeading id="usage">Usage</DocHeading>
      <CodeBlock
        lang="go"
        code={`import (
    "github.com/egoist/mygo/ui"
    "github.com/mingslife/shadcn-mygo/components"
)`}
      />
      <CodeBlock
        lang="go"
        code={`trigger := components.Button(c, "Open", components.ButtonProps{Variant: components.ButtonOutline})
open := ui.Local(trigger, "open", func() bool { return false })
if trigger.Clicked() {
    *open = true
}
const title = "Are you absolutely sure?"
components.Dialog(c, open, components.DialogProps{Title: title}, func() {
    components.DialogHeader(c, title,
        "This action cannot be undone. This will permanently delete your account and remove your data from our servers.")
})`}
      />

      <DocHeading id="composition">Composition</DocHeading>
      <p>Use the following composition to build a <code>Dialog</code>:</p>
      <CodeBlock
        lang="text"
        code={`Button (opens the dialog)
Dialog
├── DialogHeader
│   ├── Title
│   └── Description
├── Content
└── DialogFooter`}
      />

      <DocHeading id="custom-close-button">Custom Close Button</DocHeading>
      <p>Add a custom close button in the footer by setting <code>*open = false</code> on click.</p>
      <Example
        id="close-button-example"
        demo="dialog/close-button"
        source={closeSrc}
        height={320}
        preview={<Button variant="outline">Share</Button>}
      />

      <DocHeading id="no-close-button">No Close Button</DocHeading>
      <p>
        Use <code>HideClose: true</code> to hide the close button. Press Escape or click the
        backdrop to dismiss the dialog.
      </p>
      <Example
        id="no-close-button-example"
        demo="dialog/no-close-button"
        source={closeSrc}
        preview={<Button variant="outline">No Close Button</Button>}
      />

      <DocHeading id="sticky-footer">Sticky Footer</DocHeading>
      <p>Keep actions visible while the content scrolls.</p>
      <Example
        id="sticky-footer-example"
        demo="dialog/sticky-footer"
        source={scrollSrc}
        height={500}
        scroll
        preview={<Button variant="outline">Sticky Footer</Button>}
      />

      <DocHeading id="scrollable-content">Scrollable Content</DocHeading>
      <p>Long content can scroll while the header stays in view.</p>
      <Example
        id="scrollable-content-example"
        demo="dialog/scrollable-content"
        source={scrollSrc}
        height={420}
        scroll
        preview={<Button variant="outline">Scrollable Content</Button>}
      />

      <DocHeading id="rtl">RTL</DocHeading>
      <p>
        Wrap the trigger and dialog in <code>components.DirectionProvider</code> with{" "}
        <code>components.DirectionRightToLeft</code> to enable right-to-left layout.
      </p>
      <Example
        id="rtl-example"
        demo="dialog/rtl"
        source={demoSrc}
        height={440}
        preview={<Button dir="rtl" variant="outline">فتح الحوار</Button>}
      />

      <DocHeading id="api-reference">API Reference</DocHeading>
      <p>
        <code>components.Dialog</code> takes a pointer to the open flag and accepts the
        following <code>components.DialogProps</code>:
      </p>
      <ApiTable
        rows={[
          ["Width", "float32", "384"],
          ["Title", "string", '""'],
          ["HideClose", "bool", "false"],
        ]}
      />
      <p>
        See the <a href="https://base-ui.com/react/components/dialog#api-reference">Base UI</a>{" "}
        documentation for the original React API.
      </p>
    </DocsPage>
  )
}