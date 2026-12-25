import { useState } from "react"
import { BookOpenCheck, FileText, GitBranch, LoaderCircle, RotateCcw, Search } from "lucide-react"
import { CodeBlock } from "@/components/code-block"
import { ApiTable } from "@/components/component-page"
import { DocsPage, DocHeading, type TocItem } from "@/components/docs-page"
import { Example } from "@/components/example"
import { Callout } from "@/components/ui/callout"
import demoSrc from "@catalog/marker/demos.go?raw"

const toc: TocItem[] = [
  ["installation", "Installation"],
  ["usage", "Usage"],
  ["composition", "Composition"],
  ["features", "Features"],
  ["variants", "Variants"],
  ["status", "Status"],
  ["shimmer", "Shimmer"],
  ["separator", "Separator"],
  ["border", "Border"],
  ["with-icon", "With Icon"],
  ["links-and-buttons", "Links and Buttons"],
  ["accessibility", "Accessibility"],
  ["api-reference", "API Reference"],
]

function Row({ children, className = "" }: { children: React.ReactNode; className?: string }) {
  return <div className={`flex min-h-4 items-center gap-2 text-sm text-muted-foreground ${className}`}>{children}</div>
}

function Rule() {
  return <span className="mx-1 h-px min-w-0 flex-1 bg-border" />
}

function Sep({ children }: { children: React.ReactNode }) {
  return (
    <Row>
      <Rule />
      <span className="shrink-0">{children}</span>
      <Rule />
    </Row>
  )
}

function Spinner() {
  return <LoaderCircle aria-hidden className="size-4 shrink-0 animate-spin" />
}

function LinkButtonPreview() {
  const [message, setMessage] = useState("")
  return (
    <div className="flex w-full max-w-sm flex-col gap-8 py-12 text-sm text-muted-foreground [&_svg]:size-4 [&_svg]:shrink-0">
      <a href="#links-and-buttons" className="flex items-center gap-2 underline underline-offset-3 hover:text-foreground"><GitBranch aria-hidden />View the pull request</a>
      <button type="button" className="flex items-center gap-2 text-left hover:text-foreground" onClick={() => setMessage("You clicked the revert button")}><RotateCcw aria-hidden />Revert this change</button>
      {message && <span role="status">{message}</span>}
    </div>
  )
}

