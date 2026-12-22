import { Link } from "react-router-dom"
import { CodeBlock } from "@/components/code-block"
import { CodeCollapsible } from "@/components/code-collapsible"
import { Callout } from "@/components/ui/callout"
import { DocsPage, DocHeading, type TocItem } from "@/components/docs-page"

const toc: TocItem[] = [
  ["token-convention", "Token Convention"],
  ["theme-tokens", "Theme Tokens"],
  ["radius-scale", "Radius Scale"],
  ["adding-new-tokens", "Adding New Tokens"],
  ["base-colors", "Base Colors"],
  ["default-theme", "Default Theme"],
  ["without-tokens", "Without Tokens"],
]

const tokenRows: [string, string, string][] = [
  ["Background / Foreground", "The default app background and text color.", "The page shell, page sections, and default text."],
  ["Primary / PrimaryForeground", "High-emphasis actions and brand surfaces.", "Default `Button`, selected states, badges, and active accents."],
  ["Secondary / SecondaryForeground", "Lower-emphasis filled actions and supporting surfaces.", "Secondary buttons, secondary badges, and supporting UI."],
  ["Muted / MutedForeground", "Subtle surfaces and lower-emphasis content.", "Descriptions, placeholders, empty states, helper text, and subdued surfaces."],
  ["Accent / AccentForeground", "Interactive hover, focus, and active surfaces.", "Ghost buttons, menu highlight states, hovered rows, and selected items."],
  ["Destructive", "Destructive actions and error emphasis.", "Destructive buttons, invalid states, and destructive menu items."],
  ["Border", "Default borders and separators.", "Cards, menus, tables, separators, and layout dividers."],
  ["Input", "Form control borders and input surface treatment.", "`Input`, `Textarea`, `Select`, and outline-style controls."],
  ["Ring", "Focus rings and outlines.", "Buttons, inputs, checkboxes, menus, and other focusable controls."],
  ["Chart[0] ... Chart[4]", "The default chart palette.", "Charts and chart-driven dashboard blocks."],
  ["Sidebar", "The base sidebar surface.", "The `Sidebar` container and its default content."],
  ["Radius", "The base corner radius, in DIPs.", "Cards, inputs, buttons, popovers, and the derived corner offsets."],
]

