import { ComponentPage } from "@/components/component-page"
import demoSrc from "@catalog/message/demos.go?raw"

export function MessagePage() {
  return (
    <ComponentPage
      title="Message"
      description="A chat row of an avatar and a column of bubbles, with a header and footer, aligned to either side."
      hero={{
        id: "demo",
        demo: "message/demo",
        source: demoSrc,
        height: 360,
        preview: (
          <div className="flex w-96 flex-col gap-3 text-sm">
            <div className="flex items-end gap-2">
              <span className="flex size-8 items-center justify-center rounded-full bg-muted text-xs">PD</span>
              <div>
                <p className="px-3 text-xs text-muted-foreground">Pedro Duarte · 10:24</p>
                <p className="mt-1 w-fit rounded-xl bg-muted px-3 py-2">Hey, are we still on for lunch?</p>
              </div>
            </div>
            <div className="flex flex-row-reverse items-end gap-2">
              <span className="flex size-8 items-center justify-center rounded-full bg-muted text-xs">CT</span>
              <p className="w-fit rounded-xl bg-primary px-3 py-2 text-primary-foreground">Yes! Noon works.</p>
            </div>
          </div>
        ),
      }}
      usage={`import "github.com/mingslife/shadcn-mygo/components"

components.MessageGroup(c, func() {
    components.Message(c, components.MessageStart,
        func() { components.MessageAvatar(c, "PD") },
        func() {
            components.MessageContent(c, components.MessageStart, func() {
                components.MessageHeader(c, "Pedro Duarte · 10:24")
                components.Bubble(c, components.BubbleProps{Variant: components.BubbleMuted}, "Hey!")
                components.MessageFooter(c, "Seen")
            })
        })
})`}
      api={[
        {
          name: "Message, Group",
          description: (
            <>
              The row of avatar and content, reversed for End; Group stacks the rows 8 apart. The
              avatar may be nil.
            </>
          ),
          rows: [
            ["a", "Align", "Start"],
            ["avatar", "func()", "nil"],
            ["content", "func()", "—"],
          ],
        },
        {
          name: "Avatar, Content, Header, Footer",
          description: (
            <>
              The round 32 muted initials at the row&apos;s foot; the column of bubbles 10 apart,
              aligned to the side; and the small muted lines above and below.
            </>
          ),
          rows: [
            ["initials", "string", "—"],
            ["text", "string", "—"],
          ],
        },
      ]}
      prev={{ title: "Menubar", to: "/docs/components/menubar" }}
      next={{ title: "Message Scroller", to: "/docs/components/message-scroller" }}
    />
  )
}
