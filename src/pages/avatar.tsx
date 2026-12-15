import { ComponentPage } from "@/components/component-page"
import demoSrc from "@catalog/avatar/demos.go?raw"

export function AvatarPage() {
  return (
    <ComponentPage
      title="Avatar"
      description="An image element with a fallback for representing the user."
      hero={{
        id: "demo",
        demo: "avatar/demo",
        source: demoSrc,
        preview: <span className="flex size-8 items-center justify-center rounded-full bg-muted text-[13px] font-medium text-muted-foreground">CN</span>,
      }}
      usage={`import "github.com/mingslife/shadcn-mygo/components"

components.Avatar(c, components.AvatarProps{Fallback: "CN"})
components.Avatar(c, components.AvatarProps{Image: bitmap}) // *ui.Bitmap or *ui.SVG`}
      sections={[
        {
          id: "sizes",
          title: "Sizes",
          demo: "avatar/sizes",
          source: demoSrc,
          preview: (
            <div className="flex items-center gap-3">
              <span className="flex size-6 items-center justify-center rounded-full bg-muted text-[10px] font-medium text-muted-foreground">SM</span>
              <span className="flex size-8 items-center justify-center rounded-full bg-muted text-[13px] font-medium text-muted-foreground">CN</span>
              <span className="flex size-10 items-center justify-center rounded-full bg-muted text-base font-medium text-muted-foreground">LG</span>
            </div>
          ),
        },
      ]}
      api={[
        {
          name: "Avatar",
          rows: [
            ["Size", "Default | Small | Large", "Default (32)"],
            ["Image", "ui.ImageSource", "nil"],
            ["Fallback", "string", '""'],
          ],
        },
      ]}
      prev={{ title: "Attachment", to: "/docs/components/attachment" }}
      next={{ title: "Badge", to: "/docs/components/badge" }}
    />
  )
}