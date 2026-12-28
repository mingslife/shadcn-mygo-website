import { Link } from "react-router-dom"
import {
  DocsPage,
  DocHeading,
  type TocItem,
} from "@/components/docs-page"
import {
  Accordion,
  AccordionContent,
  AccordionItem,
  AccordionTrigger,
} from "@/components/ui/accordion"

const toc: TocItem[] = [
  ["port", "A Port of shadcn/ui"],
  ["open-code", "Open Code"],
  ["composition", "Composition"],
  ["theming", "Semantic Tokens"],
  ["components", "Components"],
]

export function IntroductionPage() {
  return (
    <DocsPage
      title="Introduction"
      description="shadcn-mygo is an open-source port of shadcn/ui to Go, drawn natively by MyGo. Same components, same design language, same tokens — no HTML, no JavaScript, no webview."
      toc={toc}
      prev={{ title: "Typography", to: "/docs/components/typography" }}
      next={{ title: "Installation", to: "/docs/installation" }}
    >
      <p>
        <strong>
          This is not only a component library, but also a way to build your component library.
        </strong>
      </p>

      <p>
        <strong>shadcn-mygo is the open-source MyGo port of shadcn/ui.</strong> It brings
        shadcn/ui&apos;s components and design language to Go: every component follows the{" "}
        <code>new-york-v4</code> design — the same variants, sizes, spacing and semantic tokens —
        and is written in plain Go for{" "}
        <a href="https://github.com/egoist/mygo" target="_blank" rel="noreferrer">
          MyGo
        </a>
        &apos;s native UI.
      </p>

      <p>
        shadcn/ui is a collection of beautifully designed components distributed as open code for
        React and Tailwind CSS. shadcn-mygo keeps that design and its component model, but draws
        everything on the GPU through MyGo instead of the DOM: no HTML, no CSS, no JavaScript and
        no webview.
      </p>

      <DocHeading id="port">A Port of shadcn/ui</DocHeading>
      <p>
        The port is faithful where it matters — the design, the tokens, and how you compose
        components — and idiomatic where it has to be, following Go and MyGo conventions:
      </p>
      <ul>
        <li>
          <strong>Same design language:</strong> components are ported from shadcn/ui&apos;s{" "}
          <code>new-york-v4</code> style, with matching variants, sizes, radii and spacing.
        </li>
        <li>
          <strong>Same semantics:</strong> colors come from shadcn&apos;s OKLCH CSS variables,
          converted to <code>s.Color</code> by the <code>theme</code> package. Light and dark
          token sets follow the system appearance automatically.
        </li>
        <li>
          <strong>Native rendering:</strong> MyGo paints every component on the GPU — widgets,
          overlays, backdrop blur, animations — with no browser engine involved.
        </li>
        <li>
          <strong>Signal-based API:</strong> a component is an ordinary Go function taking a props
          struct and pointers to your state signals (<code>*ui.Signal[T]</code>). Events are hooks on
          the returned element (<code>OnClick</code>), and views rebuild reactively with{" "}
          <code>ui.Dynamic</code>, <code>ui.Show</code>, and <code>ui.For</code>.
        </li>
        <li>
          <strong>Everywhere MyGo runs:</strong> macOS, Linux, Windows, iOS, Android, and the
          browser through WebAssembly.
        </li>
      </ul>

      <Accordion type="single" collapsible className="not-typeset">
        <AccordionItem value="faq-1" className="border-none">
          <AccordionTrigger>I already know shadcn/ui. What changes?</AccordionTrigger>
          <AccordionContent className="flex flex-col gap-4">
            <p>
              Component names and props carry over: <code>Button</code> becomes{" "}
              <code>components.Button</code>, <code>ButtonProps</code> becomes{" "}
              <code>components.ButtonProps</code>, variants become constants like{" "}
              <code>components.ButtonOutline</code>.
            </p>
            <p>
              What changes is how state and events work. There is no component state and no
              callbacks: you keep state in your own <code>ui.Signal</code> values and pass pointers to
              controls that edit them, attach <code>OnClick</code> handlers to elements, and wrap
              signal readers in <code>ui.Dynamic</code> so they rebuild when a signal changes.
            </p>
          </AccordionContent>
        </AccordionItem>
      </Accordion>

      <DocHeading id="open-code">Open Code</DocHeading>
      <p>
        shadcn-mygo hands you the actual component code. Every component is a small Go package
        under <code>components/</code> — you can read exactly how it is built, change its defaults,
        or vendor it into your app and customize it freely.
      </p>
      <ul>
        <li>
          <strong>Full transparency:</strong> layout, colors and interactions are plain Go code,
          not styles overriding an opaque library.
        </li>
        <li>
          <strong>Easy customization:</strong> modify a component package, or wrap it in your own
          function, without fighting cascade or specificity. The{" "}
          <Link to="/docs/installation">CLI</Link> can copy a component and its dependencies
          straight into your project&apos;s <code>pkg/</code> directory to edit.
        </li>
        <li>
          <strong>Two import styles:</strong> import the single <code>components</code> facade to
          get everything from one path, or import per-component packages when you want aliased
          calls such as <code>button.Button</code> — they are the same functions and types.
        </li>
        <li>
          <strong>AI-friendly:</strong> open, consistent Go code is easy for models to read,
          understand and extend.
        </li>
      </ul>

      <DocHeading id="composition">Composition</DocHeading>
      <p>
        Every component in shadcn-mygo follows the same composable shape as its shadcn/ui
        counterpart. Container components take a closure for their children, so you assemble
        interfaces from the same building blocks as on the web:
      </p>
      <ul>
        <li>
          <strong>Predictable APIs:</strong> props structs for configuration, signals for bound
          state, closures for content — consistent across all components.
        </li>
        <li>
          <strong>Slots and parts:</strong> <code>CardHeader</code>, <code>DialogFooter</code>,{" "}
          <code>SidebarItem</code>, <code>TableHeaderCell</code> and friends mirror shadcn/ui&apos;s
          named parts.
        </li>
        <li>
          <strong>Built on MyGo primitives:</strong> focus handling, overlays, scrolling and
          animation come from MyGo, so shadcn-mygo and your own UI share one runtime.
        </li>
      </ul>

      <DocHeading id="theming">Semantic Tokens</DocHeading>
      <p>
        shadcn-mygo preserves shadcn/ui&apos;s semantic token design. The <code>theme</code>{" "}
        package carries shadcn&apos;s OKLCH variables — <code>background</code>,{" "}
        <code>foreground</code>, <code>primary</code>, <code>muted</code>, <code>border</code>,{" "}
        <code>ring</code>, chart colors and the radius scale — as light and dark token sets.
      </p>
      <p>
        Call <code>theme.Apply()</code> once at the top of your view and components pick up the
        active tokens automatically. Read them anywhere with <code>theme.TokensOf()</code>, or
        override individual tokens to match your design system. Until you change them, you get
        shadcn&apos;s carefully chosen defaults out of the box.
      </p>

      <DocHeading id="components">Components</DocHeading>
      <p>
        shadcn-mygo covers shadcn/ui&apos;s catalog — from buttons, forms and dialogs to sidebars,
        tables, charts, chat bubbles and message scrollers — each with a runnable Go demo that you
        can preview in the browser and run natively from the catalog.
      </p>
      <p>
        Most components ship with pixel tests built on <code>ui.Tester</code>, covering layout,
        colors and interaction, so the port stays visually faithful to shadcn/ui as MyGo evolves.
      </p>
    </DocsPage>
  )
}
