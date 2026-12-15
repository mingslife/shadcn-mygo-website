import { ComponentPage } from "@/components/component-page"
import demoSrc from "@catalog/typography/demos.go?raw"

export function TypographyPage() {
  return (
    <ComponentPage
      title="Typography"
      description="Styles for headings, paragraphs and inline text."
      hero={{
        id: "demo",
        demo: "typography/demo",
        source: demoSrc,
        height: 380,
        preview: (
          <div className="w-[480px] space-y-4">
            <h1 className="text-4xl font-extrabold tracking-tight">The art of simplicity</h1>
            <p className="text-xl text-muted-foreground">Design is not just what it looks like. Design is how it works.</p>
            <p className="text-base">Good design is as little design as possible.</p>
            <blockquote className="border-l-2 pl-4 italic">Simplicity is the ultimate sophistication.</blockquote>
          </div>
        ),
      }}
      usage={`import "github.com/mingslife/shadcn-mygo/components"

components.H1(c, "The art of simplicity")
components.P(c, "Good design is as little design as possible.")
components.Muted(c, "Enter your email address.")`}
      sections={[
        {
          id: "headings",
          title: "Headings",
          demo: "typography/headings",
          source: demoSrc,
          height: 340,
          preview: (
            <div className="space-y-3">
              <p className="text-4xl font-extrabold">Heading 1</p>
              <p className="text-3xl font-semibold">Heading 2</p>
              <p className="text-2xl font-semibold">Heading 3</p>
              <p className="text-xl font-semibold">Heading 4</p>
              <p className="text-lg font-semibold">Heading 5</p>
              <p className="text-base font-semibold">Heading 6</p>
            </div>
          ),
        },
        {
          id: "text",
          title: "Text styles",
          demo: "typography/text",
          source: demoSrc,
          preview: (
            <div className="space-y-2">
              <p className="text-lg font-semibold">Large text</p>
              <p className="text-base">Default paragraph text</p>
              <p className="text-sm font-medium">Small text</p>
              <p className="text-sm text-muted-foreground">Muted text</p>
            </div>
          ),
        },
      ]}
      api={[
        {
          name: "Functions",
          description: <>H1–H6, P, Lead, Large, Small, Muted, InlineCode, Blockquote — each draws a styled text element.</>,
          rows: [],
        },
      ]}
      prev={{ title: "Trace", to: "/docs/components/trace" }}
      next={{ title: "Introduction", to: "/docs" }}
    />
  )
}