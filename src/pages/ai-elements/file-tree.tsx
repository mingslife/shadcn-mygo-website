import { CodeBlock } from "@/components/code-block"
import { DocsPage, DocHeading, type TocItem } from "@/components/docs-page"
import { Example } from "@/components/example"
import fileTreeSrc from "@catalog/aielements/filetree.go?raw"

const toc: TocItem[] = [
  ["installation", "Installation"],
  ["usage", "Usage"],
]

export function AIFileTreePage() {
  return (
    <DocsPage
      title="File Tree"
      description="The files the agent changed, as a folder tree."
      toc={toc}
      prev={{ title: "Context", to: "/docs/ai-elements/context" }}
      next={{ title: "Inline Citation", to: "/docs/ai-elements/inline-citation" }}
    >
      <Example id="demo" demo="ai-elements/file-tree-demo" source={fileTreeSrc} height={300} />
      <p>
        File Tree is the files the agent changed, shown as folders you can open. A folder is a{" "}
        <a href="/docs/components/collapsible">Collapsible</a>. A file is a <a href="/docs/components/button">Button</a>.
        For a single file the agent read or edited, use a <a href="/docs/ai-elements/tool">Tool</a> line instead.
      </p>

      <DocHeading id="installation">Installation</DocHeading>
      <p>
        File Tree is built with the <a href="/docs/components/collapsible">Collapsible</a> and{" "}
        <a href="/docs/components/button">Button</a> components.
      </p>
      <CodeBlock lang="bash" code="go get github.com/mingslife/shadcn-mygo" />

      <DocHeading id="usage">Usage</DocHeading>
      <p>
        Render nodes recursively. Nest each folder's children in its <code>CollapsibleContent</code>, indented with
        padding so every row ends at the tree's right edge.
      </p>
      <CodeBlock
        lang="go"
        code={`open := ui.NewSignal(true)

ui.Column().Style(s.Width(s.Fill)).Children(func() {
    // New builds the trigger where it is called, inside the 1px frame.
    var parts components.CollapsibleParts
    ui.Column().Style(s.Width(s.Fill), s.Padding(1)).Children(func() {
        parts = components.CollapsibleNew(open)
        trigger := components.StyleButton(parts.Trigger(), "", components.ButtonProps{
            Variant: components.ButtonGhost, Size: components.ButtonSizeSM,
        })
        trigger.Style(s.Height(26), s.Width(s.Fill), s.Radius(999), s.Justify(s.Start), s.PaddingStart(12), s.PaddingEnd(12), s.Gap(4))
        trigger.Children(func() {
            ui.Icon(chevronRight).Style(s.FontSize(16), s.Rotate(func() float32 { return 90 * parts.Progress() }))
            ui.Icon(folderIcon).Style(s.FontSize(16))
            ui.Text(node.name).Style(s.SingleLine(true), s.FontSize(14))
        })
    })
    parts.Content(func() {
        ui.Column().Style(s.Width(s.Fill), s.PaddingStart(16)).Children(func() {
            for _, child := range node.children {
                fileTreeNode(child, selected)
            }
        })
    }, s.Width(s.Fill))
})`}
      />
      <CodeBlock
        lang="go"
        code={`ui.Column().Style(s.Width(s.Fill), s.Padding(1)).Children(func() {
    b := components.Button("", components.ButtonProps{
        Variant: components.ButtonGhost, Size: components.ButtonSizeSM,
    })
    b.Style(s.Height(26), s.Width(s.Fill), s.Radius(999), s.Justify(s.Start), s.PaddingStart(12), s.PaddingEnd(12), s.Gap(4))
    b.Children(func() {
        ui.Icon(fileIcon).Style(s.FontSize(16))
        ui.Text(node.name).Style(s.SingleLine(true), s.FontSize(14))
    })
    b.OnClick(func() { selected.Set(node.path) })
})`}
      />
      <p>
        The selected file keeps the accent fill: set <code>s.Background(tk.Accent)</code> and{" "}
        <code>s.TextColor(tk.AccentForeground)</code> on its row. The 1px frame around each row leaves the 2px gap
        between pills, as the docs&apos; transparent border does.
      </p>
      <p>
        See <a href="/docs/components/collapsible#file-tree">Collapsible</a> for the file tree layout.
      </p>
    </DocsPage>
  )
}
