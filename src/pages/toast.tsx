import { ComponentPage } from "@/components/component-page"
import demoSrc from "@catalog/toast/demos.go?raw"

export function ToastPage() {
  return (
    <ComponentPage
      title="Toast"
      description="A succinct message that appears temporarily at the corner of the window."
      hero={{
        id: "demo",
        demo: "toast/demo",
        source: demoSrc,
        height: 300,
        preview: <button className="h-9 rounded-md border bg-background px-4 text-sm font-medium">Show Toast</button>,
      }}
      usage={`import "github.com/mingslife/shadcn-mygo/components"

// Once in the view:
components.ToastHost(c)

// From any event:
components.ToastShow(c, "Scheduled", "Friday, February 10 at 5:57 PM")`}
      api={[
        {
          name: "Host",
          description: <>Renders the window&apos;s toasts at the bottom right; call once per view. Toasts auto-dismiss after 4s; hovering pauses the timer.</>,
          rows: [],
        },
        { name: "Show", rows: [["title", "string", "—"], ["description", "string", "—"]] },
      ]}
      prev={{ title: "Textarea", to: "/docs/components/textarea" }}
      next={{ title: "Toggle", to: "/docs/components/toggle" }}
    />
  )
}