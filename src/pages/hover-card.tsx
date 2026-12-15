import { ComponentPage } from "@/components/component-page"
import demoSrc from "@catalog/hovercard/demos.go?raw"

export function HoverCardPage() {
  return (
    <ComponentPage
      title="Hover Card"
      description="For sighted users to preview content behind a link on hover."
      hero={{
        id: "demo",
        demo: "hover-card/demo",
        source: demoSrc,
        height: 320,
        preview: <span className="flex size-8 items-center justify-center rounded-full bg-muted text-[13px] font-medium text-muted-foreground">SC</span>,
      }}
      usage={`import "github.com/mingslife/shadcn-mygo/components"

// The card opens as the pointer rests on the avatar, and goes a moment after
// it leaves both the avatar and the card.
var open bool
components.HoverCard(c, anchor, &open, components.HoverCardProps{}, func() {
    // preview
})`}
      api={[
        {
          name: "Card",
          description: (
            <>
              Opens while the pointer is on <code>trigger</code> or the panel, and closes once it
              has left both for <code>CloseDelay</code>; both changes fade over 100 ms. No press is
              needed, and pressing outside closes it too.
            </>
          ),
          rows: [
            ["Width", "float32", "256"],
            ["CloseDelay", "time.Duration", "300ms"],
          ],
        },
      ]}
      prev={{ title: "Field", to: "/docs/components/field" }}
      next={{ title: "Input", to: "/docs/components/input" }}
    />
  )
}