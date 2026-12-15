import { ComponentPage } from "@/components/component-page"
import demoSrc from "@catalog/separator/demo.go?raw"

export function SeparatorPage() {
  return (
    <ComponentPage
      title="Separator"
      description="Visually or semantically separates content."
      hero={{
        id: "demo",
        demo: "separator/demo",
        source: demoSrc,
        preview: (
          <div className="w-64 space-y-3">
            <div>
              <p className="text-xl font-semibold">MyGO Docs</p>
              <p className="text-sm text-muted-foreground">Native UI components in pure Go.</p>
            </div>
            <div className="h-px w-full bg-border" />
            <div className="flex h-5 items-center gap-3 text-sm font-medium">
              Docs <span className="h-full w-px bg-border" /> Components <span className="h-full w-px bg-border" /> Examples
            </div>
          </div>
        ),
      }}
      usage={`import "github.com/mingslife/shadcn-mygo/components"

components.Separator(c, components.SeparatorHorizontal)
components.Separator(c, components.SeparatorVertical)`}
      api={[
        {
          name: "Separator",
          rows: [["orientation", "Horizontal | Vertical", "Horizontal"]],
        },
      ]}
      prev={{ title: "Select", to: "/docs/components/select" }}
      next={{ title: "Sheet", to: "/docs/components/sheet" }}
    />
  )
}