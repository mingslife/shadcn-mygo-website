import { Button } from "@/components/ui/button"
import { CodeBlock } from "@/components/code-block"
import { ApiTable } from "@/components/component-page"
import { DocsPage, DocHeading, type TocItem } from "@/components/docs-page"
import { Example } from "@/components/example"
import demoSrc from "@catalog/alertdialog/demos.go?raw"

const toc: TocItem[] = [
  ["installation", "Installation"],
  ["usage", "Usage"],
  ["composition", "Composition"],
  ["basic", "Basic"],
  ["small", "Small"],
  ["media", "Media"],
  ["small-with-media", "Small with Media"],
  ["destructive", "Destructive"],
  ["rtl", "RTL"],
  ["api-reference", "API Reference"],
]

function Trigger({ children }: { children: React.ReactNode }) {
  return (
    <Button variant="outline" className="h-9 px-4">
      {children}
    </Button>
  )
}

export function AlertDialogPage() {
  return (
    <DocsPage
      title="Alert Dialog"
      description="A modal dialog that interrupts the user with important content and expects a response."
      toc={toc}
      prev={{ title: "Alert", to: "/docs/components/alert" }}
      next={{ title: "Aspect Ratio", to: "/docs/components/aspect-ratio" }}
    >
      <Example
        id="demo"
        demo="alert-dialog/demo"
        source={demoSrc}
        height={320}
        preview={<Trigger>Show Dialog</Trigger>}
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
        code={`open := ui.NewSignal(false)
components.Button("Show Dialog", components.ButtonProps{Variant: components.ButtonOutline}).OnClick(func() {
    open.Set(true)
})
components.AlertDialog(open,
    "Are you absolutely sure?",
    "This action cannot be undone. This will permanently delete your account from our servers.",
    func() {
        components.Button("Cancel", components.ButtonProps{Variant: components.ButtonOutline}).OnClick(func() {
            open.Set(false)
        })
        components.Button("Continue", components.ButtonProps{}).OnClick(func() {
            open.Set(false)
        })
    })`}
      />

      <DocHeading id="composition">Composition</DocHeading>
      <p>
        Use the following composition to build an <code>AlertDialog</code>:
      </p>
      <CodeBlock
        lang="text"
        code={`components.AlertDialog (or AlertDialogWith)
├── Trigger (a Button that sets open = true)
└── Panel
    ├── Header
    │   ├── Media (Props.Media)
    │   ├── Title
    │   └── Description
    └── Footer (actions func)
        ├── Cancel button
        └── Action button`}
      />

      <DocHeading id="basic">Basic</DocHeading>
      <p>A basic alert dialog with a title, description, and cancel and continue buttons.</p>
      <Example
        id="basic-example"
        demo="alert-dialog/basic"
        source={demoSrc}
        height={320}
        preview={<Trigger>Show Dialog</Trigger>}
      />

      <DocHeading id="small">Small</DocHeading>
      <p>
        Use <code>Small: true</code> in <code>components.AlertDialogProps</code> to make the
        alert dialog smaller; its header centers and <code>Grow(1)</code> splits the footer
        into two equal buttons.
      </p>
      <Example
        id="small-example"
        demo="alert-dialog/small"
        source={demoSrc}
        height={320}
        preview={<Trigger>Show Dialog</Trigger>}
      />

      <DocHeading id="media">Media</DocHeading>
      <p>
        Use <code>Media</code> in <code>components.AlertDialogProps</code> to add a media
        element such as an icon or image beside the title.
      </p>
      <Example
        id="media-example"
        demo="alert-dialog/media"
        source={demoSrc}
        height={320}
        preview={<Trigger>Share Project</Trigger>}
      />

      <DocHeading id="small-with-media">Small with Media</DocHeading>
      <p>
        Combine <code>Small: true</code> and <code>Media</code>: the tile sits centered above
        the title.
      </p>
      <Example
        id="small-with-media-example"
        demo="alert-dialog/small-media"
        source={demoSrc}
        height={320}
        preview={<Trigger>Show Dialog</Trigger>}
      />

      <DocHeading id="destructive">Destructive</DocHeading>
      <p>
        Build the action button with <code>components.ButtonDestructive</code>, tint the
        media tile with <code>MediaDestructive: true</code>, and use{" "}
        <code>DescriptionContent</code> to render a description with a link.
      </p>
      <Example
        id="destructive-example"
        demo="alert-dialog/destructive"
        source={demoSrc}
        height={320}
        preview={
          <Button variant="destructive" className="h-9 px-4">
            Delete Chat
          </Button>
        }
      />

      <DocHeading id="rtl">RTL</DocHeading>
      <p>
        Wrap the triggers and dialogs in <code>components.DirectionProvider</code> with{" "}
        <code>components.DirectionRightToLeft</code> to lay them out right to left.
      </p>
      <Example
        id="rtl-example"
        demo="alert-dialog/rtl"
        source={demoSrc}
        height={320}
        preview={
          <div dir="rtl" className="flex gap-4">
            <Trigger>إظهار الحوار</Trigger>
            <Trigger>إظهار الحوار (صغير)</Trigger>
          </div>
        }
      />

      <DocHeading id="api-reference">API Reference</DocHeading>
      <h3>AlertDialog</h3>
      <p>
        Built on the modal backdrop. Backdrop clicks do not close it — Cancel, the action or
        Escape does.
      </p>
      <ApiTable
        rows={[
          ["open", "*ui.Signal[bool]", "—"],
          ["title, description", "string", "—"],
          ["actions", "func()", "—"],
        ]}
      />
      <h3>AlertDialogWith</h3>
      <p>
        <code>AlertDialogWith</code> takes the same arguments plus{" "}
        <code>components.AlertDialogProps</code>:
      </p>
      <ApiTable
        rows={[
          ["Small", "bool", "false"],
          ["Media", "*ui.SVG", "nil"],
          ["MediaDestructive", "bool", "false"],
          ["DescriptionContent", "func()", "nil"],
        ]}
      />
      <p>
        <code>DescriptionContent</code> builds the description as inline content (for example a{" "}
        <code>ui.RichText</code> with a <code>ui.Link</code>); when set, it replaces the{" "}
        <code>description</code> string.
      </p>
    </DocsPage>
  )
}