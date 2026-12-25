import { CodeBlock } from "@/components/code-block"
import { ApiTable } from "@/components/component-page"
import { DocsPage, DocHeading, type TocItem } from "@/components/docs-page"
import { Example } from "@/components/example"
import demoSrc from "@catalog/accordion/demos.go?raw"
import basicSrc from "@catalog/accordion/basic.go?raw"
import multipleSrc from "@catalog/accordion/multiple.go?raw"
import disabledSrc from "@catalog/accordion/disabled.go?raw"
import bordersSrc from "@catalog/accordion/borders.go?raw"
import cardSrc from "@catalog/accordion/card.go?raw"
import rtlSrc from "@catalog/accordion/rtl.go?raw"

const toc: TocItem[] = [
  ["installation", "Installation"],
  ["usage", "Usage"],
  ["composition", "Composition"],
  ["basic", "Basic"],
  ["multiple", "Multiple"],
  ["disabled", "Disabled"],
  ["borders", "Borders"],
  ["card", "Card"],
  ["rtl", "RTL"],
  ["api-reference", "API Reference"],
]

export function AccordionPage() {
  return (
    <DocsPage
      title="Accordion"
      description="A vertically stacked set of interactive headings that each reveal a section of content."
      toc={toc}
      prev={{ title: "Index", to: "/docs/components" }}
      next={{ title: "Alert", to: "/docs/components/alert" }}
    >
      <Example
        id="demo"
        demo="accordion/demo"
        source={demoSrc}
        height={320}
      />

      <DocHeading id="installation">Installation</DocHeading>
      <CodeBlock lang="bash" code="go get github.com/mingslife/shadcn-mygo" />

      <DocHeading id="usage">Usage</DocHeading>
      <CodeBlock
        lang="go"
        code={`import "github.com/mingslife/shadcn-mygo/components"`}
      />
      <CodeBlock
        lang="go"
        code={`shipping, returns := ui.NewSignal(true), ui.NewSignal(false)
components.Accordion([]components.AccordionItem{
    {Title: "What are your shipping options?", Open: shipping},
    {Title: "What is your return policy?", Open: returns},
}, func(i int) { /* panel of section i */ })`}
      />

      <DocHeading id="composition">Composition</DocHeading>
      <p>
        Use the following composition to build an <code>Accordion</code>:
      </p>
      <CodeBlock
        lang="text"
        code={`components.Accordion
├── AccordionItem (Title, Open, Disabled)
│   ├── Trigger
│   └── Panel (content func)
└── AccordionItem (Title, Open, Disabled)
    ├── Trigger
    └── Panel (content func)`}
      />

      <DocHeading id="basic">Basic</DocHeading>
      <p>
        A basic accordion that shows one item at a time. The first item is open by default.
      </p>
      <Example
        id="basic-example"
        demo="accordion/basic"
        source={basicSrc}
        height={320}
        align="start"
      />

      <DocHeading id="multiple">Multiple</DocHeading>
      <p>
        Each item owns its <code>Open</code> signal, so multiple items can be open at the same
        time.
      </p>
      <Example
        id="multiple-example"
        demo="accordion/multiple"
        source={multipleSrc}
        height={420}
        align="start"
      />

      <DocHeading id="disabled">Disabled</DocHeading>
      <p>Prevent an individual item from opening.</p>
      <Example
        id="disabled-example"
        demo="accordion/disabled"
        source={disabledSrc}
        height={320}
        align="start"
      />

      <DocHeading id="borders">Borders</DocHeading>
      <p>
        Wrap the <code>Accordion</code> in a bordered, rounded container to add borders to the
        items.
      </p>
      <Example
        id="borders-example"
        demo="accordion/borders"
        source={bordersSrc}
        height={320}
        align="start"
      />

      <DocHeading id="card">Card</DocHeading>
      <p>
        Wrap the <code>Accordion</code> in a <code>Card</code> component.
      </p>
      <Example
        id="card-example"
        demo="accordion/card"
        source={cardSrc}
        height={435}
        align="start"
      />

      <DocHeading id="rtl">RTL</DocHeading>
      <p>
        Wrap the <code>Accordion</code> in{" "}
        <code>components.DirectionProvider</code> with{" "}
        <code>components.DirectionRightToLeft</code> to lay it out right to left.
      </p>
      <Example
        id="rtl-example"
        demo="accordion/rtl"
        source={rtlSrc}
        height={320}
        align="start"
      />

      <DocHeading id="api-reference">API Reference</DocHeading>
      <p>
        Each <code>Item</code> owns its <code>Open</code> signal, so several sections may open at
        once (shadcn&apos;s <code>type=&quot;multiple&quot;</code>);{" "}
        <code>components.AccordionSingle</code> keeps one section open at a time, closing the
        others as one opens.
      </p>
      <ApiTable
        rows={[
          ["items", "[]Item", "—"],
          ["content", "func(i int)", "—"],
        ]}
      />
      <h3>Item</h3>
      <p>
        Set <code>Disabled: true</code> to keep a section inert: its trigger takes no input or
        focus, reads as disabled to assistive technology, and dims.
      </p>
      <ApiTable
        rows={[
          ["Title", "string", '—'],
          ["Open", "*ui.Signal[bool]", "—"],
          ["Disabled", "bool", "false"],
        ]}
      />
    </DocsPage>
  )
}
