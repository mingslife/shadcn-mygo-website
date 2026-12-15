import { ComponentPage } from "@/components/component-page"
import demoSrc from "@catalog/datepicker/demos.go?raw"

export function DatePickerPage() {
  return (
    <ComponentPage
      title="Date Picker"
      description="A date picker with a calendar in a popover."
      hero={{
        id: "demo",
        demo: "date-picker/demo",
        source: demoSrc,
        // The demo keeps the trigger near the top, leaving the calendar that
        // opens below it room to show whole, six week rows included.
        height: 480,
        preview: (
          <button className="flex h-9 w-56 items-center gap-2 rounded-md border bg-background px-3 text-sm font-medium">
            <svg viewBox="0 0 24 24" className="size-4" fill="none" stroke="currentColor" strokeWidth="2"><path d="M8 2v4" /><path d="M16 2v4" /><rect width="18" height="18" x="3" y="4" rx="2" /><path d="M3 10h18" /></svg>
            Pick a date
          </button>
        ),
      }}
      usage={`import "github.com/mingslife/shadcn-mygo/components"

var open bool
var date time.Time
components.DatePicker(c, &date, &open, components.DatePickerProps{Placeholder: "Pick a date"})`}
      api={[
        {
          name: "Picker",
          description: (
            <>
              Composes Button + Popover + Calendar: choosing a day sets <code>*date</code> and closes
              the popover.
            </>
          ),
          rows: [
            ["date", "*time.Time", "—"],
            ["open", "*bool", "—"],
            ["Placeholder", "string", "Pick a date"],
          ],
        },
      ]}
      prev={{ title: "Data Table", to: "/docs/components/data-table" }}
      next={{ title: "Dialog", to: "/docs/components/dialog" }}
    />
  )
}