import { ComponentPage } from "@/components/component-page"
import demoSrc from "@catalog/nativeselect/demos.go?raw"

export function NativeSelectPage() {
  return (
    <ComponentPage
      title="Native Select"
      description="The platform's own select control, for when the themed Select is overkill."
      hero={{
        id: "demo",
        demo: "native-select/demo",
        source: demoSrc,
        height: 260,
        preview: (
          <select className="h-8 w-48 rounded-lg border border-input bg-transparent px-2.5 text-sm">
            <option>small</option>
            <option>medium</option>
            <option>large</option>
          </select>
        ),
      }}
      usage={`import "github.com/mingslife/shadcn-mygo/components"

var size = "small"
components.NativeSelect(c, &size, []string{"small", "medium", "large"}, components.NativeSelectProps{})`}
      api={[
        {
          name: "Select",
          rows: [
            ["selected", "*string", "—"],
            ["options", "[]string", "—"],
            ["Width", "float32", "200"],
            ["Disabled", "bool", "false"],
          ],
        },
      ]}
      prev={{ title: "Message Scroller", to: "/docs/components/message-scroller" }}
      next={{ title: "Navigation Menu", to: "/docs/components/navigation-menu" }}
    />
  )
}