import { ComponentPage } from "@/components/component-page"
import demoSrc from "@catalog/marker/demos.go?raw"

export function MarkerPage() {
  return (
    <ComponentPage
      title="Marker"
      description="A small muted annotation — an icon and a note — plain, between hairlines, or over a rule."
      hero={{
        id: "demo",
        demo: "marker/demo",
        source: demoSrc,
        height: 220,
        preview: (
          <div className="flex w-72 flex-col gap-4 text-sm text-muted-foreground">
            <p>ⓘ This field is required.</p>
            <div className="flex items-center gap-3">
              <span className="h-px flex-1 bg-border" />
              <span className="text-xs">OR</span>
              <span className="h-px flex-1 bg-border" />
            </div>
            <p className="border-b pb-2">✓ Verified account</p>
          </div>
        ),
      }}
      usage={`import "github.com/mingslife/shadcn-mygo/components"

components.Marker(c, components.MarkerDefault, func() {
    components.MarkerIcon(c, info)
    components.MarkerContent(c, "This field is required.")
})
components.Marker(c, components.MarkerSeparator, func() { components.MarkerContent(c, "OR") })
components.Marker(c, components.MarkerBorder, func() { components.MarkerContent(c, "Verified account") })`}
      api={[
        {
          name: "Marker",
          description: (
            <>
              The annotation row, at least 16 tall with 8 between its parts. Separator centers the
              content between two hairlines; Border sits the row over a bottom rule.
            </>
          ),
          rows: [
            ["v", "Variant", "Default"],
            ["content", "func()", "—"],
          ],
        },
        {
          name: "Icon, Content",
          description: <>The leading glyph at 16 in the muted color, and the wrapping muted note.</>,
          rows: [
            ["svg", "*ui.SVG", "—"],
            ["text", "string", "—"],
          ],
        },
      ]}
      prev={{ title: "Label", to: "/docs/components/label" }}
      next={{ title: "Menubar", to: "/docs/components/menubar" }}
    />
  )
}
