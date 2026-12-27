// Catalog runs the component demos: natively with `go run ./catalog [demo]`,
// or in the browser as WebAssembly (GOOS=js GOARCH=wasm), where the demo name
// arrives through go.argv from the preview page's URL.
package main

import (
	"log"
	"os"
	"strings"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	_ "github.com/mingslife/shadcn-mygo-website/catalog/accordion"
	_ "github.com/mingslife/shadcn-mygo-website/catalog/aielements"
	_ "github.com/mingslife/shadcn-mygo-website/catalog/alert"
	_ "github.com/mingslife/shadcn-mygo-website/catalog/alertdialog"
	_ "github.com/mingslife/shadcn-mygo-website/catalog/aspectratio"
	_ "github.com/mingslife/shadcn-mygo-website/catalog/attachment"
	_ "github.com/mingslife/shadcn-mygo-website/catalog/avatar"
	_ "github.com/mingslife/shadcn-mygo-website/catalog/badge"
	_ "github.com/mingslife/shadcn-mygo-website/catalog/breadcrumb"
	_ "github.com/mingslife/shadcn-mygo-website/catalog/bubble"
	_ "github.com/mingslife/shadcn-mygo-website/catalog/button"
	_ "github.com/mingslife/shadcn-mygo-website/catalog/buttongroup"
	_ "github.com/mingslife/shadcn-mygo-website/catalog/calendar"
	_ "github.com/mingslife/shadcn-mygo-website/catalog/card"
	_ "github.com/mingslife/shadcn-mygo-website/catalog/carousel"
	_ "github.com/mingslife/shadcn-mygo-website/catalog/chart"
	_ "github.com/mingslife/shadcn-mygo-website/catalog/checkbox"
	_ "github.com/mingslife/shadcn-mygo-website/catalog/codeblock"
	_ "github.com/mingslife/shadcn-mygo-website/catalog/collapsible"
	_ "github.com/mingslife/shadcn-mygo-website/catalog/combobox"
	_ "github.com/mingslife/shadcn-mygo-website/catalog/command"
	_ "github.com/mingslife/shadcn-mygo-website/catalog/contextmenu"
	_ "github.com/mingslife/shadcn-mygo-website/catalog/datatable"
	_ "github.com/mingslife/shadcn-mygo-website/catalog/datepicker"
	_ "github.com/mingslife/shadcn-mygo-website/catalog/dialog"
	_ "github.com/mingslife/shadcn-mygo-website/catalog/direction"
	_ "github.com/mingslife/shadcn-mygo-website/catalog/drawer"
	_ "github.com/mingslife/shadcn-mygo-website/catalog/dropdownmenu"
	_ "github.com/mingslife/shadcn-mygo-website/catalog/empty"
	_ "github.com/mingslife/shadcn-mygo-website/catalog/field"
	_ "github.com/mingslife/shadcn-mygo-website/catalog/home"
	_ "github.com/mingslife/shadcn-mygo-website/catalog/hovercard"
	_ "github.com/mingslife/shadcn-mygo-website/catalog/input"
	_ "github.com/mingslife/shadcn-mygo-website/catalog/inputgroup"
	_ "github.com/mingslife/shadcn-mygo-website/catalog/inputotp"
	_ "github.com/mingslife/shadcn-mygo-website/catalog/item"
	_ "github.com/mingslife/shadcn-mygo-website/catalog/kbd"
	_ "github.com/mingslife/shadcn-mygo-website/catalog/label"
	_ "github.com/mingslife/shadcn-mygo-website/catalog/marker"
	_ "github.com/mingslife/shadcn-mygo-website/catalog/menubar"
	_ "github.com/mingslife/shadcn-mygo-website/catalog/message"
	_ "github.com/mingslife/shadcn-mygo-website/catalog/messagescroller"
	_ "github.com/mingslife/shadcn-mygo-website/catalog/navigationmenu"
	_ "github.com/mingslife/shadcn-mygo-website/catalog/pagination"
	_ "github.com/mingslife/shadcn-mygo-website/catalog/popover"
	_ "github.com/mingslife/shadcn-mygo-website/catalog/progress"
	_ "github.com/mingslife/shadcn-mygo-website/catalog/questionnaire"
	_ "github.com/mingslife/shadcn-mygo-website/catalog/radiogroup"
	"github.com/mingslife/shadcn-mygo-website/catalog/registry"
	_ "github.com/mingslife/shadcn-mygo-website/catalog/resizable"
	_ "github.com/mingslife/shadcn-mygo-website/catalog/scrollarea"
	_ "github.com/mingslife/shadcn-mygo-website/catalog/selectui"
	_ "github.com/mingslife/shadcn-mygo-website/catalog/separator"
	_ "github.com/mingslife/shadcn-mygo-website/catalog/sheet"
	_ "github.com/mingslife/shadcn-mygo-website/catalog/sidebar"
	_ "github.com/mingslife/shadcn-mygo-website/catalog/skeleton"
	_ "github.com/mingslife/shadcn-mygo-website/catalog/slider"
	_ "github.com/mingslife/shadcn-mygo-website/catalog/spinner"
	_ "github.com/mingslife/shadcn-mygo-website/catalog/switchui"
	_ "github.com/mingslife/shadcn-mygo-website/catalog/table"
	_ "github.com/mingslife/shadcn-mygo-website/catalog/tabs"
	_ "github.com/mingslife/shadcn-mygo-website/catalog/textarea"
	_ "github.com/mingslife/shadcn-mygo-website/catalog/toast"
	_ "github.com/mingslife/shadcn-mygo-website/catalog/toggle"
	_ "github.com/mingslife/shadcn-mygo-website/catalog/togglegroup"
	_ "github.com/mingslife/shadcn-mygo-website/catalog/tooltip"
	_ "github.com/mingslife/shadcn-mygo-website/catalog/trace"
	_ "github.com/mingslife/shadcn-mygo-website/catalog/typography"
	"github.com/mingslife/shadcn-mygo/theme"
)

