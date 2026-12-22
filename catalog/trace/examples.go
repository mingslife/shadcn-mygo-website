package trace

import (
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	sheetui "github.com/mingslife/shadcn-mygo/components/sheet"
	"github.com/mingslife/shadcn-mygo/theme"
)

func icon(paths string) *ui.SVG {
	return ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">` + paths + `</svg>`))
}

var (
	terminalIcon = icon(`<rect x="3" y="4" width="18" height="16" rx="2"/><path d="m7 9 3 3-3 3m6 0h4"/>`)
	globeIcon    = icon(`<circle cx="12" cy="12" r="10"/><path d="M2 12h20M12 2a15 15 0 0 1 0 20 15 15 0 0 1 0-20"/>`)
	checkIcon    = icon(`<circle cx="12" cy="12" r="10"/><path d="m8 12 3 3 5-6"/>`)
	alertIcon    = icon(`<circle cx="12" cy="12" r="10"/><path d="M12 8v4m0 4h.01"/>`)
	circleIcon   = icon(`<circle cx="12" cy="12" r="10"/>`)
	branchIcon   = icon(`<path d="M6 3v12a3 3 0 1 0 2 0m-2-9a3 3 0 1 0-2-3m12 0a3 3 0 1 0 2 3v1a5 5 0 0 1-5 5H6"/>`)
	commitIcon   = icon(`<circle cx="12" cy="12" r="3"/><path d="M2 12h7m6 0h7"/>`)
)

// Each preview owns its state. Nested flags survive closing a parent.
type state struct {
	a, b, d, e, f, modal bool
	phase                int
	deadline             time.Time
}

func root(c *ui.Context, initial state, content func(*state)) {
	box := ui.Column(c).FillWidth().MaxWidth(384)
	s := ui.Local(box, "trace-preview", func() state { return initial })
	box.Children(func() { content(s) })
}

func line(c *ui.Context, i *ui.SVG, title, description string, status components.TraceStatus) {
	components.TraceLine(c, i, title, description, status)
}

func fold(c *ui.Context, open *bool, i *ui.SVG, title, desc string, status components.TraceStatus, content func()) {
	components.TraceCollapsible(c, open, i, title, desc, status, content)
}

func code(c *ui.Context, text string) {
	codeWithError(c, text, false)
}

func codeWithError(c *ui.Context, text string, destructive bool) {
	components.CodeBlockWith(c, components.CodeBlockProps{Small: true, Destructive: destructive}, func() {
		components.CodeBlockContent(c, text, components.CodeBlockContentProps{Wrap: true, MaxHeight: 256})
	})
}

func diffCode(c *ui.Context, text string) {
	lines := strings.Split(text, "\n")
	states := make(map[int]components.CodeBlockLineState)
	for i, line := range lines {
		if strings.HasPrefix(line, "+") {
			states[i], lines[i] = components.CodeBlockAdded, line[1:]
		} else if strings.HasPrefix(line, "-") {
			states[i], lines[i] = components.CodeBlockRemoved, line[1:]
		}
	}
	components.CodeBlock(c, func() {
		components.CodeBlockContent(c, strings.Join(lines, "\n"), components.CodeBlockContentProps{Wrap: true, States: states, MaxHeight: 400})
	})
}

func paragraph(c *ui.Context, text string) {
	ui.Text(c, text).FontSize(13).LineHeight(1.5).TextColor(theme.TokensOf(c).Foreground)
}

func clickableLine(c *ui.Context, i *ui.SVG, title, desc string, role ui.Role, action func()) {
	b := ui.ButtonBase(c).AlignSelf(ui.Start).Justify(ui.Start).
		MaxWidthPercent(100).MinWidth(0).Shrink(1).
		Role(role).Label(title).Focusable().Cursor(ui.CursorPointer)
	b.Children(func() { line(c, i, title, desc, components.TraceDone) })
	if b.Clicked() {
		action()
		c.Invalidate()
	}
}

func link(c *ui.Context, title, url string) {
	clickableLine(c, globeIcon, title, "↗", ui.RoleLink, func() { c.OpenURL(url) })
}

func Static(c *ui.Context) {
	root(c, state{}, func(_ *state) {
		components.Trace(c, func() { line(c, branchIcon, "Created branch fix/frozen-lockfile", "", components.TraceDone) })
	})
}

func Status(c *ui.Context) {
	root(c, state{}, func(_ *state) {
		components.Trace(c, func() {
			line(c, checkIcon, "Ran pnpm install", "", components.TraceDone)
			line(c, alertIcon, "Failed to run pnpm lint", "", components.TraceError)
			line(c, nil, "Running pnpm build", "", components.TraceRunning)
			line(c, circleIcon, "Run pnpm test", "", components.TracePending)
		})
	})
}

