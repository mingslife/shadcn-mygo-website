package aielements

import (
	"fmt"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

type testCase struct {
	name   string
	status string // passed, failed, skipped
	err    string
}

type testSuite struct {
	name  string
	tests []testCase
}

const (
	testUser  = "Run the checkout tests."
	testRun   = "pnpm test checkout"
	testReply = "One test failed. The payment client does not retry a declined card, so the second charge attempt never happens."
)

var demoSuites = []testSuite{
	{
		"cart.test.ts",
		[]testCase{
			{"adds an item", "passed", ""},
			{"removes an item", "passed", ""},
			{"applies a discount code", "passed", ""},
		},
	},
	{
		"payment.test.ts",
		[]testCase{
			{"charges the saved card", "passed", ""},
			{"retries a declined card", "failed", "Expected 2 charge attempts, received 1\n\n  at Object.<anonymous> (src/payment.test.ts:58:22)"},
		},
	},
}

var suiteDemoSuites = []testSuite{
	{
		"auth.test.ts",
		[]testCase{
			{"logs in with valid credentials", "passed", ""},
			{"rejects an invalid password", "passed", ""},
			{"refreshes an expired token", "passed", ""},
		},
	},
	{
		"user-api.test.ts",
		[]testCase{
			{"creates a user", "passed", ""},
			{"updates a user profile", "failed", "Expected status 200, received 500\n\n  at Object.<anonymous> (src/user-api.test.ts:45:12)"},
			{"deletes a user", "skipped", ""},
		},
	},
	{
		"db.test.ts",
		[]testCase{
			{"connects to the database", "passed", ""},
			{"times out a slow query", "failed", "Exceeded timeout of 5000 ms for a test.\n\n  at Object.<anonymous> (src/db.test.ts:22:3)"},
		},
	},
}

type testCounts struct {
	total, failed, skipped int
}

func countTests(suites []testSuite) testCounts {
	var c testCounts
	for _, suite := range suites {
		for _, test := range suite.tests {
			c.total++
			switch test.status {
			case "failed":
				c.failed++
			case "skipped":
				c.skipped++
			}
		}
	}
	return c
}

func formatCounts(c testCounts) string {
	parts := []string{fmt.Sprintf("%d tests", c.total)}
	if c.failed > 0 {
		parts = append(parts, fmt.Sprintf("%d failed", c.failed))
	}
	if c.skipped > 0 {
		parts = append(parts, fmt.Sprintf("%d skipped", c.skipped))
	}
	return strings.Join(parts, ", ")
}

// testOpens hands out one stable open signal per test row, so a test's open
// state survives rebuilds while the demo streams.
type testOpens struct {
	signals map[string]*ui.Signal[bool]
	failed  *ui.Signal[bool]
}

func newTestOpens(failedOpen bool) *testOpens {
	return &testOpens{signals: map[string]*ui.Signal[bool]{}, failed: ui.NewSignal(failedOpen)}
}

func (o *testOpens) get(suite testSuite, test testCase) *ui.Signal[bool] {
	if test.status == "failed" {
		return o.failed
	}
	key := suite.name + "|" + test.name
	if s, ok := o.signals[key]; ok {
		return s
	}
	s := ui.NewSignal(false)
	o.signals[key] = s
	return s
}

// testRow draws one test: a failed test folds its error, a passed one is a
// plain line and a skipped one is prefixed with "Skipped".
func testRow(test testCase, open *ui.Signal[bool]) {
	switch test.status {
	case "failed":
		components.TraceCollapsible(open, xIcon, test.name, "", components.TraceError, func() {
			codeSmall(test.err)
		})
	case "skipped":
		components.TraceLine(circleDashed, "Skipped "+test.name, "", components.TraceDone)
	default:
		components.TraceLine(checkIcon, test.name, "", components.TraceDone)
	}
}

// suiteRow draws one suite: its line counts the tests, and its failed tests
// open while the others stay folded.
func suiteRow(suite testSuite, open *ui.Signal[bool], opens *testOpens) {
	counts := countTests([]testSuite{suite})
	status := components.TraceDone
	if counts.failed > 0 {
		status = components.TraceError
	}
	components.TraceCollapsible(open, fileCodeIcon,
		fmt.Sprintf("%s, %s", suite.name, formatCounts(counts)), "", status, func() {
			components.Trace(func() {
				for _, test := range suite.tests {
					testRow(test, opens.get(suite, test))
				}
			})
		})
}

// TestResultsDemo plays the test run: the summary counts what passed and
// failed, and the failing suite and test open to show the error.
func TestResultsDemo() {
	c := ui.Current()
	stage := ui.NewSignal(2) // settled: the run finished
	summaryOpen := ui.NewSignal(true)
	suiteOpen := []*ui.Signal[bool]{ui.NewSignal(false), ui.NewSignal(true)}
	opens := newTestOpens(true)
	gen := 0
	replay := func() {
		gen++
		run := gen
		stage.Set(1)
		summaryOpen.Set(true)
		suiteOpen[0].Set(false)
		suiteOpen[1].Set(true)
		opens.failed.Set(true)
		c.After(900*time.Millisecond, func() {
			if gen != run {
				return
			}
			stage.Set(2)
		})
	}
	conversation().Children(func() {
		userTurn(testUser)
		assistantTurn(func() {
			ui.Dynamic(func() {
				n := stage.Get()
				components.Trace(func() {
					if n == 1 {
						components.TraceLine(flaskIcon, "Running "+testRun, "", components.TraceRunning)
						return
					}
					summary := countTests(demoSuites)
					status := components.TraceDone
					if summary.failed > 0 {
						status = components.TraceError
					}
					components.TraceCollapsible(summaryOpen, flaskIcon,
						fmt.Sprintf("Ran %s", formatCounts(summary)), "", status, func() {
							components.Trace(func() {
								for si, suite := range demoSuites {
									suiteRow(suite, suiteOpen[si], opens)
								}
							})
						})
				})
				if n == 2 {
					paragraph(testReply)
				}
			})
		})
		ui.Dynamic(func() {
			if stage.Get() == 1 {
				return
			}
			replayButton("Replay", replay)
		})
	})
}

// TestResultsSuites is a settled run grouped by file: suites with a failure
// are open, and each failed test folds its own error.
func TestResultsSuites() {
	summaryOpen := ui.NewSignal(true)
	suiteOpen := make([]*ui.Signal[bool], len(suiteDemoSuites))
	for i, suite := range suiteDemoSuites {
		suiteOpen[i] = ui.NewSignal(countTests([]testSuite{suite}).failed > 0)
	}
	opens := newTestOpens(false)
	ui.Column().Style(s.Width(previewWidth(384)), s.PaddingY(24)).Children(func() {
		components.Trace(func() {
			summary := countTests(suiteDemoSuites)
			status := components.TraceDone
			if summary.failed > 0 {
				status = components.TraceError
			}
			components.TraceCollapsible(summaryOpen, flaskIcon,
				fmt.Sprintf("Ran %s", formatCounts(summary)), "", status, func() {
					components.Trace(func() {
						for si, suite := range suiteDemoSuites {
							suiteRow(suite, suiteOpen[si], opens)
						}
					})
				})
		})
	})
}