// currentDemo is the demo the window shows. In the browser the preview page
// reuses one Go runtime across many demos: setting this signal rebuilds the
// window's view in place, keeping the single WebGL context.
var currentDemo = ui.NewSignal("button/demo")

var demoOpened bool

func main() {
	name := "button/demo"
	if len(os.Args) > 1 && os.Args[1] != "" {
		name = os.Args[1]
	}
	if _, ok := registry.Get(name); !ok {
		log.Fatalf("catalog: no demo named %q; have %v", name, registry.Names())
	}
	currentDemo.Set(name)
	height := demoHeight(name)
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{Title: "shadcn-mygo", Width: 720, Height: height, Content: ui.View(content)})
		if !demoOpened {
			demoOpened = true
			demoOpenedHook()
		}
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}

// showDemo switches the preview to the named demo. Called on the main thread
// by the preview page's JS bridge.
func showDemo(name string) {
	if name == "" {
		return
	}
	if _, ok := registry.Get(name); !ok {
		return
	}
	currentDemo.Set(name)
}

// content rebuilds the demo whenever currentDemo changes.
func content() {
	ui.Dynamic(func() {
		renderDemo(currentDemo.Get())
	})
}

func renderDemo(name string) {
	view, ok := registry.Get(name)
	if !ok {
		return
	}
	// Full-bleed demos draw their own surface and padding, so they skip the
	// preview container's centering.
	if strings.HasPrefix(name, "home/") || name == "chart/bar" || name == "checkbox/table" ||
		name == "ai-elements/chat-demo" ||
		name == "direction/demo" || name == "dropdown-menu/rtl" || name == "hover-card/rtl" || name == "popover/rtl" || name == "pagination/rtl" || name == "progress/rtl" || name == "select/rtl" || name == "separator/rtl" || name == "skeleton/rtl" || name == "spinner/rtl" ||
		name == "input/rtl" || name == "input-otp/rtl" || name == "input-group/rtl" || name == "item/rtl" || name == "kbd/rtl" || name == "resizable/rtl" || name == "scroll-area/rtl" || name == "sheet/rtl" || name == "sidebar/demo" || name == "sidebar/rtl" || name == "switch/rtl" || name == "table/rtl" || name == "toggle/rtl" || name == "toggle-group/rtl" || strings.HasPrefix(name, "empty/") {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Font("Geist Variable, system-ui")).Children(func() { view() })
		demoShownHook(name)
		return
	}
	preview(view, name)
	demoShownHook(name)
}