func Description(c *ui.Context) {
	root(c, state{}, func(_ *state) {
		components.Trace(c, func() {
			line(c, docIcon, "Edited components/settings/notification-preferences-form.tsx", "+48 −12", components.TraceDone)
			line(c, terminalIcon, "Ran pnpm test", "14s", components.TraceDone)
			line(c, searchIcon, "Searched for useChat", "8 results", components.TraceDone)
		})
	})
}

func Collapsible(c *ui.Context) {
	root(c, state{}, func(s *state) {
		fold(c, &s.a, terminalIcon, "Ran node --version", "", components.TraceDone, func() { code(c, "$ node --version\nv24.18.0") })
	})
}

func Open(c *ui.Context) {
	root(c, state{a: true}, func(s *state) {
		ui.Column(c).FillWidth().Gap(16).Children(func() {
			fold(c, &s.a, terminalIcon, "Ran node --version", "", components.TraceDone, func() { code(c, "$ node --version\nv24.18.0") })
			fold(c, &s.b, terminalIcon, "Ran pnpm --version", "", components.TraceDone, func() { code(c, "$ pnpm --version\n10.33.4") })
			label := "Show the pnpm output"
			if s.b {
				label = "Hide the pnpm output"
			}
			if components.Button(c, label, components.ButtonProps{Variant: components.ButtonOutline}).Clicked() {
				s.b = !s.b
				c.Invalidate()
			}
		})
	})
}

func Link(c *ui.Context) {
	root(c, state{}, func(s *state) {
		components.Trace(c, func() {
			clickableLine(c, docIcon, "Read apps/v4/lib/docs.ts", "›", ui.RoleButton, func() { s.modal = true })
			link(c, "Install Astro | docs.astro.build", "https://docs.astro.build/en/install-and-setup/")
		})
		components.Dialog(c, &s.modal, components.DialogProps{Title: "apps/v4/lib/docs.ts"}, func() {
			components.DialogHeader(c, "apps/v4/lib/docs.ts", "Example file reference")
		})
	})
}

var results = []struct{ title, url string }{
	{"Caching build outputs", "https://nextjs.org/docs/app/guides/caching"},
	{"Image optimization reference", "https://nextjs.org/docs/app/api-reference/components/image"},
	{"Deploy hooks and cache keys", "https://vercel.com/docs/deploy-hooks"},
}
var sources = []struct{ title, url string }{
	{"Install Astro | docs.astro.build", "https://docs.astro.build/en/install-and-setup/"},
	{"create-astro | npmjs.com", "https://www.npmjs.com/package/create-astro"},
	{"Settings: minimumReleaseAge | pnpm.io", "https://pnpm.io/settings#minimumreleaseage"},
}

func Dialog(c *ui.Context) {
	root(c, state{}, func(s *state) {
		components.Trace(c, func() {
			clickableLine(c, globeIcon, "Searched the web for cache keys", "›", ui.RoleButton, func() { s.modal = true })
		})
		components.Dialog(c, &s.modal, components.DialogProps{Title: "Searched the web for cache keys"}, func() {
			components.DialogHeader(c, "Searched the web for cache keys", "Three results were used in the response.")
			components.Trace(c, func() {
				for _, r := range results {
					link(c, r.title, r.url)
				}
			})
		})
	})
}

func sheetHeader(c *ui.Context, title, description string) {
	tk := theme.TokensOf(c)
	ui.Column(c).FillWidth().Padding(16).Gap(4).Children(func() {
		ui.Text(c, title).FontSize(16).FontWeight(500).TextColor(tk.Foreground)
		ui.Text(c, description).FontSize(14).TextColor(tk.MutedForeground)
	})
}

func Sheet(c *ui.Context) {
	root(c, state{}, func(s *state) {
		components.Trace(c, func() {
			clickableLine(c, searchIcon, "Explored 4 files", "›", ui.RoleButton, func() { s.modal = true })
		})
		sheetui.SlideUnpadded(c, &s.modal, components.SheetProps{Side: components.SheetRight, Title: "Explored 4 files"}, func() {
			sheetHeader(c, "Explored 4 files", "Files read while preparing the response.")
			ui.Column(c).FillWidth().PaddingX(24).Gap(8).Children(func() {
				for _, file := range []string{"apps/v4/lib/docs.ts", "apps/v4/lib/components.ts", "apps/v4/next.config.mjs", "apps/v4/package.json"} {
					paragraph(c, file)
				}
			})
		})
	})
}

