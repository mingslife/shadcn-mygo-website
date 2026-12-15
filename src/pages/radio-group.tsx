import { ComponentPage } from "@/components/component-page"
import demoSrc from "@catalog/radiogroup/demos.go?raw"

export function RadioGroupPage() {
  return (
    <ComponentPage
      title="Radio Group"
      description="A set of checkable buttons where no more than one can be checked at a time."
      hero={{
        id: "demo",
        demo: "radio-group/demo",
        source: demoSrc,
        height: 240,
        preview: (
          <div className="space-y-2 text-sm font-medium">
            {["Default", "Comfortable", "Compact"].map((l, i) => (
              <label key={l} className="flex items-center gap-2">
                <input type="radio" name="density" defaultChecked={i === 0} className="size-4 accent-[oklch(0.205_0_0)]" /> {l}
              </label>
            ))}
          </div>
        ),
      }}
      usage={`import "github.com/mingslife/shadcn-mygo/components"

var density = "default"
components.RadioGroup(c, func() {
    components.RadioGroupItem(c, &density, "default", "Default", components.RadioGroupProps{})
    components.RadioGroupItem(c, &density, "comfortable", "Comfortable", components.RadioGroupProps{})
})`}
      api={[
        {
          name: "Item",
          description: <>Clicking the label selects the item, as label[for].</>,
          rows: [["Disabled", "bool", "false"]],
        },
      ]}
      prev={{ title: "Questionnaire", to: "/docs/components/questionnaire" }}
      next={{ title: "Resizable", to: "/docs/components/resizable" }}
    />
  )
}