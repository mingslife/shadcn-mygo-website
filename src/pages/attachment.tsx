import { ComponentPage } from "@/components/component-page"
import demoSrc from "@catalog/attachment/demos.go?raw"

export function AttachmentPage() {
  return (
    <ComponentPage
      title="Attachment"
      description="A file card with an icon, a title and a size line, states for uploading and errors, and a remove action."
      hero={{
        id: "demo",
        demo: "attachment/demo",
        source: demoSrc,
        height: 180,
        preview: (
          <div className="flex gap-3 text-sm">
            <div className="flex min-w-40 items-center gap-2 rounded-xl border px-2.5 py-2">
              <span className="flex size-10 items-center justify-center rounded-lg bg-muted">📄</span>
              <span><b className="block font-medium">report.pdf</b><span className="text-xs text-muted-foreground">2.4 MB · PDF</span></span>
            </div>
            <div className="flex min-w-40 items-center gap-2 rounded-xl border px-2.5 py-2">
              <span className="flex size-10 items-center justify-center rounded-lg bg-muted">◌</span>
              <span><b className="block font-medium">photo.png</b><span className="text-xs text-muted-foreground">Uploading…</span></span>
            </div>
          </div>
        ),
      }}
      usage={`import "github.com/mingslife/shadcn-mygo/components"

components.AttachmentGroup(c, func() {
    if _, removed := components.Attachment(c, components.AttachmentProps{
        Title: "report.pdf", Description: "2.4 MB · PDF", Removable: true,
    }); removed {
        // drop the file from the app's list
    }
    components.Attachment(c, components.AttachmentProps{Title: "photo.png", State: components.AttachmentUploading})
})`}
      sections={[
        {
          id: "small",
          title: "Small",
          description: <>Small draws the compact card: a 32 media box and 12-point text.</>,
          demo: "attachment/small",
          source: demoSrc,
          height: 140,
          preview: <div className="flex min-w-32 items-center gap-2 rounded-lg border px-2 py-1.5 text-xs"><span className="flex size-8 items-center justify-center rounded-md bg-muted">📄</span>notes.txt</div>,
        },
      ]}
      api={[
        {
          name: "Attachment",
          description: (
            <>
              The file card. Idle draws a dashed edge; Uploading and Processing spin in the media
              box; Error tints with the destructive color. Removable shows the × on hover; the
              second result reports its click.
            </>
          ),
          rows: [
            ["Props.Title", "string", "—"],
            ["Props.Description", "string", '""'],
            ["Props.Icon", "*ui.SVG", "nil (file glyph)"],
            ["Props.State", "State", "Done"],
            ["Props.Small", "bool", "false"],
            ["Props.Removable", "bool", "false"],
          ],
        },
        {
          name: "Group",
          description: <>The cards on a row, 12 apart.</>,
          rows: [["content", "func()", "—"]],
        },
      ]}
      prev={{ title: "Aspect Ratio", to: "/docs/components/aspect-ratio" }}
      next={{ title: "Avatar", to: "/docs/components/avatar" }}
    />
  )
}
