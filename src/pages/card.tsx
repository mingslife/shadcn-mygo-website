import { CodeBlock } from "@/components/code-block"
import { ApiTable } from "@/components/component-page"
import { DocsPage, DocHeading, type TocItem } from "@/components/docs-page"
import { Example } from "@/components/example"
import demoSrc from "@catalog/card/login.go?raw"
import smallSrc from "@catalog/card/small.go?raw"
import spacingSrc from "@catalog/card/spacing.go?raw"
import edgeSrc from "@catalog/card/edge.go?raw"
import imageSrc from "@catalog/card/image.go?raw"
import rtlSrc from "@catalog/card/rtl.go?raw"

const toc: TocItem[] = [
  ["installation", "Installation"],
  ["usage", "Usage"],
  ["composition", "Composition"],
  ["size", "Size"],
  ["spacing", "Spacing"],
  ["image", "Image"],
  ["rtl", "RTL"],
  ["api-reference", "API Reference"],
]

export function CardPage() {
  return (
    <DocsPage
      title="Card"
      description="Displays a card with header, content, and footer."
      toc={toc}
      prev={{ title: "Calendar", to: "/docs/components/calendar" }}
      next={{ title: "Carousel", to: "/docs/components/carousel" }}
    >
      <Example
        id="demo"
        demo="card/demo"
        source={demoSrc}
        height={480}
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
        code={`components.Card(func() {
    components.CardHeaderAction("Card Title", "Card Description", func() {
        components.Button("Card Action", components.ButtonProps{Variant: components.ButtonLink})
    })
    components.CardContent(func() { /* Card Content */ })
    components.CardFooter(func() { /* Card Footer */ })
})`}
      />

      <DocHeading id="composition">Composition</DocHeading>
      <p>
        Use the following composition to build a <code>Card</code>:
      </p>
      <CodeBlock
        lang="text"
        code={`components.Card
├── CardHeader (CardHeaderAction for the action)
│   ├── Title
│   ├── Description
│   └── Action (factory closure)
├── CardContent
└── CardFooter`}
      />

      <DocHeading id="size">Size</DocHeading>
      <p>
        Use <code>Small: true</code> in <code>components.CardProps</code> to set the size of
        the card to small. The small size variant uses smaller spacing.
      </p>
      <Example
        id="size-example"
        demo="card/small"
        source={smallSrc}
        height={384}
      />

      <DocHeading id="spacing">Spacing</DocHeading>
      <p>
        In addition to <code>Small</code>, set <code>Spacing</code> in{" "}
        <code>components.CardProps</code> to control the gap between sections and the inset
        of card parts, as the <code>--card-spacing</code> variable.
      </p>
      <Example
        id="spacing-example"
        demo="card/spacing"
        source={spacingSrc}
        height={544}
      />
      <p>
        Use <code>components.CardContentEdge</code> to make content go edge to edge while the
        other parts keep the card inset, as negative margins with{" "}
        <code>-mx-(--card-spacing)</code>.
      </p>
      <Example
        id="spacing-edge-example"
        demo="card/edge-to-edge"
        source={edgeSrc}
        height={384}
        scroll
      />

      <DocHeading id="image">Image</DocHeading>
      <p>Add an image before the card header to create a card with an image.</p>
      <Example
        id="image-example"
        demo="card/image"
        source={imageSrc}
        height={512}
      />

      <DocHeading id="rtl">RTL</DocHeading>
      <p>
        Wrap the card in <code>components.DirectionProvider</code> with{" "}
        <code>components.DirectionRightToLeft</code> to lay it out right to left.
      </p>
      <Example
        id="rtl-example"
        demo="card/rtl"
        source={rtlSrc}
        height={480}
      />

      <DocHeading id="api-reference">API Reference</DocHeading>
      <h3>Card</h3>
      <p>
        The root container; compose Header / Content / Footer inside the content closure.{" "}
        <code>CardWith</code> takes <code>components.CardProps</code>:
      </p>
      <ApiTable
        rows={[
          ["Small", "bool", "false"],
          ["Spacing", "float32", "0 (16, or 12 when Small)"],
        ]}
      />
      <h3>CardHeader / CardHeaderAction</h3>
      <p>The title, description and an optional action at the header&apos;s trailing edge.</p>
      <ApiTable
        rows={[
          ["title", "string", '""'],
          ["description", "string", '""'],
          ["action", "func()", "nil"],
        ]}
      />
      <h3>CardContent / CardContentEdge</h3>
      <p>
        The main body, inset to the card spacing; <code>CardContentEdge</code> drops the
        horizontal inset for edge-to-edge content.
      </p>
      <ApiTable rows={[["content", "func()", "—"]]} />
      <h3>CardFooter</h3>
      <p>
        Actions and secondary content at the bottom, muted and top-bordered; pass it last and
        drop the card&apos;s bottom padding with <code>CardWithFooter</code>.
      </p>
      <ApiTable rows={[["content", "func()", "—"]]} />
    </DocsPage>
  )
}
