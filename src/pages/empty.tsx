import { ComponentPage } from "@/components/component-page"
import demoSrc from "@catalog/empty/demos.go?raw"

export function EmptyPage() {
  return (
    <ComponentPage
      title="Empty"
      description="Displays an empty state with an icon, a title and a description."
      hero={{
        id: "demo",
        demo: "empty/demo",
        source: demoSrc,
        height: 360,
        preview: (
          <div className="w-[420px] rounded-xl border border-dashed p-6 text-center">
            <p className="text-lg font-medium">No projects yet</p>
            <p className="mx-auto mt-2 max-w-sm text-sm text-muted-foreground">
              You haven&apos;t created any projects yet. Get started by creating your first project.
            </p>
            <div className="mt-4 flex justify-center gap-2">
              <button className="h-9 rounded-md bg-primary px-4 text-sm font-medium text-primary-foreground">Create project</button>
              <button className="h-9 rounded-md border px-4 text-sm font-medium">Import project</button>
            </div>
          </div>
        ),
      }}
      usage={`import "github.com/mingslife/shadcn-mygo/components"

components.Empty(c, components.EmptyProps{
    Icon:        folderIcon,
    Title:       "No projects yet",
    Description: "Get started by creating your first project.",
}, func() { /* actions */ })`}
      api={[
        {
          name: "Empty",
          rows: [
            ["Icon", "*ui.SVG", "nil"],
            ["Title", "string", '""'],
            ["Description", "string", '""'],
          ],
        },
      ]}
      prev={{ title: "Dropdown Menu", to: "/docs/components/dropdown-menu" }}
      next={{ title: "Field", to: "/docs/components/field" }}
    />
  )
}