func demoHeight(name string) int {
	height := 300
	if strings.HasPrefix(name, "ai-elements/") {
		switch name {
		case "ai-elements/tool-states":
			height = 300
		case "ai-elements/reasoning-duration":
			height = 240
		case "ai-elements/model-selector-demo":
			height = 260
		case "ai-elements/prompt-input-demo":
			height = 320
		case "ai-elements/chat-demo":
			height = 800
		case "ai-elements/reasoning-demo":
			height = 520
		case "ai-elements/chain-of-thought-demo":
			height = 460
		case "ai-elements/plan-demo":
			height = 460
		case "ai-elements/plan-description":
			height = 300
		case "ai-elements/queue-demo":
			height = 480
		case "ai-elements/queue-descriptions":
			height = 320
		case "ai-elements/task-demo":
			height = 420
		case "ai-elements/terminal-demo":
			height = 680
		case "ai-elements/terminal-error":
			height = 400
		case "ai-elements/stack-trace-demo":
			height = 560
		case "ai-elements/stack-trace-frames":
			height = 460
		case "ai-elements/test-results-demo":
			height = 620
		case "ai-elements/test-results-suites":
			height = 560
		case "ai-elements/subagent-demo":
			height = 560
		case "ai-elements/subagent-running":
			height = 220
		case "ai-elements/subagent-details":
			height = 460
		case "ai-elements/sources-demo":
			height = 420
		case "ai-elements/suggestion-demo":
			height = 400
		case "ai-elements/confirmation-demo":
			height = 460
		case "ai-elements/context-demo":
			height = 300
		case "ai-elements/checkpoint-demo":
			height = 340
		case "ai-elements/file-tree-demo":
			height = 300
		case "ai-elements/inline-citation-demo":
			height = 480
		default:
			height = 460
		}
	} else if name == "direction/demo" {
		height = 460
	} else if name == "field/demo" || name == "field/rtl" {
		height = 880
	} else if name == "field/checkbox" || name == "field/group" || name == "field/choice-card" {
		height = 500
	} else if name == "field/fieldset" || name == "field/responsive" || name == "field/input" || name == "field/radio" {
		height = 380
	} else if name == "dropdown-menu/complex" || name == "dropdown-menu/rtl" {
		height = 620
	} else if name == "item/dropdown" {
		height = 280
	} else if name == "select/scrollable" {
		height = 480
	} else if strings.HasPrefix(name, "select/") {
		height = 380
	} else if strings.HasPrefix(name, "message-scroller/") {
		height = 680
	} else if name == "message/attachment" {
		height = 520
	} else if strings.HasPrefix(name, "message/") {
		height = 480
	} else if strings.HasPrefix(name, "empty/") {
		height = 384
		if name == "empty/rtl" {
			height = 440
		}
	} else if strings.HasPrefix(name, "questionnaire/") {
		height = 560
	} else if strings.HasPrefix(name, "drawer/") {
		height = 560
		if name == "drawer/snap-points" {
			height = 660
		}
	}
	return height
}

func preview(view func(), name string) {
	theme.Apply()
	container := ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(12), s.Padding(20), s.Background(theme.TokensOf().Background), s.Font("Geist Variable, system-ui"))
	container.Children(func() { view() })
}
