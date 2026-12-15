import { ComponentPage } from "@/components/component-page"
import demoSrc from "@catalog/calendar/demos.go?raw"

export function CalendarPage() {
  return (
    <ComponentPage
      title="Calendar"
      description="A date field component that allows users to enter and edit dates."
      hero={{
        id: "demo",
        demo: "calendar/demo",
        source: demoSrc,
        height: 440,
        preview: (
          <div className="w-64 rounded-lg border p-2 text-sm">
            <p className="mb-2 px-2 font-medium">December 2026</p>
            <div className="grid grid-cols-7 gap-1 text-center text-xs text-muted-foreground">
              {["S", "M", "T", "W", "T", "F", "S"].map((d, i) => <span key={i}>{d}</span>)}
              {Array.from({ length: 14 }).map((_, i) => (
                <span key={i} className={"rounded py-1 " + (i === 13 ? "bg-primary text-primary-foreground" : "")}>{i + 1}</span>
              ))}
            </div>
          </div>
        ),
      }}
      usage={`import "github.com/mingslife/shadcn-mygo/components"

date := time.Now()
components.Calendar(c, &date, components.CalendarProps{Title: "Date"})`}
      api={[
        {
          name: "Calendar",
          description: (
            <>
              Wraps MyGo&apos;s <code>ui.Calendar</code>: clicks and arrow keys choose a day, Page Up/Down move
              by months. <code>Changed</code> reports a new date.
            </>
          ),
          rows: [["date", "*time.Time", "—"], ["Title", "string", '""']],
        },
      ]}
      prev={{ title: "Button Group", to: "/docs/components/button-group" }}
      next={{ title: "Card", to: "/docs/components/card" }}
    />
  )
}