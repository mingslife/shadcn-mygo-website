package trace

import (
	"strings"

	"github.com/egoist/mygo/style"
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
	a, b, d, e, f *ui.Signal[bool]
	modal         *ui.Signal[bool]
	phase         *ui.Signal[int]
}

func newState(setup func(*state)) *state {
	s := &state{
		a: ui.NewSignal(false), b: ui.NewSignal(false), d: ui.NewSignal(false),
		e: ui.NewSignal(false), f: ui.NewSignal(false),
		modal: ui.NewSignal(false), phase: ui.NewSignal(0),
	}
	if setup != nil {
		setup(s)
	}
	return s
}

func root(setup func(*state), content func(*state)) {
	box := ui.Column().Style(style.Width(style.Fill), style.MaxWidth(384))
	s := newState(setup)
	box.Children(func() { content(s) })
}

func line(i *ui.SVG, title, description string, status components.TraceStatus) {
	components.TraceLine(i, title, description, status)
}

func fold(open *ui.Signal[bool], i *ui.SVG, title, desc string, status components.TraceStatus, content func()) {
	components.TraceCollapsible(open, i, title, desc, status, content)
}

func code(text string) {
	codeWithError(text, false)
}

func codeWithError(text string, destructive bool) {
	components.CodeBlockWith(components.CodeBlockProps{Small: true, Destructive: destructive}, func() {
		components.CodeBlockContent(text, components.CodeBlockContentProps{Wrap: true, MaxHeight: 256})
	})
}

func diffCode(text string) {
	lines := strings.Split(text, "\n")
	states := make(map[int]components.CodeBlockLineState)
	for i, line := range lines {
		if strings.HasPrefix(line, "+") {
			states[i], lines[i] = components.CodeBlockAdded, line[1:]
		} else if strings.HasPrefix(line, "-") {
			states[i], lines[i] = components.CodeBlockRemoved, line[1:]
		}
	}
	components.CodeBlock(func() {
		components.CodeBlockContent(strings.Join(lines, "\n"), components.CodeBlockContentProps{Wrap: true, States: states, MaxHeight: 400})
	})
}

func paragraph(text string) {
	ui.Text(text).Style(style.FontSize(13), style.LineHeight(1.5), style.TextColor(theme.TokensOf().Foreground))
}

func clickableLine(i *ui.SVG, title, desc string, role ui.AccessRole, action func()) {
	b := ui.ButtonBase().Style(style.AlignSelf(style.Start), style.Justify(style.Start), style.MaxWidth(style.Percent(
		100)), style.MinWidth(0), style.Shrink(1), style.Cursor(style.CursorPointer)).Role(role).Label(title).Focusable()
	b.Children(func() { line(i, title, desc, components.TraceDone) })
	b.OnClick(func() { action() })
}

func link(title, url string) {
	c := ui.Current()
	clickableLine(globeIcon, title, "↗", ui.RoleLink, func() { c.OpenURL(url) })
}

func Static() {
	root(nil, func(_ *state) {
		components.Trace(func() { line(branchIcon, "Created branch fix/frozen-lockfile", "", components.TraceDone) })
	})
}

func Status() {
	root(nil, func(_ *state) {
		components.Trace(func() {
			line(checkIcon, "Ran pnpm install", "", components.TraceDone)
			line(alertIcon, "Failed to run pnpm lint", "", components.TraceError)
			line(nil, "Running pnpm build", "", components.TraceRunning)
			line(circleIcon, "Run pnpm test", "", components.TracePending)
		})
	})
}

func Description() {
	root(nil, func(_ *state) {
		components.Trace(func() {
			line(docIcon, "Edited components/settings/notification-preferences-form.tsx", "+48 −12", components.TraceDone)
			line(terminalIcon, "Ran pnpm test", "14s", components.TraceDone)
			line(searchIcon, "Searched for useChat", "8 results", components.TraceDone)
		})
	})
}

