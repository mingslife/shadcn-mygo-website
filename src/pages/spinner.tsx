import { ComponentPage } from "@/components/component-page"
import demoSrc from "@catalog/spinner/demos.go?raw"

const arc = (
  <svg viewBox="0 0 24 24" className="size-4 animate-spin" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round">
    <path d="M21 12a9 9 0 1 1-6.219-8.56" />
  </svg>
)

export function SpinnerPage() {
  return (
    <ComponentPage
      title="Spinner"
      description="An indicator that shows a loading state."
      hero={{
        id: "demo",
        demo: "spinner/demo",
        source: demoSrc,
        preview: arc,
      }}
      usage={`import "github.com/mingslife/shadcn-mygo/components"

components.Spinner(c)`}
      sections={[
        {
          id: "button",
          title: "Button",
          description: <>Render a Spinner inside a button to show a loading state.</>,
          demo: "spinner/button",
          source: demoSrc,
          preview: (
            <button disabled className="inline-flex h-9 items-center gap-2 rounded-md bg-primary px-4 text-sm font-medium text-primary-foreground opacity-50">
              {arc}
              Loading
            </button>
          ),
        },
      ]}
      api={[
        {
          name: "Spinner",
          description: <>Sized by FontSize (16 default); takes the current text color.</>,
          rows: [],
        },
      ]}
      prev={{ title: "Slider", to: "/docs/components/slider" }}
      next={{ title: "Switch", to: "/docs/components/switch" }}
    />
  )
}