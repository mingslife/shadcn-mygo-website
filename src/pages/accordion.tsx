import { ComponentPage } from "@/components/component-page"
import demoSrc from "@catalog/accordion/demos.go?raw"

export function AccordionPage() {
  return (
    <ComponentPage
      title="Accordion"
      description="A vertically stacked set of interactive headings that each reveal a section of content."
      hero={{
        id: "demo",
        demo: "accordion/demo",
        source: demoSrc,
        height: 320,
        preview: (
          <div className="w-[512px] divide-y text-sm">
            <div className="py-2.5 font-medium">What are your shipping options?</div>
            <div className="py-2.5 font-medium">What is your return policy?</div>
            <div className="py-2.5 font-medium">How can I contact customer support?</div>
          </div>
        ),
      }}
      usage={`import "github.com/mingslife/shadcn-mygo/components"

var shipping, returns bool
components.Accordion(c, []components.AccordionItem{
    {Title: "What are your shipping options?", Open: &shipping},
    {Title: "What is your return policy?", Open: &returns},
}, func(i int) { /* panel of section i */ })`}
      api={[
        {
          name: "Accordion",
          description: (
            <>
              Each <code>Item</code> owns its <code>Open</code> flag, so several sections may open at
              once (shadcn&apos;s <code>type=&quot;multiple&quot;</code>) — close others yourself for single-open.
            </>
          ),
          rows: [
            ["items", "[]Item", "—"],
            ["content", "func(i int)", "—"],
          ],
        },
      ]}
      prev={{ title: "Index", to: "/docs/components" }}
      next={{ title: "Alert", to: "/docs/components/alert" }}
    />
  )
}