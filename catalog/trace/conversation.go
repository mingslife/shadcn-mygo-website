package trace

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/theme"
)

func Thinking(c *ui.Context)  { conversation(c, "thinking") }
func ToolCalls(c *ui.Context) { conversation(c, "tool-calls") }

// These examples simulate the official transcript locally; no commands or AI
// requests are executed. The running phase advances automatically.
func conversation(c *ui.Context, kind string) {
	initial := state{}
	if kind == "demo" {
		initial.phase = 2
		initial.d = true
	}
	root(c, initial, func(s *state) {
		if s.phase == 1 {
			remaining := s.deadline.Sub(c.Now())
			if remaining <= 0 {
				s.phase = 2
			} else {
				c.After(remaining)
			}
		}
		ui.Column(c).FillWidth().MinHeight(288).PaddingY(24).Gap(16).Children(func() {
			question := "Why does pnpm install fail in CI?"
			if kind == "thinking" {
				question = "Why is the checkout deploy so slow?"
			}
			if kind == "tool-calls" {
				question = "Which package managers are installed?"
			}
			if s.phase > 0 {
				ui.Row(c).FillWidth().Justify(ui.End).Children(func() {
					ui.Column(c).MaxWidth(320).Padding(12).Radius(12).Background(theme.TokensOf(c).Muted).Children(func() { paragraph(c, question) })
				})
				if s.phase == 1 {
					if kind == "thinking" {
						line(c, brainIcon, "Thinking", "", components.TraceRunning)
					} else {
						line(c, terminalIcon, "Running node --version", "", components.TraceRunning)
					}
				} else {
					components.Trace(c, func() {
						switch kind {
						case "thinking":
							fold(c, &s.a, brainIcon, "Thought", "", components.TraceDone, func() {
								paragraph(c, "The build log shows install and compile finish in under a minute. Image optimization takes almost four, and it reruns on every deploy because the cache key includes the commit hash.")
							})
						case "tool-calls":
							fold(c, &s.a, terminalIcon, "Ran node --version", "", components.TraceDone, func() { code(c, "v24.18.0") })
							fold(c, &s.b, terminalIcon, "Ran npm --version", "", components.TraceDone, func() { code(c, "11.6.2") })
							fold(c, &s.d, terminalIcon, "Failed to run pnpm --version", "", components.TraceError, func() { code(c, "command not found: pnpm") })
						default:
							fold(c, &s.a, checkIcon, "Thought for 5s", "", components.TraceDone, func() {
								paragraph(c, "CI installs with a frozen lockfile, so the install stops when package.json and pnpm-lock.yaml disagree. I should check what the last commit changed, then reproduce the install.")
							})
							fold(c, &s.b, checkIcon, "Ran pnpm --version", "", components.TraceDone, func() { code(c, "10.18.0") })
							fold(c, &s.d, checkIcon, "Ran git diff --stat HEAD~1 -- package.json pnpm-lock.yaml", "", components.TraceDone, func() { code(c, " package.json | 2 +-\n 1 file changed, 1 insertion(+), 1 deletion(-)") })
							fold(c, &s.e, alertIcon, "Failed to run pnpm install --frozen-lockfile", "", components.TraceError, func() {
								codeWithError(c, `ERR_PNPM_OUTDATED_LOCKFILE  Cannot install with "frozen-lockfile" because pnpm-lock.yaml is not up to date with package.json`, true)
							})
							fold(c, &s.f, globeIcon, "Used 2 sources", "", components.TraceDone, func() {
								components.Trace(c, func() {
									link(c, "pnpm install | pnpm.io", "https://pnpm.io/cli/install#--frozen-lockfile")
									link(c, "Continuous Integration | pnpm.io", "https://pnpm.io/continuous-integration")
								})
							})
						}
					})
					switch kind {
					case "thinking":
						paragraph(c, "Image optimization is the bottleneck. Key its cache on the lockfile and the image directory instead of the commit hash.")
					case "tool-calls":
						paragraph(c, "Node 24 and npm 11 are installed. pnpm is not.")
					default:
						paragraph(c, "The last commit bumped a version in package.json without updating pnpm-lock.yaml, so the frozen install fails. Run pnpm install locally and commit the lockfile.")
					}
				}
			}
			label := "Send message"
			if s.phase == 2 {
				if kind == "demo" {
					label = "Replay"
				} else {
					label = "Reset"
				}
			}
			if s.phase != 1 && components.Button(c, label, components.ButtonProps{Variant: components.ButtonOutline}).Clicked() {
				switch {
				case s.phase == 0:
					s.phase = 1
					s.deadline = c.Now().Add(1500 * time.Millisecond)
				case kind == "demo":
					*s = state{phase: 1, d: true, deadline: c.Now().Add(1500 * time.Millisecond)}
				default:
					*s = state{}
				}
				c.Invalidate()
			}
		})
	})
}
