import { CodeBlock } from "@/components/code-block"
import { DocsPage, DocHeading, type TocItem } from "@/components/docs-page"
import { Example } from "@/components/example"
import demoSrc from "@catalog/spinner/demos.go?raw"

const toc: TocItem[] = [
  ["installation", "Installation"],
  ["usage", "Usage"],
  ["customization", "Customization"],
  ["size", "Size"],
  ["button", "Button"],
  ["badge", "Badge"],
  ["input-group", "Input Group"],
  ["empty", "Empty"],
  ["rtl", "RTL"],
]

export function SpinnerPage() {
  return (
    <DocsPage
      title="Spinner"
      description="An indicator that can be used to show a loading state."
      toc={toc}
      prev={{ title: "Slider", to: "/docs/components/slider" }}
      next={{ title: "Switch", to: "/docs/components/switch" }}
    >
      <Example id="demo" demo="spinner/demo" source={demoSrc} />

      <DocHeading id="installation">Installation</DocHeading>
      <CodeBlock lang="bash" code="go get github.com/mingslife/shadcn-mygo" />

      <DocHeading id="usage">Usage</DocHeading>
      <CodeBlock lang="go" code={`import "github.com/mingslife/shadcn-mygo/components"`} />
      <CodeBlock lang="go" code={`components.Spinner()`} />

      <DocHeading id="customization">Customization</DocHeading>
      <p>
        Replace the default spinner icon with any other glyph by passing it to <code>SpinnerWith</code>.
      </p>
      <Example
        id="custom-example"
        demo="spinner/custom"
        source={demoSrc}
      />

      <DocHeading id="size">Size</DocHeading>
      <p>
        Set <code>FontSize</code> to change the size of the spinner.
      </p>
      <Example
        id="size-example"
        demo="spinner/size"
        source={demoSrc}
      />

      <DocHeading id="button">Button</DocHeading>
      <p>
        Set <code>Spinner</code> on a button to indicate a loading state; <code>SpinnerEnd</code> places it after the
        label.
      </p>
      <Example
        id="button-example"
        demo="spinner/button"
        source={demoSrc}
        height={320}
      />

      <DocHeading id="badge">Badge</DocHeading>
      <p>
        Set <code>Spinner</code> on a badge to indicate a loading state; <code>SpinnerEnd</code> places it after the
        label.
      </p>
      <Example
        id="badge-example"
        demo="spinner/badge"
        source={demoSrc}
      />

      <DocHeading id="input-group">Input Group</DocHeading>
      <p>
        Place a spinner in an <code>End</code> or <code>BlockEnd</code> addon.
      </p>
      <Example
        id="input-group-example"
        demo="spinner/input-group"
        source={demoSrc}
        height={320}
      />

      <DocHeading id="empty">Empty</DocHeading>
      <p>
        Place a spinner in the <code>EmptyMedia</code> slot to show a processing state.
      </p>
      <Example
        id="empty-example"
        demo="spinner/empty"
        source={demoSrc}
        height={360}
      />

      <DocHeading id="rtl">RTL</DocHeading>
      <p>
        Wrap the content in <code>DirectionProvider</code> with <code>DirectionRightToLeft</code> for RTL support.
      </p>
      <Example id="rtl-example" demo="spinner/rtl" source={demoSrc} />
    </DocsPage>
  )
}