func Collapsible() {
	root(nil, func(s *state) {
		fold(s.a, terminalIcon, "Ran node --version", "", components.TraceDone, func() { code("$ node --version\nv24.18.0") })
	})
}

func Open() {
	root(func(s *state) { s.a.Set(true) }, func(s *state) {
		ui.Column().Style(style.Width(style.Fill), style.Gap(16)).Children(func() {
			fold(s.a, terminalIcon, "Ran node --version", "", components.TraceDone, func() { code("$ node --version\nv24.18.0") })
			fold(s.b, terminalIcon, "Ran pnpm --version", "", components.TraceDone, func() { code("$ pnpm --version\n10.33.4") })
			ui.Dynamic(func() {
				label := "Show the pnpm output"
				if s.b.Get() {
					label = "Hide the pnpm output"
				}
				components.Button(label, components.ButtonProps{Variant: components.ButtonOutline}).OnClick(func() {
					s.b.Set(!s.b.Peek())
				})
			})
		})
	})
}

func Link() {
	root(nil, func(s *state) {
		components.Trace(func() {
			clickableLine(docIcon, "Read apps/v4/lib/docs.ts", "›", ui.RoleButton, func() { s.modal.Set(true) })
			link("Install Astro | docs.astro.build", "https://docs.astro.build/en/install-and-setup/")
		})
		components.Dialog(s.modal, components.DialogProps{Title: "apps/v4/lib/docs.ts"}, func() {
			components.DialogHeader("apps/v4/lib/docs.ts", "Example file reference")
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

func Dialog() {
	root(nil, func(s *state) {
		components.Trace(func() {
			clickableLine(globeIcon, "Searched the web for cache keys", "›", ui.RoleButton, func() { s.modal.Set(true) })
		})
		components.Dialog(s.modal, components.DialogProps{Title: "Searched the web for cache keys"}, func() {
			components.DialogHeader("Searched the web for cache keys", "Three results were used in the response.")
			components.Trace(func() {
				for _, r := range results {
					link(r.title, r.url)
				}
			})
		})
	})
}

func sheetHeader(title, description string) {
	tk := theme.TokensOf()
	ui.Column().Style(style.Width(style.Fill), style.Padding(16), style.Gap(4)).Children(func() {
		ui.Text(title).Style(style.FontSize(16), style.FontWeight(500), style.TextColor(tk.Foreground))
		ui.Text(description).Style(style.FontSize(14), style.TextColor(tk.MutedForeground))
	})
}

func Sheet() {
	root(nil, func(s *state) {
		components.Trace(func() {
			clickableLine(searchIcon, "Explored 4 files", "›", ui.RoleButton, func() { s.modal.Set(true) })
		})
		sheetui.SlideUnpadded(s.modal, components.SheetProps{Side: components.SheetRight, Title: "Explored 4 files"}, func() {
			sheetHeader("Explored 4 files", "Files read while preparing the response.")
			ui.Column().Style(style.Width(style.Fill), style.Padding(0, 24, 0, 24), style.Gap(8)).Children(func() {
				for _, file := range []string{"apps/v4/lib/docs.ts", "apps/v4/lib/components.ts", "apps/v4/next.config.mjs", "apps/v4/package.json"} {
					paragraph(file)
				}
			})
		})
	})
}

func Group() {
	root(nil, func(_ *state) {
		components.Trace(func() {
			line(searchIcon, "Searched for minimumReleaseAge", "", components.TraceDone)
			line(docIcon, "Read pnpm-workspace.yaml", "", components.TraceDone)
			line(terminalIcon, "Ran pnpm install", "", components.TraceDone)
		})
	})
}

func Sources() {
	root(func(s *state) { s.a.Set(true) }, func(s *state) {
		fold(s.a, globeIcon, "Used 3 sources", "", components.TraceDone, func() {
			components.Trace(func() {
				for _, source := range sources {
					link(source.title, source.url)
				}
			})
		})
	})
}

func Steps() {
	root(func(s *state) { s.a.Set(true) }, func(s *state) {
		fold(s.a, nil, "Looking into the slow deploy", "", components.TraceRunning, func() {
			components.Trace(func() {
				fold(s.b, searchIcon, "Searched for the checkout build log", "", components.TraceDone, func() { paragraph("vercel.com    github.com") })
				clickableLine(docIcon, "Read the last twelve deploys", "›", ui.RoleButton, func() { s.modal.Set(true) })
				fold(s.d, searchIcon, "Searching for the cache key", "", components.TraceRunning, func() { code("cache key image optimization") })
			})
		})
		components.Dialog(s.modal, components.DialogProps{Title: "Last twelve deploys"}, func() { components.DialogHeader("Last twelve deploys", "Example deploy reference") })
	})
}

type changedFile struct{ path, desc, diff string }

var files = []changedFile{
	{"app/login/page.tsx", "+2 −2", "@@ -14,7 +14,7 @@ export default async function LoginPage({\n  searchParams,\n}) {\n  const { next } = await searchParams\n-  const redirectTo =\n-    next && next.startsWith(\"/\") ? next : \"/\"\n+  const redirectTo = safeRedirect(next)\n+\n  return <LoginForm redirectTo={redirectTo} />\n}"},
	{"lib/auth/redirect.ts", "+7 −0", "@@ -0,0 +1,7 @@\n+export function safeRedirect(next: string | undefined) {\n+  if (!next || !next.startsWith(\"/\") || next.startsWith(\"//\")) {\n+    return \"/\"\n+  }\n+\n+  return next\n+}"},
}

func Commit() {
	root(func(s *state) { s.a.Set(true) }, func(s *state) {
		fold(s.a, commitIcon, "Committed a1b2c3: Fix the login redirect", "", components.TraceDone, func() {
			components.Trace(func() {
				for idx, file := range files {
					title := "Edited " + file.path
					if idx == 1 {
						title = "Added " + file.path
					}
					clickableLine(docIcon, title, file.desc+"  ›", ui.RoleButton, func() { s.phase.Set(idx); s.modal.Set(true) })
				}
			})
		})
		ui.Dynamic(func() {
			idx := s.phase.Get()
			file := files[idx]
			sheetui.SlideUnpadded(s.modal, components.SheetProps{Side: components.SheetRight, Title: file.path}, func() {
				desc := "2 additions, 2 deletions"
				if idx == 1 {
					desc = "7 additions, 0 deletions"
				}
				sheetHeader(file.path, desc)
				ui.Column().Style(style.Width(style.Fill), style.Padding(0, 16, 0, 16)).Children(func() { diffCode(file.diff) })
			})
		})
	})
}

func Turn() {
	root(func(s *state) { s.a.Set(true); s.d.Set(true) }, func(s *state) {
		fold(s.a, nil, "Worked for 2m 4s, 1 command failed", "", components.TraceError, func() {
			ui.Column().Style(style.Width(style.Fill), style.Gap(8)).Children(func() {
				components.Trace(func() {
					fold(s.b, brainIcon, "Thought", "12s", components.TraceDone, func() {
						paragraph("I should check which package managers are installed before I scaffold anything.")
					})
					fold(s.d, terminalIcon, "Ran 2 commands, 1 failed", "", components.TraceError, func() {
						components.Trace(func() {
							line(terminalIcon, "Ran node --version", "", components.TraceDone)
							fold(s.e, terminalIcon, "Failed to run pnpm --version", "", components.TraceError, func() { codeWithError("command not found: pnpm", true) })
						})
					})
				})
				paragraph("Node is installed and pnpm is not. Reading the docs config.")
				clickableLine(docIcon, "Read apps/v4/lib/docs.ts", "›", ui.RoleButton, func() { s.modal.Set(true) })
			})
		})
		components.Dialog(s.modal, components.DialogProps{Title: "apps/v4/lib/docs.ts"}, func() { components.DialogHeader("apps/v4/lib/docs.ts", "Example file reference") })
	})
}
