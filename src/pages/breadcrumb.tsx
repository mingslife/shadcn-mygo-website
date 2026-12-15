import { ComponentPage } from "@/components/component-page"
import demoSrc from "@catalog/breadcrumb/demos.go?raw"
import ellipsisSrc from "@catalog/breadcrumb/demos.go?raw"

export function BreadcrumbPage() {
  return (
    <ComponentPage
      title="Breadcrumb"
      description="Displays the path to the current resource using a hierarchy of links."
      hero={{
        id: "demo",
        demo: "breadcrumb/demo",
        source: demoSrc,
        height: 140,
        preview: (
          <div className="flex items-center gap-1.5 text-sm text-muted-foreground">
            <span className="underline-offset-4 hover:underline">Home</span>
            <svg viewBox="0 0 24 24" className="size-3.5" fill="none" stroke="currentColor" strokeWidth="2"><path d="m9 18 6-6-6-6" /></svg>
            <span className="underline-offset-4 hover:underline">Components</span>
            <svg viewBox="0 0 24 24" className="size-3.5" fill="none" stroke="currentColor" strokeWidth="2"><path d="m9 18 6-6-6-6" /></svg>
            <span className="text-foreground">Breadcrumb</span>
          </div>
        ),
      }}
      usage={`import "github.com/mingslife/shadcn-mygo/components"

trail := []components.BreadcrumbItem{
    {Label: "Home", Link: true},
    {Label: "Components", Link: true},
    {Label: "Breadcrumb"},
}
components.Breadcrumb(c, trail)   // reports the step clicked, or -1`}
      sections={[
        {
          id: "ellipsis",
          title: "Ellipsis",
          description: <>A trail too long to show keeps its ends with a "…" between.</>,
          demo: "breadcrumb/ellipsis",
          source: ellipsisSrc,
          height: 140,
          preview: (
            <div className="flex items-center gap-1.5 text-sm text-muted-foreground">
              <span>Home</span>
              <span>…</span>
              <span>Components</span>
              <span>Breadcrumb</span>
            </div>
          ),
        },
      ]}
      api={[
        {
          name: "Breadcrumb",
          description: (
            <>
              Draws the trail and reports the step clicked, or -1. The last step is the page, drawn
              as text even when its <code>Link</code> is set.
            </>
          ),
          rows: [
            ["items", "[]Item", "—"],
            ["Item.Label", "string", "—"],
            ["Item.Link", "bool", "false"],
            ["Item.Ellipsis", "bool", "false"],
          ],
        },
      ]}
      prev={{ title: "Alert Dialog", to: "/docs/components/alert-dialog" }}
      next={{ title: "Bubble", to: "/docs/components/bubble" }}
    />
  )
}