export function MarkerPage() {
  return (
    <DocsPage
      title="Marker"
      description="Displays an inline status, system note, bordered row, or labeled separator in a conversation."
      toc={toc}
      prev={{ title: "Label", to: "/docs/components/label" }}
      next={{ title: "Menubar", to: "/docs/components/menubar" }}
    >
      <Example
        id="demo"
        demo="marker/demo"
        source={demoSrc}
        height={300}
        scroll
        preview={
          <div className="flex w-full max-w-sm flex-col gap-8 py-12 [&_svg]:size-4 [&_svg]:shrink-0">
            <Row><GitBranch />Switched to a new branch</Row>
            <Row><Spinner /><span className="animate-pulse">Thinking...</span></Row>
            <Sep>Conversation compacted</Sep>
            <Row><Search />Explored 4 files</Row>
          </div>
        }
      />
      <p>
        The <code>Marker</code> component displays inline conversation markers such as status updates, system notes,
        bordered rows, and labeled separators. Compose it with <a href="/docs/components/message">Message</a> in a
        conversation thread.
      </p>

      <DocHeading id="installation">Installation</DocHeading>
      <CodeBlock lang="bash" code="go get github.com/mingslife/shadcn-mygo" />

      <DocHeading id="usage">Usage</DocHeading>
      <CodeBlock lang="go" code={`import "github.com/mingslife/shadcn-mygo/components"`} />
      <CodeBlock
        lang="go"
        code={`components.Marker(components.MarkerDefault, func() {
    components.MarkerIcon(checkIcon)
    components.MarkerContent("Explored 4 files")
})`}
      />

      <DocHeading id="composition">Composition</DocHeading>
      <p>Use the following composition to build a marker:</p>
      <CodeBlock
        lang="text"
        code={`components.Marker / MarkerWith
├── components.MarkerIcon
└── components.MarkerContent / MarkerContentWith`}
      />

      <DocHeading id="features">Features</DocHeading>
      <ul>
        <li>Inline marker, bordered row, and labeled separator variants</li>
        <li>Decorative icon slot that is hidden from assistive tech</li>
        <li>Link and button markers through <code>Href</code> and <code>Button</code></li>
        <li>Pairs with the shimmer effect for streaming status text</li>
      </ul>

      <DocHeading id="variants">Variants</DocHeading>
      <p>
        Use <code>Variant</code> to switch between an inline marker, bordered row, and labeled separator.
      </p>
      <Example
        id="variants-example"
        demo="marker/variants"
        source={demoSrc}
        height={260}
        scroll
        preview={
          <div className="flex w-full max-w-sm flex-col gap-8 py-12">
            <Row>A default marker for inline notes.</Row>
            <Sep>A separator marker</Sep>
            <Row className="border-b border-border pb-2">A border marker for row boundaries.</Row>
          </div>
        }
      />
      <div className="not-typeset overflow-x-auto" data-not-typeset>
        <table className="w-full text-sm">
          <thead>
            <tr className="border-b text-left">
              <th className="py-2 pe-4 font-medium">Variant</th>
              <th className="py-2 font-medium">Description</th>
            </tr>
          </thead>
          <tbody>
            <tr className="border-b">
              <td className="py-2 pe-4 font-mono text-[13px]">MarkerDefault</td>
              <td className="py-2 text-muted-foreground">An inline marker for status, notes, and actions.</td>
            </tr>
            <tr className="border-b">
              <td className="py-2 pe-4 font-mono text-[13px]">MarkerBorder</td>
              <td className="py-2 text-muted-foreground">A default marker with a bottom border under the row.</td>
            </tr>
            <tr>
              <td className="py-2 pe-4 font-mono text-[13px]">MarkerSeparator</td>
              <td className="py-2 text-muted-foreground">A centered label with divider lines on each side.</td>
            </tr>
          </tbody>
        </table>
      </div>

      <DocHeading id="status">Status</DocHeading>
      <p>
        Set <code>Status</code> and include a <a href="/docs/components/spinner">Spinner</a> for streaming or in-progress
        markers so updates are announced.
      </p>
      <Example
        id="status-example"
        demo="marker/status"
        source={demoSrc}
        height={220}
        scroll
        preview={
          <div className="flex w-full max-w-sm flex-col gap-8 py-12">
            <Row><Spinner />Compacting conversation</Row>
            <Sep><span className="flex items-center gap-2"><Spinner />Running tests</span></Sep>
          </div>
        }
      />

      <DocHeading id="shimmer">Shimmer</DocHeading>
      <p>
        Set <code>Shimmer</code> on <code>MarkerContentWith</code> for an animated streaming-text effect.
      </p>
      <Example
        id="shimmer-example"
        demo="marker/shimmer"
        source={demoSrc}
        height={220}
        scroll
        preview={
          <div className="flex w-full max-w-sm flex-col gap-8 py-12">
            <Row><span className="animate-pulse">Thinking...</span></Row>
            <Sep><span className="animate-pulse">Reading 4 files</span></Sep>
          </div>
        }
      />

      <DocHeading id="separator">Separator</DocHeading>
      <p>
        Use the <code>MarkerSeparator</code> variant for labeled dividers, such as dates or section breaks, in a
        conversation.
      </p>
      <Example
        id="separator-example"
        demo="marker/separator"
        source={demoSrc}
        height={260}
        scroll
        preview={
          <div className="flex w-full max-w-sm flex-col gap-8 py-12">
            <Sep>Today</Sep>
            <Sep>Worked for 42s</Sep>
            <Sep>Conversation compacted</Sep>
          </div>
        }
      />

      <DocHeading id="border">Border</DocHeading>
      <p>
        Use the <code>MarkerBorder</code> variant for status rows that should keep the default marker alignment while
        separating the next row.
      </p>
      <Example
        id="border-example"
        demo="marker/border"
        source={demoSrc}
        height={280}
        scroll
        preview={
          <div className="flex w-full max-w-sm flex-col gap-3 py-12 [&_svg]:size-4 [&_svg]:shrink-0">
            <Row className="border-b border-border pb-2"><GitBranch />Switched to release-candidate</Row>
            <Row className="border-b border-border pb-2"><Search />Reviewed 8 related files</Row>
            <Row className="border-b border-border pb-2"><FileText />Opened implementation notes</Row>
          </div>
        }
      />

      <DocHeading id="with-icon">With Icon</DocHeading>
      <p>
        Use <code>MarkerIcon</code> to render an icon alongside the content. Set <code>Column</code> to stack the icon
        above the content.
      </p>
      <Example
        id="icon-example"
        demo="marker/icon"
        source={demoSrc}
        height={300}
        scroll
        preview={
          <div className="flex w-full max-w-sm flex-col gap-12 py-12 [&_svg]:size-4 [&_svg]:shrink-0">
            <Row><GitBranch />Switched to a new branch</Row>
            <Sep><span className="flex items-center gap-2"><Search />Explored 4 files</span></Sep>
            <div className="flex flex-col items-center gap-2 text-sm text-muted-foreground">
              <BookOpenCheck />
              Syncing completed
            </div>
          </div>
        }
      />

      <DocHeading id="links-and-buttons">Links and Buttons</DocHeading>
      <p>
        Turn a marker into a link or button with <code>Href</code> or <code>Button</code> on <code>MarkerWith</code>.
      </p>
      <Example
        id="link-button-example"
        demo="marker/link-button"
        source={demoSrc}
        height={220}
        scroll
        preview={<LinkButtonPreview />}
      />
      <CodeBlock
        lang="go"
        code={`components.MarkerWith(components.MarkerProps{Href: "#"}, func() {
    components.MarkerContent("View the pull request")
})`}
      />

      <DocHeading id="accessibility">Accessibility</DocHeading>
      <p>
        <code>Marker</code> is presentational by default. The correct semantics depend on how you use it, so choose the
        role based on intent rather than relying on a single default.
      </p>

      <h3>Status and Progress</h3>
      <p>
        For streaming or progress markers such as "Thinking..." or a running tool, set <code>Status</code> so assistive
        tech announces the update as it appears.
      </p>

      <h3>Labeled Separators</h3>
      <p>
        A separator that carries text, such as a date or a section label, needs no role. The divider lines are
        decorative, and the text is announced as ordinary content.
      </p>
      <Callout>
        <strong>Note:</strong> Do not give a labeled divider the separator role. A separator takes its accessible name
        from a label, not from its text, so the visible label would not be announced.
      </Callout>

      <h3>Bordered Markers</h3>
      <p>
        A bordered marker keeps the same semantics as the default marker. The bottom border is decorative, so choose{" "}
        <code>Status</code>, <code>Href</code>, or no role based on the marker's purpose.
      </p>

      <h3>Decorative Icons</h3>
      <p>
        <code>MarkerIcon</code> is decorative and hidden from assistive tech, so the adjacent{" "}
        <code>MarkerContent</code> carries the meaning. For an icon-only marker, set <code>Label</code> so it is not
        announced as empty.
      </p>

      <h3>Interactive Markers</h3>
      <p>
        When a marker links or triggers an action, use <code>Href</code> or <code>Button</code> so it is focusable and
        exposes the correct role. The accessible name comes from the marker text.
      </p>

      <DocHeading id="api-reference">API Reference</DocHeading>
      <h3>Marker / MarkerWith</h3>
      <p>
        <code>Marker(v MarkerVariant, content func()) ui.Element</code> draws the row;{" "}
        <code>MarkerWith(MarkerProps, content)</code> adds the props below.
      </p>
      <ApiTable
        rows={[
          ["Variant", "MarkerDefault | MarkerBorder | MarkerSeparator", "MarkerDefault"],
          ["Status", "bool", "false"],
          ["Href", "string", `""`],
          ["Button", "bool", "false"],
          ["Column", "bool", "false"],
          ["Label", "string", `""`],
        ]}
      />
      <h3>MarkerIcon</h3>
      <p>
        <code>MarkerIcon(svg *ui.SVG) ui.Element</code> draws the decorative 16px glyph, hidden from assistive tech.
      </p>
      <h3>MarkerContent / MarkerContentWith</h3>
      <p>
        <code>MarkerContent(text string) ui.Element</code> draws the muted note;{" "}
        <code>MarkerContentWith(text, MarkerContentProps)</code> adds <code>Shimmer</code> for streaming text.
      </p>
      <ApiTable rows={[["Shimmer", "bool", "false"]]} />
    </DocsPage>
  )
}