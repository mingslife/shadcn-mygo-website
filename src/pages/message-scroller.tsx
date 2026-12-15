import { ComponentPage } from "@/components/component-page"
import demoSrc from "@catalog/messagescroller/demos.go?raw"

export function MessageScrollerPage() {
  return (
    <ComponentPage
      title="Message Scroller"
      description="A chat feed that keeps its foot in view while you read the bottom, with a jump-back-down button."
      hero={{
        id: "demo",
        demo: "messagescroller/demo",
        source: demoSrc,
        height: 400,
        scroll: true,
        preview: (
          <div className="relative h-56 w-80 overflow-hidden rounded-lg border p-3 text-sm text-muted-foreground">
            <p>Message 9 — the feed keeps its foot in view.</p>
            <p>Message 10 — the feed keeps its foot in view.</p>
            <p>Message 11 — the feed keeps its foot in view.</p>
            <span className="absolute bottom-3 left-1/2 flex size-8 -translate-x-1/2 items-center justify-center rounded-full border bg-background shadow-sm">↓</span>
          </div>
        ),
      }}
      usage={`import "github.com/mingslife/shadcn-mygo/components"

var feed ui.ScrollState
// count is the message count (or any version of the content):
components.MessageScroller(c, &feed, len(messages), func() {
    for _, m := range messages {
        ui.Text(c, m).FontSize(14)
    }
})`}
      api={[
        {
          name: "Scroller",
          description: (
            <>
              The feed, filling its parent and tracking the scroll state. While the foot shows,
              growth glides the view down to keep it in view; scrolled up, the reader stays put and
              the round jump button appears, gliding back to the foot on a click.
            </>
          ),
          rows: [
            ["s", "*ui.ScrollState", "—"],
            ["count", "int", "—"],
            ["content", "func()", "—"],
          ],
        },
      ]}
      prev={{ title: "Message", to: "/docs/components/message" }}
      next={{ title: "Native Select", to: "/docs/components/native-select" }}
    />
  )
}
