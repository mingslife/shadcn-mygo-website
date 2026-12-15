import { ComponentPage } from "@/components/component-page"
import demoSrc from "@catalog/skeleton/demos.go?raw"

export function SkeletonPage() {
  return (
    <ComponentPage
      title="Skeleton"
      description="Use to show a placeholder while content is loading."
      hero={{
        id: "demo",
        demo: "skeleton/demo",
        source: demoSrc,
        preview: (
          <div className="flex items-center gap-3">
            <div className="size-12 animate-pulse rounded-full bg-muted" />
            <div className="space-y-2">
              <div className="h-3.5 w-56 animate-pulse rounded-md bg-muted" />
              <div className="h-3.5 w-40 animate-pulse rounded-md bg-muted" />
            </div>
          </div>
        ),
      }}
      usage={`import "github.com/mingslife/shadcn-mygo/components"

components.Skeleton(c).Size(48, 48).Radius(999)`}
      sections={[
        {
          id: "card",
          title: "Card",
          demo: "skeleton/card",
          source: demoSrc,
          preview: (
            <div className="w-60 space-y-3">
              <div className="h-[120px] w-60 animate-pulse rounded-xl bg-muted" />
              <div className="h-3.5 w-40 animate-pulse rounded-md bg-muted" />
              <div className="h-3.5 w-52 animate-pulse rounded-md bg-muted" />
            </div>
          ),
        },
      ]}
      api={[
        {
          name: "Skeleton",
          description: <>Size it with Width/Height/Radius on the returned element.</>,
          rows: [],
        },
      ]}
      prev={{ title: "Sidebar", to: "/docs/components/sidebar" }}
      next={{ title: "Slider", to: "/docs/components/slider" }}
    />
  )
}