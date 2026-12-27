package main

import (
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"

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
)

func TestInventoryMatchesRuntimeRegistry(t *testing.T) {
	entries, err := inventory("../..")
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, entry := range entries {
		names = append(names, entry.Name)
		if strings.HasPrefix(entry.Name, "date-picker/") ||
			strings.HasPrefix(entry.Name, "dropdown-menu/") && entry.Name != "dropdown-menu/rtl" {
			if !strings.Contains(entry.Wrapper, "view = func()") || !strings.Contains(entry.Wrapper, "view()") {
				t.Fatalf("%s: missing registration wrapper: %q", entry.Name, entry.Wrapper)
			}
		}
	}
	sort.Strings(names)
	if !reflect.DeepEqual(names, registry.Names()) {
		t.Fatalf("static and runtime registrations differ\nstatic: %v\nruntime: %v", names, registry.Names())
	}
}

func TestRejectsUnknownRegistration(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "register.go")
	text := `package p
import "github.com/mingslife/shadcn-mygo-website/catalog/registry"
func init() { registry.Add(makeName(), Demo) }
`
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := parseRegister("p", path); err == nil {
		t.Fatal("expected unsupported registration to fail")
	}
}
