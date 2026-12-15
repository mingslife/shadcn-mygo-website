import { ComponentPage } from "@/components/component-page"
import demoSrc from "@catalog/label/demo.go?raw"
import forSrc from "@catalog/label/for.go?raw"

export function LabelPage() {
  return (
    <ComponentPage
      title="Label"
      description="Renders an accessible label associated with controls."
      hero={{
        id: "demo",
        demo: "label/demo",
        source: demoSrc,
        preview: (
          <label className="flex items-center gap-2 text-sm font-medium">
            <input type="checkbox" className="size-4" /> Accept terms and conditions
          </label>
        ),
      }}
      usage={`import "github.com/mingslife/shadcn-mygo/components"

components.Label(c, "Accept terms and conditions", components.LabelProps{})`}
      sections={[
        {
          id: "for",
          title: "Associating with a control",
          description: (
            <>
              Bind a label to its control with <code>components.LabelFor(label, target)</code>, as HTML&apos;s{" "}
              <code>label[for]</code>: clicking the label focuses the control (or toggles a
              checkbox or switch), and assistive technology reads the label as the control&apos;s
              name. Call it once both elements are built, in either order. Try clicking
              &quot;Email&quot; below, then type.
            </>
          ),
          demo: "label/for",
          source: forSrc,
          preview: (
            <div className="w-70 space-y-2">
              <label htmlFor="label-for-email" className="text-sm font-medium">Email</label>
              <input
                id="label-for-email"
                placeholder="m@example.com"
                className="h-8 w-full rounded-lg border border-input bg-transparent px-2.5 text-sm outline-none placeholder:text-muted-foreground focus-visible:border-ring focus-visible:ring-[3px] focus-visible:ring-ring/50"
              />
            </div>
          ),
        },
      ]}
      api={[
        {
          name: "Label",
          rows: [["Disabled", "bool", "false"]],
        },
        {
          name: "For",
          description: (
            <>
              <code>For(label, target ui.Element)</code> binds a built label to its control via
              MyGo&apos;s <code>LabelledBy</code>. No return value; call after both are built.
            </>
          ),
          rows: [
            ["label", "ui.Element", "—"],
            ["target", "ui.Element", "—"],
          ],
        },
      ]}
      prev={{ title: "Kbd", to: "/docs/components/kbd" }}
      next={{ title: "Marker", to: "/docs/components/marker" }}
    />
  )
}