const defaultThemeCode = `package theme

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Tokens are the shadcn semantic colors (neutral base color, new-york-v4),
// converted from the theme's oklch CSS variables. Radius is --radius in px;
// components use rounded-md = Radius-2.
//
// The colors of Light and Dark are concrete; those of TokensOf are pairs of
// them that follow the window's light or dark appearance at paint time.
type Tokens struct {
	Dark                           bool
	Background, Foreground         s.Color
	Card                           s.Color
	Popover                        s.Color
	Primary, PrimaryForeground     s.Color
	Secondary, SecondaryForeground s.Color
	Muted, MutedForeground         s.Color
	Accent, AccentForeground       s.Color
	Destructive                    s.Color
	Border, Input, Ring            s.Color
	// Sidebar is --sidebar: the column's own surface, off the content's.
	Sidebar s.Color
	// Chart holds --chart-1..5: the default series colors.
	Chart  [5]s.Color
	Radius float32
}

var lightTokens = Tokens{
	Background:          OKLCH(1, 0, 0),
	Foreground:          OKLCH(0.145, 0, 0),
	Card:                OKLCH(1, 0, 0),
	Popover:             OKLCH(1, 0, 0),
	Primary:             OKLCH(0.205, 0, 0),
	PrimaryForeground:   OKLCH(0.985, 0, 0),
	Secondary:           OKLCH(0.97, 0, 0),
	SecondaryForeground: OKLCH(0.205, 0, 0),
	Muted:               OKLCH(0.97, 0, 0),
	MutedForeground:     OKLCH(0.556, 0, 0),
	Accent:              OKLCH(0.97, 0, 0),
	AccentForeground:    OKLCH(0.205, 0, 0),
	Destructive:         OKLCH(0.577, 0.245, 27.325),
	Border:              OKLCH(0.922, 0, 0),
	Input:               OKLCH(0.922, 0, 0),
	Ring:                OKLCH(0.708, 0, 0),
	Sidebar:             OKLCH(0.985, 0, 0),
	Chart: [5]s.Color{
		OKLCH(0.646, 0.222, 41.116),
		OKLCH(0.6, 0.118, 184.704),
		OKLCH(0.398, 0.07, 227.392),
		OKLCH(0.828, 0.189, 84.429),
		OKLCH(0.769, 0.188, 70.08),
	},
	Radius: 10,
}

var darkTokens = Tokens{
	Dark:                true,
	Background:          OKLCH(0.145, 0, 0),
	Foreground:          OKLCH(0.985, 0, 0),
	Card:                OKLCH(0.205, 0, 0),
	Popover:             OKLCH(0.205, 0, 0),
	Primary:             OKLCH(0.922, 0, 0),
	PrimaryForeground:   OKLCH(0.205, 0, 0),
	Secondary:           OKLCH(0.269, 0, 0),
	SecondaryForeground: OKLCH(0.985, 0, 0),
	Muted:               OKLCH(0.269, 0, 0),
	MutedForeground:     OKLCH(0.708, 0, 0),
	Accent:              OKLCH(0.269, 0, 0),
	AccentForeground:    OKLCH(0.985, 0, 0),
	Destructive:         OKLCH(0.704, 0.191, 22.216),
	Border:              OKLCH(1, 0, 0).Alpha(0.10),
	Input:               OKLCH(1, 0, 0).Alpha(0.15),
	Ring:                OKLCH(0.556, 0, 0),
	Sidebar:             OKLCH(0.205, 0, 0),
	Chart: [5]s.Color{
		OKLCH(0.488, 0.243, 264.376),
		OKLCH(0.696, 0.17, 162.48),
		OKLCH(0.769, 0.188, 70.08),
		OKLCH(0.627, 0.265, 303.9),
		OKLCH(0.645, 0.246, 16.439),
	},
	Radius: 10,
}
	Background:          OKLCH(0.145, 0, 0),
	Foreground:          OKLCH(0.985, 0, 0),
	Primary:             OKLCH(0.922, 0, 0),
	PrimaryForeground:   OKLCH(0.205, 0, 0),
	Secondary:           OKLCH(0.269, 0, 0),
	SecondaryForeground: OKLCH(0.985, 0, 0),
	Muted:               OKLCH(0.269, 0, 0),
	MutedForeground:     OKLCH(0.708, 0, 0),
	Accent:              OKLCH(0.269, 0, 0),
	AccentForeground:    OKLCH(0.985, 0, 0),
	Destructive:         OKLCH(0.704, 0.191, 22.216),
	Border:              OKLCH(1, 0, 0).Alpha(0.10),
	Input:               OKLCH(1, 0, 0).Alpha(0.15),
	Ring:                OKLCH(0.556, 0, 0),
	Sidebar:             OKLCH(0.205, 0, 0),
	Chart: [5]s.Color{
		OKLCH(0.488, 0.243, 264.376),
		OKLCH(0.696, 0.17, 162.48),
		OKLCH(0.769, 0.188, 70.08),
		OKLCH(0.627, 0.265, 303.9),
		OKLCH(0.645, 0.246, 16.439),
	},
	Radius: 10,
}

// Light returns a copy of the light tokens.
func Light() Tokens { return lightTokens }

// Dark returns a copy of the dark tokens.
func Dark() Tokens { return darkTokens }

var lightTheme, darkTheme = themeOf(&lightTokens), themeOf(&darkTokens)

func themeOf(t *Tokens) *ui.Theme {
	selection := t.Primary.Alpha(0.2)
	scrollbar := t.Foreground.Alpha(0.32)
	if t.Dark {
		selection = t.Primary.Alpha(0.3)
	}
	return &ui.Theme{
		Dark:           t.Dark,
		Background:     t.Background,
		Surface:        t.Secondary,
		SurfaceHover:   t.Accent,
		Border:         t.Border,
		Text:           t.Foreground,
		TextMuted:      t.MutedForeground,
		Accent:         t.Primary,
		AccentText:     t.PrimaryForeground,
		Danger:         t.Destructive,
		Selection:      selection,
		Focus:          t.Ring.Alpha(0.5),
		FocusRingWidth: 3,
		Scrollbar:      scrollbar,
		TooltipDelay:   -1, // show at once, as shadcn's delayDuration=0
		Radius:         t.Radius - 2,
		FontSize:       14,
	}
}

// Apply makes the window use the shadcn light or dark theme, following the
// system appearance. Call it once at the top of the view.
func Apply() {
	ui.Current().SetThemes(lightTheme, darkTheme)
}

// TokensOf returns the tokens matching the window's appearance, or the
// WithTokens override the caller builds under.
func TokensOf() *Tokens {
	return &adaptiveTokens
}

// Over composites top onto opaque base, as CSS bg-color/alpha over the page.
func Over(base, top s.Color) s.Color {
	return top.Over(base)
}`