func Group(c *ui.Context) {
	root(c, state{}, func(_ *state) {
		components.Trace(c, func() {
			line(c, searchIcon, "Searched for minimumReleaseAge", "", components.TraceDone)
			line(c, docIcon, "Read pnpm-workspace.yaml", "", components.TraceDone)
			line(c, terminalIcon, "Ran pnpm install", "", components.TraceDone)
		})
	})
}

func Sources(c *ui.Context) {
	root(c, state{a: true}, func(s *state) {
		fold(c, &s.a, globeIcon, "Used 3 sources", "", components.TraceDone, func() {
			components.Trace(c, func() {
				for _, source := range sources {
					link(c, source.title, source.url)
				}
			})
		})
	})
}

func Steps(c *ui.Context) {
	root(c, state{a: true}, func(s *state) {
		fold(c, &s.a, nil, "Looking into the slow deploy", "", components.TraceRunning, func() {
			components.Trace(c, func() {
				fold(c, &s.b, searchIcon, "Searched for the checkout build log", "", components.TraceDone, func() { paragraph(c, "vercel.com    github.com") })
				clickableLine(c, docIcon, "Read the last twelve deploys", "›", ui.RoleButton, func() { s.modal = true })
				fold(c, &s.d, searchIcon, "Searching for the cache key", "", components.TraceRunning, func() { code(c, "cache key image optimization") })
			})
		})
		components.Dialog(c, &s.modal, components.DialogProps{Title: "Last twelve deploys"}, func() { components.DialogHeader(c, "Last twelve deploys", "Example deploy reference") })
	})
}

type changedFile struct{ path, desc, diff string }

var files = []changedFile{
	{"app/login/page.tsx", "+2 −2", "@@ -14,7 +14,7 @@ export default async function LoginPage({\n  searchParams,\n}) {\n  const { next } = await searchParams\n-  const redirectTo =\n-    next && next.startsWith(\"/\") ? next : \"/\"\n+  const redirectTo = safeRedirect(next)\n+\n  return <LoginForm redirectTo={redirectTo} />\n}"},
	{"lib/auth/redirect.ts", "+7 −0", "@@ -0,0 +1,7 @@\n+export function safeRedirect(next: string | undefined) {\n+  if (!next || !next.startsWith(\"/\") || next.startsWith(\"//\")) {\n+    return \"/\"\n+  }\n+\n+  return next\n+}"},
}

func Commit(c *ui.Context) {
	root(c, state{a: true}, func(s *state) {
		fold(c, &s.a, commitIcon, "Committed a1b2c3: Fix the login redirect", "", components.TraceDone, func() {
			components.Trace(c, func() {
				for idx, file := range files {
					title := "Edited " + file.path
					if idx == 1 {
						title = "Added " + file.path
					}
					clickableLine(c, docIcon, title, file.desc+"  ›", ui.RoleButton, func() { s.phase = idx; s.modal = true })
				}
			})
		})
		file := files[s.phase]
		sheetui.SlideUnpadded(c, &s.modal, components.SheetProps{Side: components.SheetRight, Title: file.path}, func() {
			desc := "2 additions, 2 deletions"
			if s.phase == 1 {
				desc = "7 additions, 0 deletions"
			}
			sheetHeader(c, file.path, desc)
			ui.Column(c).FillWidth().PaddingX(16).Children(func() { diffCode(c, file.diff) })
		})
	})
}

func Turn(c *ui.Context) {
	root(c, state{a: true, d: true}, func(s *state) {
		fold(c, &s.a, nil, "Worked for 2m 4s, 1 command failed", "", components.TraceError, func() {
			ui.Column(c).FillWidth().Gap(8).Children(func() {
				components.Trace(c, func() {
					fold(c, &s.b, brainIcon, "Thought", "12s", components.TraceDone, func() {
						paragraph(c, "I should check which package managers are installed before I scaffold anything.")
					})
					fold(c, &s.d, terminalIcon, "Ran 2 commands, 1 failed", "", components.TraceError, func() {
						components.Trace(c, func() {
							line(c, terminalIcon, "Ran node --version", "", components.TraceDone)
							fold(c, &s.e, terminalIcon, "Failed to run pnpm --version", "", components.TraceError, func() { codeWithError(c, "command not found: pnpm", true) })
						})
					})
				})
				paragraph(c, "Node is installed and pnpm is not. Reading the docs config.")
				clickableLine(c, docIcon, "Read apps/v4/lib/docs.ts", "›", ui.RoleButton, func() { s.modal = true })
			})
		})
		components.Dialog(c, &s.modal, components.DialogProps{Title: "apps/v4/lib/docs.ts"}, func() { components.DialogHeader(c, "apps/v4/lib/docs.ts", "Example file reference") })
	})
}
