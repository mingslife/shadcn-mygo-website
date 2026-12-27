import { CodeBlock } from "@/components/code-block"
import { DocsPage, DocHeading, type TocItem } from "@/components/docs-page"
import { Example } from "@/components/example"
import suggestionSrc from "@catalog/aielements/suggestion.go?raw"

const toc: TocItem[] = [
  ["installation", "Installation"],
  ["usage", "Usage"],
  ["scrolling", "Scrolling"],
]

export function AISuggestionPage() {
  return (
    <DocsPage
      title="Suggestion"
      description="A short prompt you can send to the agent in one click."
      toc={toc}
      prev={{ title: "Subagent", to: "/docs/ai-elements/subagent" }}
      next={{ title: "Task", to: "/docs/ai-elements/task" }}
    >
      <Example id="demo" demo="ai-elements/suggestion-demo" source={suggestionSrc} scroll height={400} />
      <p>
        Suggestion is a prompt you send without typing. Each one is a <a href="/docs/components/button">Button</a> with
        the prompt as its label. Put a row of them above the{" "}
        <a href="/docs/ai-elements/prompt-input">Prompt Input</a>.
      </p>

      <DocHeading id="installation">Installation</DocHeading>
      <p>
        Suggestion is built with the <a href="/docs/components/button">Button</a> component.
      </p>
      <CodeBlock lang="bash" code="go get github.com/mingslife/shadcn-mygo" />

      <DocHeading id="usage">Usage</DocHeading>
      <CodeBlock lang="go" code={`import "github.com/mingslife/shadcn-mygo/components"`} />
      <CodeBlock
        lang="go"
        code={`state := ui.NewScrollState()
row := ui.ScrollView().Style(
    s.Direction(s.Horizontal), s.Overflow(s.ScrollX), s.Width(s.Fill), s.Gap(8),
).Scrollbars(false)
row.TrackScroll(state)
row.Children(func() {
    for _, suggestion := range suggestions {
        suggestion := suggestion
        components.Button(suggestion, components.ButtonProps{
            Variant: components.ButtonOutline, Size: components.ButtonSizeSM,
        }).Style(s.NoShrink(true), s.Radius(999)).OnClick(func() { send(suggestion) })
    }
})
surface := theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Background })
reveal := func(distance float32) float32 {
    r := max(0, min(1, distance/96))
    return r * r * (3 - 2*r)
}
row.DrawOver(func(pt *ui.Painter, r ui.Rect) {
    // fade the edge that has more to show, as scroll-fade-x does
    w := min(0.12*r.W, 40)
    if fs := reveal(state.X()); fs > 0 {
        pt.FillGradient(ui.Rect{X: r.X, Y: r.Y, W: w * fs, H: r.H}, ui.LinearGradient{
            From: surface, To: surface.Alpha(0), Angle: 90,
        }, 0)
    }
    if fe := reveal(state.MaxX() - state.X()); fe > 0 {
        pt.FillGradient(ui.Rect{X: r.X + r.W - w*fe, Y: r.Y, W: w * fe, H: r.H}, ui.LinearGradient{
            From: surface.Alpha(0), To: surface, Angle: 90,
        }, 0)
    }
})`}
      />

      <DocHeading id="scrolling">Scrolling</DocHeading>
      <p>
        The row scrolls sideways when the suggestions do not fit. <code>Scrollbars(false)</code> keeps the scrollbar
        away, and <code>s.NoShrink(true)</code> keeps each label on one line. Like the docs&apos;{" "}
        <code>scroll-fade-x</code>, <code>DrawOver</code> fades the edge that has more to show, and the fade grows in as
        that edge scrolls 96px into view.
      </p>
    </DocsPage>
  )
}
