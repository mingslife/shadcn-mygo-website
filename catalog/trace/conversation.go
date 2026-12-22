package trace

import (
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/theme"
)

func Thinking()  { conversation("thinking") }
func ToolCalls() { conversation("tool-calls") }

const runDuration = 1500 * time.Millisecond

// These examples simulate the official transcript locally; no commands or AI
// requests are executed. The running phase advances automatically.
func conversation(kind string) {
	c := ui.Current()
	root(func(s *state) {
		if kind == "demo" {
			s.phase.Set(2)
			s.d.Set(true)
		}
	}, func(s *state) {
		start := func() {
			s.phase.Set(1)
			c.After(runDuration, func() {
				if s.phase.Peek() == 1 {
					s.phase.Set(2)
				}
			})
		}
		ui.Dynamic(func() {
			phase := s.phase.Get()
			ui.Column().Style(style.Width(style.Fill), style.MinHeight(288), style.Padding(24, 0, 24, 0), style.Gap(16)).Children(func() {
				question := "Why does pnpm install fail in CI?"
				if kind == "thinking" {
					question = "Why is the checkout deploy so slow?"
				}
				if kind == "tool-calls" {
					question = "Which package managers are installed?"
				}
				if phase > 0 {
					ui.Row().Style(style.Width(style.Fill), style.Justify(style.End)).Children(func() {
						ui.Column().Style(style.MaxWidth(320), style.Padding(12), style.Radius(12), style.Background(theme.TokensOf().Muted)).Children(func() {
							paragraph(question)
						})
					})
					if phase == 1 {
						if kind == "thinking" {
							line(brainIcon, "Thinking", "", components.TraceRunning)
						} else {
							line(terminalIcon, "Running node --version", "", components.TraceRunning)
						}
					} else {
						components.Trace(func() {
							switch kind {
							case "thinking":
								fold(s.a, brainIcon, "Thought", "", components.TraceDone, func() {
									paragraph("The build log shows install and compile finish in under a minute. Image optimization takes almost four, and it reruns on every deploy because the cache key includes the commit hash.")
								})
							case "tool-calls":
								fold(s.a, terminalIcon, "Ran node --version", "", components.TraceDone, func() { code("v24.18.0") })
								fold(s.b, terminalIcon, "Ran npm --version", "", components.TraceDone, func() { code("11.6.2") })
								fold(s.d, terminalIcon, "Failed to run pnpm --version", "", components.TraceError, func() { code("command not found: pnpm") })
							default:
								fold(s.a, checkIcon, "Thought for 5s", "", components.TraceDone, func() {
									paragraph("CI installs with a frozen lockfile, so the install stops when package.json and pnpm-lock.yaml disagree. I should check what the last commit changed, then reproduce the install.")
								})
								fold(s.b, checkIcon, "Ran pnpm --version", "", components.TraceDone, func() { code("10.18.0") })
								fold(s.d, checkIcon, "Ran git diff --stat HEAD~1 -- package.json pnpm-lock.yaml", "", components.TraceDone, func() { code(" package.json | 2 +-\n 1 file changed, 1 insertion(+), 1 deletion(-)") })
								fold(s.e, alertIcon, "Failed to run pnpm install --frozen-lockfile", "", components.TraceError, func() {
									codeWithError(`ERR_PNPM_OUTDATED_LOCKFILE  Cannot install with "frozen-lockfile" because pnpm-lock.yaml is not up to date with package.json`, true)
								})
								fold(s.f, globeIcon, "Used 2 sources", "", components.TraceDone, func() {
									components.Trace(func() {
										link("pnpm install | pnpm.io", "https://pnpm.io/cli/install#--frozen-lockfile")
										link("Continuous Integration | pnpm.io", "https://pnpm.io/continuous-integration")
									})
								})
							}
						})
						switch kind {
						case "thinking":
							paragraph("Image optimization is the bottleneck. Key its cache on the lockfile and the image directory instead of the commit hash.")
						case "tool-calls":
							paragraph("Node 24 and npm 11 are installed. pnpm is not.")
						default:
							paragraph("The last commit bumped a version in package.json without updating pnpm-lock.yaml, so the frozen install fails. Run pnpm install locally and commit the lockfile.")
						}
					}
				}
				label := "Send message"
				if phase == 2 {
					if kind == "demo" {
						label = "Replay"
					} else {
						label = "Reset"
					}
				}
				if phase != 1 {
					components.Button(label, components.ButtonProps{Variant: components.ButtonOutline}).OnClick(func() {
						switch {
						case phase == 0:
							start()
						case kind == "demo":
							s.d.Set(true)
							start()
						default:
							s.phase.Set(0)
							s.d.Set(false)
						}
					})
				}
			})
		})
	})
}
