package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestExtractCrossFileDependencies(t *testing.T) {
	dir := t.TempDir()
	files := map[string]string{
		"entry.go": `package fixture
func First() { LocalOnly := 1; _ = LocalOnly; _ = shared.Method() }
func Second() { println("unrelated") }
`,
		"shared.go": `package fixture
const (zero = iota; one)
var shared = thing{Field: one}
var LocalOnly = "not referenced"
type thing struct { Field int }
func (t thing) Method() int { return helper(t.Field) }
func helper(n int) int { return n }
func init() { shared.Field++ }
`,
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
	}
	p, err := loadPackage(packageInfo{Dir: dir, ImportPath: "fixture", GoFiles: []string{"entry.go", "shared.go"}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	got, err := p.extract(entry{Function: "First"})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"func First()", "func (t thing) Method()", "func helper(", "var shared", "type thing", "iota", "func init()"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q:\n%s", want, got)
		}
	}
	for _, unwanted := range []string{"func Second()", `var LocalOnly`} {
		if strings.Contains(got, unwanted) {
			t.Errorf("unexpected %q:\n%s", unwanted, got)
		}
	}
	if err := verifyGenerated("../..", map[string]string{"fixture/first": got}); err != nil {
		t.Fatal(err)
	}
}

func TestEmbedLiteral(t *testing.T) {
	dir := t.TempDir()
	src := "package fixture\n//go:embed x.bin\nvar data []byte\nfunc First() { _ = data }\n"
	if err := os.WriteFile(filepath.Join(dir, "x.go"), []byte(src), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "x.bin"), []byte{0, 0xff, 2}, 0600); err != nil {
		t.Fatal(err)
	}
	p, err := loadPackage(packageInfo{Dir: dir, ImportPath: "fixture", GoFiles: []string{"x.go"}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	got, err := p.extract(entry{Function: "First"})
	if err != nil {
		t.Fatal(err)
	}
	f, err := parser.ParseFile(token.NewFileSet(), "generated.go", got, 0)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	ast.Inspect(f, func(n ast.Node) bool {
		if call, ok := n.(*ast.CallExpr); ok && len(call.Args) == 1 {
			if lit, ok := call.Args[0].(*ast.BasicLit); ok && lit.Value == `"\x00\xff\x02"` {
				found = true
			}
		}
		return true
	})
	if !found || strings.Contains(got, "go:embed") {
		t.Fatalf("embedded bytes not inlined: %s", got)
	}
	if err := verifyGenerated("../..", map[string]string{"fixture/embedded": got}); err != nil {
		t.Fatal(err)
	}
}

func TestRealWrapperAndImageImports(t *testing.T) {
	root := "../.."
	entries, err := inventory(root)
	if err != nil {
		t.Fatal(err)
	}
	packages, err := listPackages(root)
	if err != nil {
		t.Fatal(err)
	}
	loaded := map[string]*parsedPackage{}
	generated := map[string]string{}
	for _, e := range entries {
		if e.Name != "date-picker/basic" && e.Name != "card/image" {
			continue
		}
		p := loaded[e.Package]
		if p == nil {
			p, err = loadPackage(packages[catalogPath+"/"+e.Package], packages)
			if err != nil {
				t.Fatal(err)
			}
			loaded[e.Package] = p
		}
		generated[e.Name], err = p.extract(e)
		if err != nil {
			t.Fatal(err)
		}
	}
	if !strings.Contains(generated["date-picker/basic"], "view := Basic") ||
		!strings.Contains(generated["date-picker/basic"], "view()") {
		t.Fatal("registration wrapper not preserved")
	}
	if !strings.Contains(generated["card/image"], `_ "image/png"`) {
		t.Fatal("image decoder side-effect import was lost")
	}
	if err := verifyGenerated(root, generated); err != nil {
		t.Fatal(err)
	}
	bubble, err := loadPackage(packages[catalogPath+"/bubble"], packages)
	if err != nil {
		t.Fatal(err)
	}
	flattened, err := flatten(bubble, entry{Function: "Demo"}, packages)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(flattened, catalogPath+"/") || !strings.Contains(flattened, packagePrefix(catalogPath+"/internal/chattheme")) {
		t.Fatal("catalog dependency was not flattened")
	}
	if err := verifyGenerated(root, map[string]string{"bubble/demo": flattened}); err != nil {
		t.Fatal(err)
	}
}