export function ThemingPage() {
  return (
    <DocsPage
      title="Theming"
      description="Using theme tokens and semantic colors."
      toc={toc}
      prev={{ title: "Installation", to: "/docs/installation" }}
      next={{ title: "Dark Mode", to: "/docs/dark-mode" }}
    >
      <Callout>
        <p>
          Want to see the tokens in use? Browse the{" "}
          <Link to="/docs/components">components catalog</Link> to preview every component in light
          and dark, then copy the Go code that draws it.
        </p>
      </Callout>

      <p>We use and recommend semantic theme tokens for theming.</p>

      <p>
        This gives you semantic theme tokens like <code>Background</code>, <code>Foreground</code>,
        and <code>Primary</code> that components use by default. Change those token values in the
        theme package to change the look of your app without rewriting component code.
      </p>

      <CodeBlock
        lang="go"
        code={`ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(tk.Background)).Children(func() {
    ui.Text("Hello").Style(s.TextColor(tk.Foreground))
})`}
      />

      <p>
        To read the tokens, call <code>theme.Apply()</code> once when the app starts and{" "}
        <code>theme.TokensOf()</code> wherever you draw. This is the default.
      </p>

      <CodeBlock
        lang="go"
        title="view.go"
        lineNumbers
        code={`import (
    s "github.com/egoist/mygo/style"
    "github.com/egoist/mygo/ui"
    "github.com/mingslife/shadcn-mygo/theme"
)

func view() {
    theme.Apply() // once, at startup or at the top of the view
    tk := theme.TokensOf()

    ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(tk.Background)).Children(func() {
        ui.Text("Hello").Style(s.TextColor(tk.Foreground))
    })
}`}
      />

      <p>
        Every component calls <code>theme.TokensOf()</code> itself, so the tokens apply
        automatically. Dark mode works because <code>theme.Apply()</code> registers both token sets
        with the window and <code>theme.TokensOf()</code> returns colors that follow the window&apos;s
        appearance at paint time. See the <Link to="/docs/dark-mode">dark mode docs</Link> for following
        the system appearance and forcing a theme.
      </p>

      <DocHeading id="token-convention">Token Convention</DocHeading>
      <p>
        We use semantic background and foreground pairs. The base token controls the surface color
        and the <code>Foreground</code> token controls the text and icon color that sits on that
        surface.
      </p>

      <Callout className="mt-4">
        <p>
          The background suffix is omitted for the surface token. For example, <code>Primary</code>{" "}
          pairs with <code>PrimaryForeground</code>.
        </p>
      </Callout>

      <p>Given the following tokens:</p>

      <CodeBlock
        lang="go"
        code={`Primary:           theme.OKLCH(0.205, 0, 0),
PrimaryForeground: theme.OKLCH(0.985, 0, 0),`}
      />

      <p>
        The background color of the following component will be <code>tk.Primary</code> and the
        foreground color will be <code>tk.PrimaryForeground</code>.
      </p>

      <CodeBlock
        lang="go"
        code={`ui.Column().Style(s.Background(tk.Primary)).Children(func() {
    ui.Text("Hello").Style(s.TextColor(tk.PrimaryForeground))
})`}
      />

      <DocHeading id="theme-tokens">Theme Tokens</DocHeading>
      <p>
        These tokens live on the <code>theme.Tokens</code> struct in{" "}
        <code>theme/tokens.go</code>, with values for light and dark.
      </p>

      <div className="typeset-scroll no-scrollbar *:[table]:w-full">
        <table>
          <thead>
            <tr>
              <th>Token</th>
              <th>What it controls</th>
              <th>Used by</th>
            </tr>
          </thead>
          <tbody>
            {tokenRows.map(([token, controls, usedBy]) => (
              <tr key={token}>
                <td>{renderCode(token)}</td>
                <td>{controls}</td>
                <td>{renderCode(usedBy)}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>

      <Callout className="mt-4">
        <p>
          The chart tokens are covered in more detail in the{" "}
          <Link to="/docs/components/chart">Chart theming docs</Link>.
        </p>
      </Callout>

      <DocHeading id="radius-scale">Radius Scale</DocHeading>
      <p>
        <code>Radius</code> is the base radius token for your theme, in DIPs.
      </p>
      <p>
        We derive a small radius scale from it with fixed offsets so components can use consistent
        corner sizes while still sharing a single source of truth.
      </p>

      <CodeBlock
        lang="go"
        title="theme/tokens.go"
        lineNumbers
        code={`Radius: 10,

// Components derive their corners from it:
tk.Radius - 4 // rounded-sm: small controls
tk.Radius - 2 // rounded-md: buttons, inputs
tk.Radius     // rounded-lg: dialogs, popovers
tk.Radius + 2 // rounded-lg+: panels, code blocks
tk.Radius + 4 // rounded-xl: cards`}
      />

      <p>This means:</p>
      <ul>
        <li>
          <code>Radius</code> is the base value.
        </li>
        <li>Smaller radii subtract from Radius.</li>
        <li>Larger radii add to Radius.</li>
        <li>
          Changing <code>Radius</code> updates the entire radius scale.
        </li>
      </ul>

      <DocHeading id="adding-new-tokens">Adding New Tokens</DocHeading>
      <p>
        To add a new token, add it to the <code>Tokens</code> struct and give it a value in both{" "}
        <code>lightTokens</code> and <code>darkTokens</code>.
      </p>

      <CodeBlock
        lang="go"
        title="theme/tokens.go"
        lineNumbers
        code={`type Tokens struct {
    // ...
    Warning, WarningForeground s.Color
}

var lightTokens = Tokens{
    // ...
    Warning:           OKLCH(0.84, 0.16, 84),
    WarningForeground: OKLCH(0.28, 0.07, 46),
}

var darkTokens = Tokens{
    // ...
    Warning:           OKLCH(0.41, 0.11, 46),
    WarningForeground: OKLCH(0.99, 0.02, 95),
}`}
      />

      <p>
        You can now use <code>tk.Warning</code> and <code>tk.WarningForeground</code> in your
        components.
      </p>

      <CodeBlock
        lang="go"
        code={`tk := theme.TokensOf()
ui.Column().Style(s.Background(tk.Warning)).Children(func() {
    ui.Text("Check your input").Style(s.TextColor(tk.WarningForeground))
})`}
      />

      <DocHeading id="base-colors">Base Colors</DocHeading>
      <p>
        shadcn-mygo ships the <strong>neutral</strong> base color converted from shadcn/ui&apos;s{" "}
        <code>new-york-v4</code> theme. The available base colors in shadcn/ui are:{" "}
        <strong>Neutral</strong>, <strong>Stone</strong>, <strong>Zinc</strong>,{" "}
        <strong>Mauve</strong>, <strong>Olive</strong>, <strong>Mist</strong>, and{" "}
        <strong>Taupe</strong>. To use another base color, paste its light and dark oklch values
        into <code>lightTokens</code> and <code>darkTokens</code>.
      </p>

      <DocHeading id="default-theme">Default Theme</DocHeading>
      <p>
        The following is the full default <code>neutral</code> theme. Copy it into your{" "}
        <code>theme/tokens.go</code> and adjust the tokens as needed.
      </p>

      <CodeCollapsible>
        <CodeBlock lang="go" title="theme/tokens.go" lineNumbers code={defaultThemeCode} />
      </CodeCollapsible>

      <DocHeading id="without-tokens">Without Tokens</DocHeading>
      <p>
        If you do not want to use the theme tokens for an element, MyGo&apos;s element API takes
        colors directly.
      </p>

      <CodeBlock
        lang="go"
        code={`ui.Column().Style(s.Background(s.RGB(9, 9, 11))).Children(func() {
    ui.Text("Hello").Style(s.TextColor(s.RGB(250, 250, 250)))
})`}
      />

      <Callout className="mt-4">
        <p>
          shadcn-mygo components always read the theme tokens. To change a component&apos;s look,
          edit the tokens in <code>theme/tokens.go</code> or the component&apos;s source.
        </p>
      </Callout>
    </DocsPage>
  )
}

// renderCode turns `inline code` segments in a table cell into <code>.
function renderCode(text: string) {
  const parts = text.split(/(`[^`]+`)/g)
  return parts.map((part, i) =>
    part.startsWith("`") && part.endsWith("`") ? (
      <code key={i}>{part.slice(1, -1)}</code>
    ) : (
      <span key={i}>{part}</span>
    )
  )
}
